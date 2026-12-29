package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSubmitJobRejectsInvalidBody(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantError string
	}{
		{name: "malformed JSON", body: `{"message":`, wantError: "Invalid json"},
		{name: "missing message", body: `{}`, wantError: "Empty message"},
		{name: "blank message", body: `{"message":"   "}`, wantError: "Empty message"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q Queue
			handler := newSubmitJobHandler(&q)

			req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assertJSONError(t, rec, http.StatusBadRequest, tt.wantError)

			if job, ok := q.TryDequeue(); ok {
				t.Errorf("invalid request enqueued job %+v", job)
			}
		})
	}
}

func TestSubmitJobValidBody(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "Valid JSON", body: `{"message": "hello"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q Queue
			handler := newSubmitJobHandler(&q)

			req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusAccepted {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusAccepted)
			}

			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}

			var response struct {
				ID      string `json:"id"`
				Message string `json:"message"`
			}

			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if response.ID == "" {
				t.Fatal("response is missing a job ID")
			}

			if response.Message != "hello" {
				t.Errorf("message = %q, want %q", response.Message, "hello")
			}

			if job, ok := q.TryDequeue(); !ok || job.ID != response.ID || job.Message != "hello" {
				t.Errorf("no request enqueued %+v", job)
			}
		})
	}
}

func TestSubmitJobRejectsClosedQueue(t *testing.T) {
	var q Queue
	q.Close()
	handler := newSubmitJobHandler(&q)

	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{"message":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assertJSONError(t, rec, http.StatusServiceUnavailable, "queue is closed")
	if job, ok := q.TryDequeue(); ok {
		t.Errorf("closed queue accepted job %+v", job)
	}
}

func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()

	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var response map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if len(response) != 1 || response["error"] != message {
		t.Errorf("error response = %v, want error %q", response, message)
	}
}

func TestSubmitJobReachesWorker(t *testing.T) {
	const timeout = 5 * time.Second
	var q Queue

	handled := make(chan Job, 1)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		runWorker(&q, slog.Default(), func(job Job) error {
			select {
			case handled <- job:
			case <-t.Context().Done():
			}
			return nil
		})
	}()
	t.Cleanup(func() {
		q.Close()
		select {
		case <-workerDone:
		case <-time.After(timeout):
			t.Error("worker did not exit after the queue closed")
		}
	})

	mux := http.NewServeMux()
	mux.Handle("POST /jobs", newSubmitJobHandler(&q))

	server := httptest.NewServer(mux)
	defer server.Close()

	url := server.URL + "/jobs"

	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(`{"message":"hello"}`))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := server.Client().Do(req)

	if err != nil {
		t.Fatalf("POST /jobs: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusAccepted {
		t.Fatalf("Wrong status code, want: %v got: %v", http.StatusAccepted, res.StatusCode)
	}

	var response struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	}

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Message != "hello" {
		t.Fatalf("wrong response: %v", response)
	}
	if response.ID == "" {
		t.Fatal("response is missing a job ID")
	}

	select {
	case job := <-handled:
		if job.ID != response.ID || job.Message != "hello" {
			t.Errorf("worker received %+v, want ID %q and message %q", job, response.ID, "hello")
		}
	case <-time.After(timeout):
		t.Fatal("worker did not receive the submitted job")
	}
}
