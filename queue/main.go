package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	var wg sync.WaitGroup
	var q Queue
	logger := slog.Default()

	mux := http.NewServeMux()
	handler := newSubmitJobHandler(&q)

	mux.Handle("POST /jobs", handler)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		payload := map[string]string{"message": "h"}
		respondJSON(w, http.StatusAccepted, payload)
	})

	wg.Go(func() {
		runPool(&q, 1, logger, func(job Job) error {
			logger.Info("job handled", "job_id", job.ID)
			return nil
		})
	})

	srv := &http.Server{
		Addr:        ":8080",
		Handler:     mux,
		ReadTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	servErr := make(chan error, 1)
	go func() {
		log.Println("Server listening on :8080")
		servErr <- srv.ListenAndServe()
	}()
	select {
	case err := <-servErr:
		log.Printf("HTTP server exited: %v", err)
	case <-ctx.Done():
		log.Println("Shutdown signal received, stopping HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server forced to shutdown: %v", err)
		}
		log.Println("HTTP server stopped")
	}
	q.Close()
	wg.Wait()
	log.Println("All workers finished. Exiting cleanly.")

}
