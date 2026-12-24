package migrate

import (
	"os"
	"testing"

	"github.com/ishantanu/nines/internal/model"
)

// FuzzConvert checks that no Sloth or Pyrra file crashes the importer and that
// every definition it returns is one Nines accepts, under a unique name.
func FuzzConvert(f *testing.F) {
	for tool, path := range map[string]string{"sloth": "testdata/sloth-getting-started.yml", "pyrra": "testdata/pyrra-examples.yaml"} {
		body, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(tool == "sloth", body)
	}
	f.Fuzz(func(t *testing.T, sloth bool, body []byte) {
		tool := "pyrra"
		if sloth {
			tool = "sloth"
		}
		result, err := Convert(tool, body, Options{})
		if err != nil {
			return
		}
		names := map[string]bool{}
		for _, d := range result.Definitions {
			parsed, err := model.ParseDefinition([]byte(d.YAML))
			if err != nil || parsed.SLO == nil {
				t.Fatalf("converted definition %q does not parse: %v\n%s", d.Name, err, d.YAML)
			}
			if names[d.Name] {
				t.Fatalf("name %q was used twice", d.Name)
			}
			names[d.Name] = true
		}
	})
}
