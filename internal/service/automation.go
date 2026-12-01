package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
)

// Tenant Workflows and Skills are saved like other definitions. A saved
// revision does nothing until a person other than its author approves it;
// the newest approved revision is the active one.

const automationApprovalNote = "A saved revision runs only after a person other than its author approves it."

func (s *Service) automationStore() (store.AutomationStore, error) {
	st, ok := s.Store.(store.AutomationStore)
	if !ok {
		return nil, model.ErrUnavailable
	}
	return st, nil
}

func actorOf(ctx context.Context) (tenancy.Principal, error) {
	p, ok := tenancy.FromContext(ctx)
	if !ok || p.Subject == "" {
		return p, model.Invalid("saving or approving a workflow or skill needs a signed-in identity")
	}
	return p, nil
}

// validateAutomationReferences checks that what a Workflow names exists.
func (s *Service) validateAutomationReferences(ctx context.Context, d model.Definition) error {
	if d.Workflow == nil {
		return nil
	}
	spec := d.Workflow.Spec
	slos, journeys := []string{}, []string{}
	t := spec.Trigger
	for _, b := range []*v1.BurnTrigger{t.BurnOpened, t.BurnClosed} {
		if b != nil {
			slos, journeys = append(slos, b.SLOs...), append(journeys, b.Journeys...)
		}
	}
	if t.BudgetState != nil {
		slos = append(slos, t.BudgetState.SLOs...)
	}
	if t.Schedule != nil {
		slos, journeys = append(slos, t.Schedule.SLOs...), append(journeys, t.Schedule.Journeys...)
	}
	for _, step := range spec.Steps {
		if step.RunSkill != nil && !slices.Contains(model.BuiltinReviewSkills, step.RunSkill.Skill) {
			st, err := s.automationStore()
			if err != nil {
				return err
			}
			if _, err = st.AutomationRevisions(ctx, v1.SkillKind, step.RunSkill.Skill); errors.Is(err, model.ErrNotFound) {
				return model.Invalid("step %s runs unknown skill %s; apply the Skill first, or use %s", step.ID, step.RunSkill.Skill, strings.Join(model.BuiltinReviewSkills, ", "))
			} else if err != nil {
				return err
			}
		}
	}
	for _, id := range slos {
		if _, err := s.Store.Read(ctx, id); err != nil {
			return model.Invalid("workflow names unknown SLO %s", id)
		}
	}
	for _, id := range journeys {
		if s.Journeys == nil {
			return model.Invalid("journeys are not available")
		}
		if _, err := s.Journeys.JourneyRevision(ctx, id, 0); err != nil {
			return model.Invalid("workflow names unknown journey %s", id)
		}
	}
	return nil
}

func (s *Service) planAutomation(ctx context.Context, d model.Definition) (ResourcePlan, error) {
	p := ResourcePlan{APIVersion: model.APIVersion, Kind: d.Kind(), Manifest: d.Manifest(), Digest: model.DefinitionDigest(d.Manifest()), Action: "create", Warnings: []string{automationApprovalNote}}
	if err := s.validateAutomationReferences(ctx, d); err != nil {
		return p, err
	}
	st, err := s.automationStore()
	if err != nil {
		return p, err
	}
	list, err := st.AutomationRevisions(ctx, d.Kind(), d.Metadata().Name)
	if errors.Is(err, model.ErrNotFound) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	latest := list[len(list)-1]
	p.ExpectedRevision = latest.Revision
	p.Previous = ResourceRevision{json.RawMessage(latest.Manifest), latest.Revision, latest.Digest}
	p.Action = "update"
	if latest.Digest == p.Digest {
		p.Action = "unchanged"
	}
	return p, nil
}

func (s *Service) applyAutomation(ctx context.Context, d model.Definition, expected int64) (ResourceRevision, error) {
	actor, err := actorOf(ctx)
	if err != nil {
		return ResourceRevision{}, err
	}
	if err = s.validateAutomationReferences(ctx, d); err != nil {
		return ResourceRevision{}, err
	}
	st, err := s.automationStore()
	if err != nil {
		return ResourceRevision{}, err
	}
	b, err := json.Marshal(d.Manifest())
	if err != nil {
		return ResourceRevision{}, err
	}
	next := model.AutomationRevision{Kind: d.Kind(), Name: d.Metadata().Name, Digest: model.DefinitionDigest(d.Manifest()), Manifest: b, SavedAt: s.Now().UTC(), SavedBy: actor.Subject, SavedByName: actor.Name}
	r, err := st.SaveAutomation(ctx, next, expected)
	return ResourceRevision{json.RawMessage(r.Manifest), r.Revision, r.Digest}, err
}

