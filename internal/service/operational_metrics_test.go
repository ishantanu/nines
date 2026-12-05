package service

import (
	"context"
	"errors"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

// countersByLabels sums each Int64 counter's points under the given labels.
func countersByLabels(t *testing.T, reader sdkmetric.Reader, name string, keys ...string) map[string]int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != name {
				continue
			}
			for _, p := range m.Data.(metricdata.Sum[int64]).DataPoints {
				key := ""
				for i, k := range keys {
					v, _ := p.Attributes.Value(attribute.Key(k))
					if i > 0 {
						key += "/"
					}
					key += v.AsString()
				}
				out[key] += p.Value
			}
		}
	}
	return out
}

// A scheduled collection that cannot reach its provider is counted against
// the connection with a coarse error class, and the evaluation that follows
// reports the SLO as having no data. Neither carries the SLO ID or error text.
func TestScheduledCollectionReportsProviderErrorsAndUnknownSLOs(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	defer otel.SetMeterProvider(previous)

	s := scheduledTenant(t, "payments", 1, &fakeCollector{err: errors.New("upstream said password=synthetic-secret")})
	scheduler, err := NewCollectionScheduler([]*Service{s}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if worked, err := scheduler.CollectOne(context.Background(), s); !worked || err == nil {
		t.Fatalf("worked=%v err=%v; want a failed scheduled collection", worked, err)
	}

	queries := countersByLabels(t, reader, "nines.provider.queries", "nines.tenant", "connection", "outcome", "error.class")
	if queries["payments/primary/failed/other"] != 1 || len(queries) != 1 {
		t.Errorf("provider queries: %v", queries)
	}
	evaluations := countersByLabels(t, reader, "nines.slo.evaluations", "nines.tenant", "data_status")
	if evaluations["payments/no_data"] != 1 || len(evaluations) != 1 {
		t.Errorf("evaluations: %v", evaluations)
	}
}
