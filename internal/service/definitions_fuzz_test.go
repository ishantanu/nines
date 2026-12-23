package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ishantanu/nines/api/v1beta1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
)

// FuzzDefinitionYAML checks that no manifest crashes the parser and that every
// accepted one survives an export in either apiVersion unchanged. Drift
// detection and revision checks compare digests, so an export that reads back
// differently would report a change nobody made.
func FuzzDefinitionYAML(f *testing.F) {
	seeds := 0
	for _, pattern := range []string{"*.slo.yaml", "*.journey.yaml", "*.binding.yaml", "*.dependencies.yaml", "*.workflow.yaml", "*/*.slo.yaml"} {
		paths, err := filepath.Glob(filepath.Join("../../examples", pattern))
		if err != nil {
			f.Fatal(err)
		}
		for _, path := range paths {
			body, err := os.ReadFile(path)
			if err != nil {
				f.Fatal(err)
			}
			f.Add(body)
			seeds++
			// The stored form of each example seeds the v1alpha1 parser.
			if d, err := model.ParseDefinition(body); err == nil {
				if hub, err := (&Service{}).ExportYAML(context.Background(), d, model.APIVersion); err == nil {
					f.Add(hub)
				}
			}
		}
	}
	if seeds == 0 {
		f.Fatal("no example definitions found")
	}
	s := New(store.NewMemory(), nil)
	f.Fuzz(func(t *testing.T, body []byte) {
		d, err := model.ParseDefinition(body)
		if err != nil {
			return
		}
		want := model.DefinitionDigest(d.Manifest())
		for _, version := range []string{model.APIVersion, v1beta1.APIVersion} {
			if version == v1beta1.APIVersion && d.SLO != nil && d.SLO.Spec.Intent != nil {
				continue // v1beta1 leaves out server-owned provenance by design.
			}
			out, err := s.ExportYAML(context.Background(), d, version)
			if err != nil {
				t.Fatalf("export as %s: %v", version, err)
			}
			back, err := model.ParseDefinition(out)
			if err != nil {
				t.Fatalf("%s export does not parse: %v\n%s", version, err, out)
			}
			if got := model.DefinitionDigest(back.Manifest()); got != want {
				t.Fatalf("%s export changed the definition\ninput:\n%s\nexport:\n%s", version, body, out)
			}
		}
	})
}