func automationRevision(r model.AutomationRevision) v1.AutomationRevision {
	return v1.AutomationRevision{Kind: r.Kind, Name: r.Name, Revision: r.Revision, Digest: r.Digest, Manifest: json.RawMessage(r.Manifest), SavedAt: r.SavedAt, SavedBy: r.SavedBy, SavedByName: r.SavedByName, Approval: r.Approval, Evaluations: r.Evaluations}
}

func automationResource(list []model.AutomationRevision) v1.AutomationResource {
	latest := list[len(list)-1]
	out := v1.AutomationResource{Kind: latest.Kind, Name: latest.Name, Latest: automationRevision(latest)}
	var header struct {
		Spec struct {
			DisplayName string `json:"displayName"`
		} `json:"spec"`
	}
	if json.Unmarshal(latest.Manifest, &header) == nil {
		out.DisplayName = header.Spec.DisplayName
	}
	for n := len(list) - 1; n >= 0; n-- {
		if list[n].Approval != nil {
			active := automationRevision(list[n])
			out.Active = &active
			break
		}
	}
	return out
}

func validAutomationKind(kind string) error {
	if kind != v1.WorkflowKind && kind != v1.SkillKind {
		return model.Invalid("kind must be %s or %s", v1.WorkflowKind, v1.SkillKind)
	}
	return nil
}

// Automations lists Workflows or Skills with their latest and active
// revisions.
func (s *Service) Automations(ctx context.Context, kind string) ([]v1.AutomationResource, error) {
	if err := validAutomationKind(kind); err != nil {
		return nil, err
	}
	st, err := s.automationStore()
	if err != nil {
		return nil, err
	}
	all, err := st.Automations(ctx, kind)
	if err != nil {
		return nil, err
	}
	caller, _ := tenancy.FromContext(ctx)
	out := []v1.AutomationResource{}
	for _, list := range all {
		r := automationResource(list)
		r.CanApprove = (caller.Role == "owner" || caller.Role == "editor") && caller.Subject != "" && caller.Subject != r.Latest.SavedBy && r.Latest.Approval == nil
		out = append(out, r)
	}
	return out, nil
}

// AutomationRevisions lists every revision of one Workflow or Skill, newest
// first.
func (s *Service) AutomationRevisions(ctx context.Context, kind, name string) ([]v1.AutomationRevision, error) {
	if err := validAutomationKind(kind); err != nil {
		return nil, err
	}
	st, err := s.automationStore()
	if err != nil {
		return nil, err
	}
	list, err := st.AutomationRevisions(ctx, kind, name)
	if err != nil {
		return nil, err
	}
	out := make([]v1.AutomationRevision, 0, len(list))
	for n := len(list) - 1; n >= 0; n-- {
		out = append(out, automationRevision(list[n]))
	}
	return out, nil
}

// RecordSkillEvaluation keeps an evaluation on the Skill revision it
// evaluated, at that revision's digest.
func (s *Service) RecordSkillEvaluation(ctx context.Context, name string, revision int64, digest string, e v1.SkillEvaluation) (v1.AutomationRevision, error) {
	st, err := s.automationStore()
	if err != nil {
		return v1.AutomationRevision{}, err
	}
	r, err := st.RecordEvaluation(ctx, v1.SkillKind, name, revision, digest, e)
	return automationRevision(r), err
}

// ApproveAutomation activates one revision. The approver is an owner or
// editor other than the revision's author, and names the digest they read.
func (s *Service) ApproveAutomation(ctx context.Context, kind, name string, revision int64, digest, reason string) (v1.AutomationRevision, error) {
	if err := validAutomationKind(kind); err != nil {
		return v1.AutomationRevision{}, err
	}
	actor, err := actorOf(ctx)
	if err != nil {
		return v1.AutomationRevision{}, err
	}
	if actor.Role != "owner" && actor.Role != "editor" {
		return v1.AutomationRevision{}, model.Invalid("approving a workflow or skill needs the owner or editor role")
	}
	if len(reason) > 500 {
		return v1.AutomationRevision{}, model.Invalid("reason: at most 500 bytes")
	}
	st, err := s.automationStore()
	if err != nil {
		return v1.AutomationRevision{}, err
	}
	r, err := st.ApproveAutomation(ctx, kind, name, revision, digest, v1.AutomationApproval{By: actor.Subject, ByName: actor.Name, At: s.Now().UTC(), Reason: strings.TrimSpace(reason)})
	return automationRevision(r), err
}
