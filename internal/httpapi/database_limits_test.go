package httpapi

import (
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// A statement or lock wait cut off by the database's limits is reported as a
// retryable 503, not an opaque 500.
func TestDatabaseLimitsAreRetryable(t *testing.T) {
	s := &Server{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	for _, code := range []string{"57014", "55P03"} {
		w := httptest.NewRecorder()
		err := fmt.Errorf("read objectives: %w", &pgconn.PgError{Code: code})
		s.fail(w, httptest.NewRequest("GET", "/api/slos", nil), err)
		if w.Code != 503 || w.Header().Get("Retry-After") != "1" {
			t.Fatalf("%s: status %d, Retry-After %q; want 503 and 1", code, w.Code, w.Header().Get("Retry-After"))
		}
		if !strings.Contains(w.Body.String(), "retry") {
			t.Fatalf("%s: body %s does not say to retry", code, w.Body)
		}
	}
	w := httptest.NewRecorder()
	s.fail(w, httptest.NewRequest("GET", "/api/slos", nil), &pgconn.PgError{Code: "23505"})
	if w.Code != 500 {
		t.Fatalf("unrelated database error: status %d, want 500", w.Code)
	}
}
