package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
)

func TestRunPoolDrainsClosedQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var q Queue
		jobs := []Job{{ID: "A"}, {ID: "B"}, {ID: "C"}}
		for _, job := range jobs {
			q.Enqueue(job)
		}
		q.Close()

		const workers = 2
		var mu sync.Mutex
		handled := make(map[string]int)
		started := make(chan struct{}, len(jobs))
		release := make(chan struct{})
		done := make(chan struct{})
		go func() {
			runPool(&q, workers, slog.Default(), func(job Job) error {
				started <- struct{}{}
				<-release
				mu.Lock()
				handled[job.ID]++
				mu.Unlock()
				return nil
			})
			close(done)
		}()

		// Hold the handlers open to check concurrency and detect an early return.
		synctest.Wait()
		if got := len(started); got != workers {
			t.Errorf("handlers started while blocked = %d, want %d", got, workers)
		}
		select {
		case <-done:
			t.Error("runPool returned while handlers were still blocked")
		default:
		}

		close(release)
		<-done

		want := map[string]int{"A": 1, "B": 1, "C": 1}
		mu.Lock()
		defer mu.Unlock()
		if !maps.Equal(handled, want) {
			t.Errorf("job counts at pool return = %v, want %v", handled, want)
		}
	})
}

func TestRunPoolLogsHandlerErrorAndContinues(t *testing.T) {
	var q Queue
	q.Enqueue(Job{ID: "A"})
	q.Enqueue(Job{ID: "B"})
	q.Close()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handlerErr := errors.New("handler failed")
	var attempts []string
	runPool(&q, 1, logger, func(job Job) error {
		attempts = append(attempts, job.ID)
		if job.ID == "A" {
			return handlerErr
		}
		return nil
	})

	if want := []string{"A", "B"}; !slices.Equal(attempts, want) {
		t.Errorf("handler attempts = %v, want %v", attempts, want)
	}

	var record struct {
		Level string `json:"level"`
		JobID string `json:"job_id"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatalf("expected exactly one JSON log record, got %q (%v)", logs.String(), err)
	}
	if record.Level != "ERROR" || record.JobID != "A" || record.Error != handlerErr.Error() {
		t.Errorf("log record = %+v, want ERROR for job A with message %q", record, handlerErr.Error())
	}
}
