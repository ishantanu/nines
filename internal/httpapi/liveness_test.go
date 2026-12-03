package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
)

// unreachable is a store whose database is down.
type unreachable struct{ store.Store }

func (unreachable) Ping(context.Context) error { return errors.New("connection refused") }

// A database outage makes the server unready, so traffic stops, but never
// unlive, so Kubernetes does not restart it over and over while the database
// recovers.
func TestLivenessIgnoresTheDatabaseAndReadinessDoesNot(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for name, down := range map[string]bool{"database up": false, "database down": true} {
		var st store.Store = store.NewMemory()
		if down {
			st = unreachable{st}
		}
		multi, err := NewMulti([]Workspace{{ID: "alpha", Name: "Alpha", Service: service.New(st, nil), Grants: []tenancy.Grant{{Token: "viewer", Role: "viewer"}}}}, log)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range []http.Handler{multi, New(service.New(st, nil), "secret", log)} {
			get := func(path, method string) int {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
				return w.Code
			}
			if code := get("/livez", http.MethodGet); code != 200 {
				t.Errorf("%s: /livez answered %d", name, code)
			}
			ready := get("/healthz", http.MethodGet)
			if want := map[bool]int{false: 200, true: 503}[down]; ready != want {
				t.Errorf("%s: /healthz answered %d, want %d", name, ready, want)
			}
		}
	}
	h, err := NewMulti([]Workspace{{ID: "alpha", Name: "Alpha", Service: service.New(store.NewMemory(), nil), Grants: []tenancy.Grant{{Token: "viewer", Role: "viewer"}}}}, log)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/livez", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /livez answered %d", w.Code)
	}
}
