package main

import (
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
	})
}
