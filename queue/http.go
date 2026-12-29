package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func newSubmitJobHandler(q *Queue) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Message string `json:"message"`
		}

		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&input)

		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid json")
			return
		}

		if strings.TrimSpace(input.Message) == "" {
			respondError(w, http.StatusBadRequest, "Empty message")
			return
		}

		job := Job{
			ID:      rand.Text(),
			Message: input.Message,
		}
		ok := q.Enqueue(job)
		if !ok {
			respondError(w, http.StatusServiceUnavailable, "queue is closed")
			return
		}
		respondJSON(w, http.StatusAccepted, map[string]string{"id": job.ID, "message": job.Message})
	})
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
