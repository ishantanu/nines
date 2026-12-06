package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// RequestTimeout is the default server-side deadline for an API request. When
// it passes, the request's context is cancelled, so database statements and
// provider calls stop instead of running on after the client has given up.
// The server sets it from NINES_REQUEST_TIMEOUT.
var RequestTimeout = 30 * time.Second

// longRequests are the routes whose handlers deliberately run longer than the
// default, each given its handler's own budget plus a margin to report the
// outcome. A nested deadline can only shorten its parent, so these must be
// listed here rather than set only in the handler.
var longRequests = map[string]time.Duration{
	"POST /api/slos/{id}/collect":                  2*time.Minute + 10*time.Second,
	"POST /api/gitops/proposals":                   90*time.Second + 10*time.Second,
	"POST /api/intents/backtest":                   60*time.Second + 10*time.Second,
	"POST /api/intents/evidence":                   76*time.Second + 10*time.Second,
	"POST /api/intent-conversations/{id}/evidence": 80*time.Second + 10*time.Second,
}

// requestBudget returns the deadline for the route pattern a request matched.
func requestBudget(pattern string) time.Duration {
	if d, ok := longRequests[pattern]; ok && d > RequestTimeout {
		return d
	}
	return RequestTimeout
}

// withDeadline bounds each API request by its route's budget and logs the
// requests that reach it.
func withDeadline(api *http.ServeMux, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := api.Handler(r)
		ctx, cancel := context.WithTimeout(r.Context(), requestBudget(pattern))
		defer cancel()
		api.ServeHTTP(w, r.WithContext(ctx))
		if errors.Is(ctx.Err(), context.DeadlineExceeded) && r.Context().Err() == nil {
			log.WarnContext(r.Context(), "API request reached its deadline", "route", pattern, "deadline", requestBudget(pattern).String())
		}
	})
}
