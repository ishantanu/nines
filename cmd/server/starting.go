package main

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// startingHandler serves while the server opens its databases and applies
// schema migrations, which have no deadline: a large database can take a
// while to migrate. Liveness answers, so an orchestrator does not restart the
// process part way through; readiness and everything else answer 503 until
// Ready hands over to the workspaces.
type startingHandler struct {
	next atomic.Pointer[http.Handler]
}

// Ready serves every request with h from now on.
func (s *startingHandler) Ready(h http.Handler) { s.next.Store(&h) }

func (s *startingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if next := s.next.Load(); next != nil {
		(*next).ServeHTTP(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/livez" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}
	w.Header().Set("Retry-After", "5")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "starting", "error": "Nines is starting: opening databases and applying schema migrations"})
}
