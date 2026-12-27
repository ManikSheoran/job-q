package main

import (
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
