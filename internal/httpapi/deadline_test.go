package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ishantanu/nines/internal/intentflow"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
)

// A handler blocked on a slow dependency is cancelled at the request
// deadline, and the caller is told to retry.
func TestRequestDeadlineCancelsDownstreamWork(t *testing.T) {
	defer func(d time.Duration) { RequestTimeout = d }(RequestTimeout)
	RequestTimeout = 50 * time.Millisecond
	s := &Server{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	downstream := make(chan error, 1)
	api := http.NewServeMux()
	api.HandleFunc("GET /api/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			downstream <- r.Context().Err()
			s.fail(w, r, r.Context().Err())
		case <-time.After(5 * time.Second):
			downstream <- nil
		}
	})
	w := httptest.NewRecorder()
	started := time.Now()
	withDeadline(api, s.Log).ServeHTTP(w, httptest.NewRequest("GET", "/api/slow", nil))
	if err := <-downstream; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("downstream context error = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("request took %s, want about the 50ms deadline", elapsed)
	}
	if w.Code != 504 || w.Header().Get("Retry-After") != "1" {
		t.Fatalf("status %d, Retry-After %q; want 504 and 1", w.Code, w.Header().Get("Retry-After"))
	}
}

// Routes with their own longer budgets keep them; others get the default.
func TestLongRoutesKeepTheirBudgets(t *testing.T) {
	if got := requestBudget("GET /api/slos"); got != RequestTimeout {
		t.Fatalf("default budget = %s, want %s", got, RequestTimeout)
	}
	for pattern, want := range longRequests {
		if got := requestBudget(pattern); got != want || got <= RequestTimeout {
			t.Fatalf("%s budget = %s, want %s above the default", pattern, got, want)
		}
	}
}

// Every long-running route is still registered under the listed pattern, so
// renaming a route cannot silently cut it to the default deadline.
func TestLongRouteBudgetsNameRegisteredRoutes(t *testing.T) {
	h := New(service.New(store.NewMemory(), nil), "secret", slog.New(slog.NewTextHandler(io.Discard, nil)))
	intent := http.NewServeMux()
	intentflow.Mount(intent, &intentflow.Service{})
	for pattern := range longRequests {
		method, path, _ := strings.Cut(pattern, " ")
		path = strings.ReplaceAll(path, "{id}", "example")
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		if strings.HasPrefix(path, "/api/intent-conversations/") {
			if _, got := intent.Handler(req); got != pattern {
				t.Fatalf("%s is not registered (matched %q)", pattern, got)
			}
			continue
		}
		req.Header.Set("Authorization", "Bearer secret")
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		// The mux answers an unknown route with plain text; a registered
		// handler answers in JSON, even when it then refuses the request.
		if strings.Contains(w.Body.String(), "404 page not found") || w.Code == 405 {
			t.Fatalf("%s is not registered: status %d %s", pattern, w.Code, w.Body)
		}
	}
}
