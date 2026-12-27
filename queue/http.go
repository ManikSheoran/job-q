package main

import (
	"crypto/rand"
	"encoding/json"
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
			http.Error(w, "Invalid json", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(input.Message) == "" {
			http.Error(w, "Empty message", http.StatusBadRequest)
			return
		}

		job := Job{
			ID:      rand.Text(),
			Message: input.Message,
		}
		ok := q.Enqueue(job)
		if !ok {
			http.Error(w, "queue is closed", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"id": job.ID, "message": job.Message})
	})
}
