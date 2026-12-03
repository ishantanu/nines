package rules

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

// Rule writes are counted by destination kind and outcome, so a failing
// deployment is visible without reading logs. A stale review is a conflict
// and a refused overwrite is refused, not a destination failure.
func TestRuleWritesAreCountedByOutcome(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	defer otel.SetMeterProvider(previous)

	ctx := context.Background()
	dir := t.TempDir()
	manager := &Manager{Tenant: "commerce", Targets: map[string]Target{"production": {Connection: "production", Kind: "prometheus", Namespace: "nines", Directory: dir}}}
	plan, err := manager.Plan(fixture())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manager.Apply(ctx, fixture(), plan.Digest); err != nil {
		t.Fatal(err)
	}
	if _, err = manager.Apply(ctx, fixture(), "stale-digest"); err == nil {
		t.Fatal("stale digest applied")
	}
	foreign := `groups: [{name: "` + plan.Group.Name + `", rules: [{record: x, expr: "1"}]}]`
	if err = os.WriteFile(filepath.Join(dir, "nines-"+plan.Group.Name+".yaml"), []byte(foreign), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = manager.Apply(ctx, fixture(), plan.Digest); err == nil {
		t.Fatal("foreign rule file replaced")
	}
	missing := &Manager{Tenant: "commerce", Targets: map[string]Target{"production": {Connection: "production", Kind: "prometheus", Namespace: "nines", Directory: filepath.Join(dir, "missing")}}}
	plan, _ = missing.Plan(fixture())
	if _, err = missing.Apply(ctx, fixture(), plan.Digest); err == nil {
		t.Fatal("wrote to a missing directory")
	}

	var rm metricdata.ResourceMetrics
	if err = reader.Collect(ctx, &rm); err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != "nines.rules.writes" {
				continue
			}
			for _, p := range m.Data.(metricdata.Sum[int64]).DataPoints {
				key := ""
				for _, k := range []string{"nines.tenant", "operation", "destination", "outcome"} {
					v, _ := p.Attributes.Value(attribute.Key(k))
					key += v.AsString() + "/"
				}
				got[key] += p.Value
			}
		}
	}
	for _, outcome := range []string{"succeeded", "conflict", "refused", "failed"} {
		if got["commerce/apply/prometheus/"+outcome+"/"] != 1 {
			t.Errorf("%s writes: %v", outcome, got)
		}
	}
}
