package automation

import (
	"context"
	"encoding/json"
	"fmt"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/investigation"
	"github.com/ishantanu/nines/internal/model"
	rm "github.com/ishantanu/nines/internal/reviewmodel"
	"github.com/ishantanu/nines/internal/tenancy"
	"github.com/ishantanu/nines/reviewskills"
)

// CompileSkill turns a Skill manifest into the review skill it runs as.
func CompileSkill(name string, revision int64, spec v1.SkillSpec) (v1.ReviewSkill, error) {
	return reviewskills.FromTeam(name, revision, spec)
}

// SuiteDigest identifies a skill's evals, so a result says exactly which
// cases it covers.
func SuiteDigest(evals []v1.SkillEval) string {
	b, _ := json.Marshal(evals)
	return digest(b)
}

// Evaluate runs a skill's evals. The contract tier needs no model; the
// behaviour tier asks reviewer each case.
func Evaluate(ctx context.Context, tier string, reviewer rm.Model, skill v1.ReviewSkill, evals []v1.SkillEval) (v1.SkillEvaluation, error) {
	out := v1.SkillEvaluation{Tier: tier, SuiteDigest: SuiteDigest(evals), Total: len(evals), Cases: []v1.SkillEvalCaseResult{}}
	if len(evals) == 0 {
		return out, model.Invalid("the skill has no evals; add cases under spec.evals")
	}
	if tier == "behaviour" {
		if reviewer == nil {
			return out, model.Invalid("no model is configured for reviews; the behaviour tier needs one")
		}
		route := reviewer.Descriptor()
		out.Model = &route
	} else if tier != "contract" {
		return out, model.Invalid("tier is contract or behaviour")
	}
	for _, c := range evals {
		var r v1.SkillEvalCaseResult
		if tier == "behaviour" {
			r = investigation.EvaluateCase(ctx, reviewer, skill, c)
		} else {
			r = investigation.ContractCase(ctx, skill, c)
		}
		if r.Passed {
			out.Passed++
		}
		out.Cases = append(out.Cases, r)
	}
	return out, nil
}

// EvaluateSkill runs a Skill revision's evals and records the result on
// that revision. People with the owner or editor role run evaluations; the
// behaviour tier uses the tenant's configured review model.
func (e *Engine) EvaluateSkill(ctx context.Context, name string, revision int64, tier string) (v1.SkillEvaluation, error) {
	p, ok := tenancy.FromContext(ctx)
	if !ok || (p.Role != "owner" && p.Role != "editor") {
		return v1.SkillEvaluation{}, model.Invalid("evaluating a skill needs the owner or editor role")
	}
	revs, err := e.Service.AutomationRevisions(ctx, v1.SkillKind, name)
	if err != nil {
		return v1.SkillEvaluation{}, err
	}
	for _, r := range revs {
		if r.Revision != revision {
			continue
		}
		b, _ := json.Marshal(r.Manifest)
		var k v1.Skill
		if err = json.Unmarshal(b, &k); err != nil {
			return v1.SkillEvaluation{}, err
		}
		skill, err := CompileSkill(name, r.Revision, k.Spec)
		if err != nil {
			return v1.SkillEvaluation{}, err
		}
		var m rm.Model
		if e.Model != nil {
			m = e.Model()
		}
		result, err := Evaluate(ctx, tier, m, skill, k.Spec.Evals)
		if err != nil {
			return result, err
		}
		result.At, result.By = e.now(), displayName(p)
		if _, err = e.Service.RecordSkillEvaluation(ctx, name, r.Revision, r.Digest, result); err != nil {
			return result, err
		}
		return result, nil
	}
	return v1.SkillEvaluation{}, fmt.Errorf("skill %s revision %d: %w", name, revision, model.ErrNotFound)
}
