package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSubmitJobRejectsInvalidBody(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantBody string
	}{
		{name: "malformed JSON", body: `{"message":`, wantBody: "Invalid json\n"},
		{name: "missing message", body: `{}`, wantBody: "Empty message\n"},
		{name: "blank message", body: `{"message":"   "}`, wantBody: "Empty message\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q Queue
			handler := newSubmitJobHandler(&q)

			req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}

			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}

			if job, ok := q.TryDequeue(); ok {
				t.Errorf("invalid request enqueued job %+v", job)
			}
		})
	}
}

func TestSubmitJobValidBody(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantBody string
	}{
		{name: "Valid JSON", body: `{"message": "hello"}`, wantBody: "Invalid json\n"},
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

			var response struct {
				ID string `json:"id"`
			}

			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if response.ID == "" {
				t.Fatal("response is missing a job ID")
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

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if job, ok := q.TryDequeue(); ok {
		t.Errorf("closed queue accepted job %+v", job)
	}
}
