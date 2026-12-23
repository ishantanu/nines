package service

import (
	"context"
	"encoding/json"
	"testing"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
)

// Leaving out dependencies or sloRefs means the same as an empty list: saving
// a map, exporting it and planning the export must not report an update.
func TestDependencyMapOmittedListsAreEmpty(t *testing.T) {
	ctx := context.Background()
	const omitted = `apiVersion: nines.dev/v1beta1
kind: ServiceDependencyMap
metadata: {name: commerce, project: production}
spec:
  displayName: Commerce services
  services:
    - {name: gateway, displayName: API gateway}
`
	d, err := model.ParseDefinition([]byte(omitted))
	if err != nil {
		t.Fatal(err)
	}
	s := New(store.NewMemory(), nil)
	if _, err := s.ApplyDefinition(ctx, d, 0); err != nil {
		t.Fatal(err)
	}
	unchanged := func(s *Service, body []byte) {
		t.Helper()
		again, err := model.ParseDefinition(body)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := s.PlanDefinition(ctx, again)
		if err != nil || plan.Action != "unchanged" {
			t.Fatalf("plan = %q, %v", plan.Action, err)
		}
		if r, err := s.ApplyDefinition(ctx, again, 1); err != nil || r.Revision != 1 {
			t.Fatalf("apply = revision %d, %v", r.Revision, err)
		}
	}
	for _, version := range []string{"nines.dev/v1beta1", model.APIVersion} {
		out, err := s.ExportYAML(ctx, d, version)
		if err != nil {
			t.Fatal(err)
		}
		unchanged(s, out)
	}

	// A map saved by an earlier release holds null for the omitted lists.
	old := *d.DependencyMap
	old.Spec.Dependencies = nil
	old.Spec.Services = []v1.MapService{{Name: "gateway", DisplayName: "API gateway"}}
	b, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	st := store.NewMemory()
	if _, err := st.ApplyTopology(ctx, model.TopologyRevision{Manifest: b, Kind: v1.DependencyMapKind, ID: "commerce", Digest: model.DefinitionDigest(old)}, 0); err != nil {
		t.Fatal(err)
	}
	unchanged(New(st, nil), []byte(omitted))
}
