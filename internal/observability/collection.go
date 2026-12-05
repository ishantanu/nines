package observability

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Tenant and fixed outcome labels only: never SLO IDs, URLs, queries or errors.
func CollectionCompleted(ctx context.Context, tenant string, duration, lag time.Duration, failed bool) {
	outcome := "succeeded"
	if failed {
		outcome = "failed"
	}
	opts := metric.WithAttributes(attribute.String("nines.tenant", tenant), attribute.String("outcome", outcome))
	meter := otel.Meter(scope)
	count, _ := meter.Int64Counter("nines.collector.jobs", metric.WithUnit("{job}"))
	count.Add(ctx, 1, opts)
	durations, _ := meter.Float64Histogram("nines.collector.duration", metric.WithUnit("s"))
	durations.Record(ctx, duration.Seconds(), opts)
	lags, _ := meter.Float64Histogram("nines.collector.schedule.lag", metric.WithUnit("s"))
	lags.Record(ctx, lag.Seconds(), opts)
}

// RuleWrite counts one rule deployment or withdrawal: nines.rules.writes by
// tenant, operation (apply or withdraw), destination kind and outcome
// (succeeded, conflict, refused or failed), with a coarse error class.
func RuleWrite(ctx context.Context, tenant, operation, destination, outcome string, err error) {
	writes, _ := otel.Meter(scope).Int64Counter("nines.rules.writes", metric.WithUnit("{write}"), metric.WithDescription("Rule deployments and withdrawals, by destination and outcome"))
	writes.Add(ctx, 1, metric.WithAttributes(attribute.String("nines.tenant", tenant), attribute.String("operation", operation), attribute.String("destination", destination), attribute.String("outcome", outcome), attribute.String("error.class", ErrorClass(err))))
}

// ProviderQuery counts one SLI collection against a provider connection:
// nines.provider.queries by tenant, connection, outcome and error class. The
// connection is the operator-configured name, never its URL.
func ProviderQuery(ctx context.Context, tenant, connection string, err error) {
	outcome := "succeeded"
	if err != nil {
		outcome = "failed"
	}
	queries, _ := otel.Meter(scope).Int64Counter("nines.provider.queries", metric.WithUnit("{query}"), metric.WithDescription("SLI collections against provider connections, by outcome"))
	queries.Add(ctx, 1, metric.WithAttributes(attribute.String("nines.tenant", tenant), attribute.String("connection", connection), attribute.String("outcome", outcome), attribute.String("error.class", ErrorClass(err))))
}

// SLOEvaluated counts one evaluation of an SLO by the data status it found:
// complete, partial, no_traffic, no_data or measurement_drift. Every active
// SLO is evaluated about every 15 seconds, so the rate of an unknown status
// times 15 approximates how many SLOs are in it, across all replicas.
func SLOEvaluated(ctx context.Context, tenant, dataStatus string) {
	evaluations, _ := otel.Meter(scope).Int64Counter("nines.slo.evaluations", metric.WithUnit("{evaluation}"), metric.WithDescription("SLO evaluations, by the data status found"))
	evaluations.Add(ctx, 1, metric.WithAttributes(attribute.String("nines.tenant", tenant), attribute.String("data_status", dataStatus)))
}
