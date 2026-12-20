package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	const origin = "http://localhost:5173"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	preflight := httptest.NewRequest(http.MethodOptions, "/article/1", nil)
	preflight.Header.Set("Access-Control-Request-Method", http.MethodPut)

	tests := []struct {
		name     string
		req      *http.Request
		wantCode int
	}{
		{"preflight is answered", preflight, http.StatusNoContent},
		{"normal request passes through", httptest.NewRequest(http.MethodGet, "/article/1", nil), http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			CORS(origin, next).ServeHTTP(rec, tt.req)
			if rec.Code != tt.wantCode {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantCode)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
				t.Errorf("got origin %q", got)
			}
		})
	}
}
