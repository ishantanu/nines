package rules

import (
	"testing"

	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/promqlvalidate"
	"github.com/ishantanu/nines/internal/queryspec"
)

// FuzzQueryValidation checks that no query crashes a validator, and that every
// PromQL query Nines accepts still parses once nested in the generated rules.
// A query must not be able to close a bracket or comment out generated syntax.
func FuzzQueryValidation(f *testing.F) {
	for _, q := range []string{
		`sum(increase(http_requests_total{job="api",code!~"5.."}[1m]))`,
		`sum(increase(http_requests_total[1m])) # trailing comment`,
		`sum(increase(x[1m])) or vector(0)`,
		`histogram_count(sum(increase(latency[1m])))`,
		`sum:http.requests{env:prod}.as_count()`,
		`SELECT count(*) FROM Transaction WHERE appName = 'api'`,
		`metric.type="run.googleapis.com/request_count" AND resource.type="cloud_run_revision"`,
		`count_over_time(up[60s])`,
		`{"metric.name", job="api"}`,
	} {
		f.Add(q)
	}
	f.Fuzz(func(t *testing.T, query string) {
		for _, language := range []string{"datadog", "nrql", "metricsql", "googlecloud"} {
			_ = queryspec.Validate(language, query, 60)
		}
		expr, err := promqlvalidate.InstantVector(query)
		if err != nil {
			return
		}
		if _, err := promqlvalidate.InstantVector(expr.String()); err != nil {
			t.Fatalf("printed form of %q does not parse: %q: %v", query, expr.String(), err)
		}
		s := model.SLO{ID: "fuzz", Project: "test", Service: "api", Name: "Fuzz", Target: .99, WindowSeconds: 86400, StepSeconds: 60, GoodQuery: query, TotalQuery: query}
		if s.Validate() != nil {
			return
		}
		if _, err := Generate(s, "tenant"); err != nil {
			t.Fatalf("accepted query %q does not generate rules: %v", query, err)
		}
	})
}
