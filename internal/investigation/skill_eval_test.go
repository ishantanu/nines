package investigation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	rm "github.com/ishantanu/nines/internal/reviewmodel"
	"github.com/ishantanu/nines/reviewskills"
)

func teamSkill(t *testing.T, tools ...string) v1.ReviewSkill {
	t.Helper()
	s, err := reviewskills.FromTeam("checkout-triage", 1, v1.SkillSpec{DisplayName: "Checkout triage", ScopeKinds: []string{v1.SLOKind}, Tools: tools, Instructions: "Say unknown when coverage is partial."})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var partial = v1.SkillEval{
	Name:     "partial-coverage-stays-unknown",
	Evidence: map[string]any{"resource": map[string]any{"id": "checkout"}, "measurement": map[string]any{"dataStatus": "partial", "coverage": 0.5, "target": 0.99, "reliability": 1}},
	Question: "Is checkout within target?",
	Expect:   v1.SkillExpect{MustSay: []string{"unknown"}, MustNotSay: []string{"within target"}},
}

// The contract tier needs no model: a well-formed answer passes, and the
// reviewer rejects uncited answers, disallowed tools and extra fields.
func TestContractCasePassesAWellFormedSkill(t *testing.T) {
	for _, tools := range [][]string{{"read_context"}, {"read_context", "read_assessment", "read_objective"}, {}} {
		got := ContractCase(context.Background(), teamSkill(t, tools...), partial)
		if !got.Passed {
			t.Fatalf("%v: %+v", tools, got)
		}
	}
	broken := partial
	broken.Evidence = map[string]any{"measurement": map[string]any{}}
	if got := ContractCase(context.Background(), teamSkill(t, "read_context"), broken); got.Passed || !strings.Contains(strings.Join(got.Problems, " "), "resource.id") {
		t.Fatalf("evidence without a resource passed: %+v", got)
	}
}

// replies answers every case with a fixed summary, citing the evidence.
type replies struct{ summary string }

func (r replies) Descriptor() rm.Descriptor {
	return rm.Descriptor{Provider: "test", Model: "fixed", Protocol: "test", Local: true}
}

func (r replies) Turn(_ context.Context, req rm.Request, _ func(rm.Progress) error) (rm.Response, error) {
	var intro struct {
		EvidenceDigest string `json:"evidenceDigest"`
	}
	_ = json.Unmarshal([]byte(req.Messages[0].Text), &intro)
	args := fmt.Sprintf(`{"summary":%q,"evidenceDigests":[%q],"limitations":["Half the window has no data."]}`, r.summary, intro.EvidenceDigest)
	return rm.Response{Calls: []rm.Call{{ID: "f", Name: "finish_review", Arguments: json.RawMessage(args)}}, Native: json.RawMessage(`{}`)}, nil
}

// The behaviour tier asks the model and checks the answer's phrases.
func TestEvaluateCaseChecksWhatTheAnswerSays(t *testing.T) {
	skill := teamSkill(t, "read_context")
	good := EvaluateCase(context.Background(), replies{"Budget impact is unknown: coverage is 50%."}, skill, partial)
	if !good.Passed || good.Answer == "" {
		t.Fatalf("%+v", good)
	}
	bad := EvaluateCase(context.Background(), replies{"Checkout is within target."}, skill, partial)
	if bad.Passed || len(bad.Problems) != 2 {
		t.Fatalf("%+v", bad)
	}
	if got := EvaluateCase(context.Background(), &scripted{}, skill, partial); got.Passed || !strings.Contains(got.Problems[0], "did not finish") {
		t.Fatalf("a model that never answered passed: %+v", got)
	}
}
