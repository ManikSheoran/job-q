package main

import (
	"log/slog"
	"sync"
)

func runWorker(q *Queue, logger *slog.Logger, handle func(Job) error) {
	for {
		job, ok := q.Dequeue()
		if !ok {
			return
		}
		if err := handle(job); err != nil {
			logger.Error("job failed", "job_id", job.ID, "error", err)
		}
	}
}

// runPool waits for all workers to exit after the caller closes the queue.
func runPool(q *Queue, workers int, logger *slog.Logger, handle func(Job) error) {
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			runWorker(q, logger, handle)
		})
	}
	wg.Wait()
}
