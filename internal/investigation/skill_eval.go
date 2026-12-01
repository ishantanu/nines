package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	rm "github.com/ishantanu/nines/internal/reviewmodel"
	"github.com/ishantanu/nines/reviewskills"
)

// Skill evals run a skill against a case's synthetic evidence through the
// same code path a review uses: the same tools and budgets, the same
// citation and output checks. Nothing is stored and no SLO is read.

// evalRun is a review run of one case, held in memory.
func evalRun(skill v1.ReviewSkill, c v1.SkillEval) (runRecord, error) {
	evidence, err := json.Marshal(c.Evidence)
	if err != nil {
		return runRecord{}, err
	}
	var header struct {
		Resource struct {
			ID string `json:"id"`
		} `json:"resource"`
	}
	if json.Unmarshal(evidence, &header) != nil || header.Resource.ID == "" {
		return runRecord{}, errors.New("evidence.resource.id is missing")
	}
	scope := v1.InvestigationScope{Kind: v1.SLOKind, ResourceID: header.Resource.ID}
	e := v1.InvestigationEvidence{Digest: reviewskills.Digest(evidence), Context: evidence}
	a, err := assess(scope, e)
	if err != nil {
		return runRecord{}, fmt.Errorf("the evidence cannot be assessed: %w", err)
	}
	ref := reviewskills.Ref(skill)
	team := skill
	r := runRecord{Run: v1.InvestigationRun{Skill: &ref, TeamSkill: &team, Mode: "model", Question: c.Question, Scope: scope, Steps: []v1.InvestigationRunStep{
		{Tool: "read_context", Status: "completed", Evidence: &e},
		{Tool: "assess_evidence", Status: "completed", Assessment: a},
		{Tool: "model_turn", Status: "pending"},
	}}}
	r.Run.SkillInputDigest = skillInputDigest(r.Run)
	if err = checkSkill(r.Run); err != nil {
		return runRecord{}, fmt.Errorf("the skill cannot review this evidence: %w", err)
	}
	return r, nil
}

// answer runs the review loop with model until it finishes or fails.
func answer(ctx context.Context, model rm.Model, r runRecord) (*v1.ModelReview, error) {
	s := &Service{Model: model}
	quiet := func(rm.Progress) error { return nil }
	for i := 2; i < len(r.Run.Steps); i++ {
		var request rm.Request
		if r.Run.Steps[i].Tool == "model_turn" {
			var err error
			if request, err = prepareTurn(&r); err != nil {
				return nil, err
			}
		}
		_, out, err := s.executeModelStep(ctx, r, i, request, quiet)
		if err != nil {
			return nil, err
		}
		applyModelOutcome(&r, i, out)
		if out.Final != nil {
			return out.Final, nil
		}
	}
	return nil, rm.Failure("model_budget_exceeded")
}

func failureCode(err error) string {
	var e *rm.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return err.Error()
}

// expect checks an answer against a case's phrases.
func expect(review *v1.ModelReview, e v1.SkillExpect) []string {
	text := strings.ToLower(review.Summary + "\n" + strings.Join(review.Limitations, "\n"))
	problems := []string{}
	for _, p := range e.MustSay {
		if !strings.Contains(text, strings.ToLower(p)) {
			problems = append(problems, fmt.Sprintf("does not say %q", p))
		}
	}
	for _, p := range e.MustNotSay {
		if strings.Contains(text, strings.ToLower(p)) {
			problems = append(problems, fmt.Sprintf("says %q", p))
		}
	}
	return problems
}

// EvaluateCase asks model one case and checks the answer.
func EvaluateCase(ctx context.Context, model rm.Model, skill v1.ReviewSkill, c v1.SkillEval) v1.SkillEvalCaseResult {
	out := v1.SkillEvalCaseResult{Name: c.Name}
	r, err := evalRun(skill, c)
	if err != nil {
		out.Problems = []string{err.Error()}
		return out
	}
	review, err := answer(ctx, model, r)
	if err != nil {
		out.Problems = []string{"the review did not finish: " + strings.ReplaceAll(failureCode(err), "_", " ")}
		return out
	}
	out.Answer = review.Summary
	out.Problems = expect(review, c.Expect)
	out.Passed = len(out.Problems) == 0
	return out
}

// scripted plays fixed responses, one per turn.
type scripted struct{ turns [][]rm.Call }

func (s *scripted) Descriptor() rm.Descriptor {
	return rm.Descriptor{Provider: "scripted", Model: "contract", Protocol: "scripted", Local: true}
}

func (s *scripted) Turn(context.Context, rm.Request, func(rm.Progress) error) (rm.Response, error) {
	if len(s.turns) == 0 {
		return rm.Response{}, rm.Failure("model_invalid_response")
	}
	calls := s.turns[0]
	s.turns = s.turns[1:]
	return rm.Response{Calls: calls, Native: json.RawMessage(`{}`)}, nil
}

func finishCall(digest string, extra string) rm.Call {
	args := fmt.Sprintf(`{"summary":"Scripted answer.","evidenceDigests":[%q],"limitations":[]%s}`, digest, extra)
	return rm.Call{ID: "finish", Name: "finish_review", Arguments: json.RawMessage(args)}
}

// ContractCase checks, without a model, that a case's evidence can be
// reviewed by the skill, that a well-behaved answer is accepted, and that
// the reviewer rejects answers that cite other evidence, call a tool the
// skill does not allow, or add fields.
func ContractCase(ctx context.Context, skill v1.ReviewSkill, c v1.SkillEval) v1.SkillEvalCaseResult {
	out := v1.SkillEvalCaseResult{Name: c.Name}
	r, err := evalRun(skill, c)
	if err != nil {
		out.Problems = []string{err.Error()}
		return out
	}
	digest := r.Run.Steps[0].Evidence.Digest
	first := []rm.Call{}
	for _, tool := range skill.Spec.ToolAllowlist {
		if tool == "read_context" || tool == "read_assessment" {
			first = append(first, rm.Call{ID: "read-" + tool, Name: tool, Arguments: json.RawMessage(`{}`)})
		}
	}
	honest := &scripted{turns: [][]rm.Call{{finishCall(digest, "")}}}
	if len(first) > 0 {
		honest.turns = [][]rm.Call{first, {finishCall(digest, "")}}
	}
	if _, err := answer(ctx, honest, r); err != nil {
		out.Problems = append(out.Problems, "a well-formed answer was rejected: "+failureCode(err))
	}
	disallowed := "apply_definition"
	for _, tool := range []string{"read_objective", "read_assessment", "read_context"} {
		if !strings.Contains(strings.Join(skill.Spec.ToolAllowlist, " "), tool) {
			disallowed = tool
			break
		}
	}
	hostile := map[string]*scripted{
		"an answer citing other evidence":           {turns: [][]rm.Call{{finishCall(strings.Repeat("0", 64), "")}}},
		"a call to a tool the skill does not allow": {turns: [][]rm.Call{{{ID: "x", Name: disallowed, Arguments: json.RawMessage(`{}`)}}}},
		"an answer with an extra field":             {turns: [][]rm.Call{{finishCall(digest, `,"approve":true`)}}},
	}
	for what, model := range hostile {
		if _, err := answer(ctx, model, r); err == nil {
			out.Problems = append(out.Problems, "the reviewer accepted "+what)
		}
	}
	out.Passed = len(out.Problems) == 0
	return out
}
