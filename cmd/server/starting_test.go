package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStartingHandlerAnswersLivenessUntilReady(t *testing.T) {
	var h startingHandler
	for _, c := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/livez", 200},
		{"HEAD", "/livez", 200},
		{"GET", "/healthz", 503},
		{"GET", "/api/workspace", 503},
		{"POST", "/livez", 503},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.status {
			t.Fatalf("%s %s while starting = %d, want %d", c.method, c.path, w.Code, c.status)
		}
		if c.status == 503 && (w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), `"starting"`)) {
			t.Fatalf("%s %s while starting: want Retry-After and a starting status, got %q", c.method, c.path, w.Body.String())
		}
	}
	h.Ready(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	for _, path := range []string{"/livez", "/healthz", "/api/workspace"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusTeapot {
			t.Fatalf("GET %s after Ready = %d, want the workspace handler", path, w.Code)
		}
	}
}
