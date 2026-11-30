package observability

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// WorkflowRunFinished records a finished workflow run: nines.workflow.runs
// by trigger and outcome (succeeded, failed or cancelled), and its duration
// from creation.
func WorkflowRunFinished(ctx context.Context, tenant, trigger, outcome string, duration time.Duration) {
	meter := otel.Meter(scope)
	dims := metric.WithAttributes(attribute.String("nines.tenant", tenant), attribute.String("trigger", trigger), attribute.String("outcome", outcome))
	count, _ := meter.Int64Counter("nines.workflow.runs", metric.WithUnit("{run}"), metric.WithDescription("Finished workflow runs, by trigger and outcome"))
	count.Add(ctx, 1, dims)
	durations, _ := meter.Float64Histogram("nines.workflow.run.duration", metric.WithUnit("s"), metric.WithDescription("Time from a workflow run's trigger to its end, approvals included"))
	durations.Record(ctx, duration.Seconds(), dims)
}

// WorkflowStepFinished records one finished step by action and outcome
// (succeeded, failed or skipped).
func WorkflowStepFinished(ctx context.Context, tenant, action, outcome string, duration time.Duration) {
	meter := otel.Meter(scope)
	dims := metric.WithAttributes(attribute.String("nines.tenant", tenant), attribute.String("action", action), attribute.String("outcome", outcome))
	count, _ := meter.Int64Counter("nines.workflow.steps", metric.WithUnit("{step}"), metric.WithDescription("Finished workflow steps, by action and outcome"))
	count.Add(ctx, 1, dims)
	durations, _ := meter.Float64Histogram("nines.workflow.step.duration", metric.WithUnit("s"), metric.WithDescription("Time a workflow step took, waiting for approval included"))
	durations.Record(ctx, duration.Seconds(), dims)
}
