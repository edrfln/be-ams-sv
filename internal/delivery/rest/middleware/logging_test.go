package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogging(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		status int
		want   string
	}{
		{"success", "/article/1", 201, "level=INFO msg=request method=POST path=/article/1 status=201 duration="},
		{"status not set", "/article/1", 0, "level=INFO msg=request method=POST path=/article/1 status=200 duration="},
		{"client error", "/article/1", 422, "level=INFO msg=request method=POST path=/article/1 status=422 duration="},
		{"server error", "/article/1", 500, "level=ERROR msg=request method=POST path=/article/1 status=500 duration="},
		{"healthy check is skipped", "/healthz", 200, ""},
		{"failed health check", "/healthz", 503, "level=ERROR msg=request method=POST path=/healthz status=503 duration="},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
			})
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader("private body"))
			rec := httptest.NewRecorder()
			Logging(slog.New(slog.NewTextHandler(&out, nil)), next).ServeHTTP(rec, req)

			if tt.status != 0 && rec.Code != tt.status {
				t.Errorf("got status %d, want %d", rec.Code, tt.status)
			}
			if tt.want == "" {
				if out.Len() != 0 {
					t.Errorf("got log %q, want none", out.String())
				}
				return
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("got log %q, want %q", out.String(), tt.want)
			}
		})
	}
}
