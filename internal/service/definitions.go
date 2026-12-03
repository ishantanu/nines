package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gopkg.in/yaml.v3"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/api/v1beta1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/rules"
)

type ResourceRevision struct {
	Manifest any    `json:"manifest"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest"`
}
type ResourcePlan struct {
	MeasurementChanged bool     `json:"measurementChanged,omitempty"`
	Warnings           []string `json:"warnings,omitempty"`
	APIVersion         string   `json:"apiVersion"`
	Kind               string   `json:"kind"`
	Action             string   `json:"action"`
	ExpectedRevision   int64    `json:"expectedRevision"`
	Digest             string   `json:"digest"`
	Manifest           any      `json:"manifest"`
	Previous           any      `json:"previous,omitempty"`
	// Notes report defaults applied while converting the definition and
	// deprecations, so nothing is filled in silently.
	Notes []string `json:"notes,omitempty"`
}

func (s *Service) PlanDefinition(ctx context.Context, d model.Definition) (ResourcePlan, error) {
	d, err := s.ResolveJourney(ctx, d)
	if err != nil {
		return ResourcePlan{}, err
	}
	d = s.keepProvenance(ctx, d)
	p, err := s.planDefinition(ctx, d)
	p.Notes = append(d.Notes, s.experimentalFieldNotes(d)...)
	return p, err
}

// experimentalFieldNotes say when a definition sets a field that belongs to
// an experimental feature this server has turned off: it is stored, but
// does nothing until the feature is on.
func (s *Service) experimentalFieldNotes(d model.Definition) []string {
	if d.SLO == nil || s.IncidentsEnabled {
		return nil
	}
	if p := d.SLO.SLO().ErrorBudgetPolicy; p != nil && p.PostmortemAbove > 0 {
		return []string{"errorBudgetPolicy.postmortemAbove is experimental and has no effect until the burns feature is on (NINES_FEATURES=burns)"}
	}
	return nil
}

func (s *Service) planDefinition(ctx context.Context, d model.Definition) (ResourcePlan, error) {
	if d.Workflow != nil || d.Skill != nil {
		if !s.WorkflowsEnabled {
			return ResourcePlan{}, model.Invalid("Workflows and Skills need the workflows feature (NINES_FEATURES=workflows)")
		}
		return s.planAutomation(ctx, d)
	}
	if d.Binding != nil || d.DependencyMap != nil {
		return s.planTopology(ctx, d)
	}
	p := ResourcePlan{APIVersion: model.APIVersion, Kind: d.Kind(), Manifest: d.Manifest(), Digest: model.DefinitionDigest(d.Manifest()), Action: "create"}
	if d.Journey != nil {
		plan, err := s.PlanJourney(ctx, *d.Journey)
		if err != nil {
			return p, err
		}
		p.Action = plan.Action
		p.ExpectedRevision = plan.ExpectedRevision
		if plan.Previous != nil {
			p.Previous = plan.Previous
		}
		return p, nil
	}
	if d.SLO == nil {
		return p, model.Invalid("resource definition is required")
	}
	if err := d.SLO.Validate(); err != nil {
		return p, err
	}
	if err := s.ValidateSource(d.SLO.SLO()); err != nil {
		return p, err
	}
	if err := s.validateBindingReference(ctx, d.SLO.SLO()); err != nil {
		return p, err
	}
	if !d.SLO.SLO().AlertsEnabled() {
		p.Warnings = append(p.Warnings, "Lifecycle "+string(d.SLO.Spec.Lifecycle)+": measurements and recording rules remain enabled; Nines and generated provider burn alerts are disabled.")
	}
	if d.SLO.SLO().BadInterval != nil {
		p.Warnings = append(p.Warnings, "badInterval counts judged intervals, not events. Every judged interval weighs the same however busy it was, intervals with too few events are not judged, and burn policy minEvents and confidence then count intervals.")
	}
	for _, policy := range d.SLO.SLO().AlertPolicies() {
		if policy.Confidence > 0 {
			p.Warnings = append(p.Warnings, "confidence raises each burn window's required error rate when traffic is low. It makes alerts less likely to fire on a handful of failures, and can delay or suppress an alert for a very low-traffic service.")
			break
		}
	}
	for _, policy := range d.SLO.SLO().AlertPolicies() {
		if policy.MinEvents > 0 {
			p.Warnings = append(p.Warnings, "minEvents gates both alert windows by observed traffic count; it does not establish statistical confidence.")
			break
		}
	}
	if s.RuleManager != nil {
		if target, ok := s.RuleManager.TargetFor(d.SLO.SLO()); ok && target.AutoDeploy {
			p.Warnings = append(p.Warnings, "Saving this definition queues automatic recording and alert rule deployment under the data source policy. Activation and runtime evaluation are reported separately.")
		}
	}
	old, err := s.Store.Read(ctx, d.SLO.Metadata.Name)
	if errors.Is(err, model.ErrNotFound) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if old.SLO.Retired() {
		return p, model.Invalid("SLO is archived; its retained definition cannot be edited")
	}
	if old.SLO.RuleDestination != "" && rules.ConnectionID(d.SLO.SLO()) != rules.ConnectionID(old.SLO) {
		return p, model.Invalid("withdraw owned rules from the original connection before changing the SLO source")
	}
	if !old.SLO.AlertsEnabled() && d.SLO.SLO().AlertsEnabled() {
		p.Warnings = append(p.Warnings, "Promoting this SLO to committed enables its configured burn alerts. Review the thresholds, traffic guard and rule destination before applying.")
	}
	manifest := model.DefinitionFromSLO(old.SLO)
	p.ExpectedRevision = model.ConfigRevision(old.SLO)
	p.Previous = ResourceRevision{manifest, p.ExpectedRevision, model.DefinitionDigest(manifest)}
	if model.DefinitionDigest(manifest) != p.Digest {
		p.MeasurementChanged = MeasurementDigest(old.SLO) != MeasurementDigest(d.SLO.SLO())
		if p.MeasurementChanged {
			p.Warnings = append(p.Warnings, "This edit changes the measurement. The previous definition and retained evidence will be archived; active samples, coverage and measurement health start fresh. Review the rule destination and its automatic or manual delivery policy. Operator destination changes still require withdrawal from the original route.")
		}
		if old.SLO.Target != d.SLO.SLO().Target {
			if p.MeasurementChanged {
				p.Warnings = append(p.Warnings, "The target and the measurement both change, so reliability delivered under the previous measurement cannot be compared with the new target.")
			} else if x, statusErr := s.statusFromRecord(old, time.Time{}); statusErr == nil {
				p.Warnings = append(p.Warnings, model.ImplicitTargetNotes(old.SLO.Target, d.SLO.SLO().Target, x.Reliability, x.Coverage)...)
			}
		}
		p.Action = "update"
		return p, nil
	}
	p.Action = "unchanged"
	return p, nil
}
func (s *Service) ApplyDefinition(ctx context.Context, d model.Definition, expected int64) (ResourceRevision, error) {
	d, err := s.ResolveJourney(ctx, d)
	if err != nil {
		return ResourceRevision{}, err
	}
	d = s.keepProvenance(ctx, d)
	if d.SLO != nil {
		s.DefinitionMu.Lock()
		defer s.DefinitionMu.Unlock()
	}
	if expected < 0 {
		return ResourceRevision{}, model.Invalid("expected revision must be nonnegative")
	}
	if d.Workflow != nil || d.Skill != nil {
		if !s.WorkflowsEnabled {
			return ResourceRevision{}, model.Invalid("Workflows and Skills need the workflows feature (NINES_FEATURES=workflows)")
		}
		return s.applyAutomation(ctx, d, expected)
	}
	if d.Binding != nil || d.DependencyMap != nil {
		return s.applyTopology(ctx, d, expected)
	}
	if d.Journey != nil {
		r, err := s.ApplyJourney(ctx, *d.Journey, expected)
		return ResourceRevision{r.Manifest, r.Revision, r.Digest}, err
	}
	if d.SLO == nil {
		return ResourceRevision{}, model.Invalid("resource definition is required")
	}
	if err := d.SLO.Validate(); err != nil {
		return ResourceRevision{}, err
	}
	if err := s.validateBindingReference(ctx, d.SLO.SLO()); err != nil {
		return ResourceRevision{}, err
	}
	digest := model.DefinitionDigest(*d.SLO)
	if err := s.ValidateSource(d.SLO.SLO()); err != nil {
		return ResourceRevision{}, err
	}
	old, err := s.Store.Read(ctx, d.SLO.Metadata.Name)
	if err == nil {
		var result ResourceRevision
		err = s.Store.Update(ctx, d.SLO.Metadata.Name, func(r *model.Record) error {
			if r.SLO.Retired() {
				return model.Invalid("SLO is archived; its retained definition cannot be edited")
			}
			revision := model.ConfigRevision(r.SLO)
			if expected != revision {
				return model.ErrRevisionConflict
			}
			manifest := model.DefinitionFromSLO(r.SLO)
			if model.DefinitionDigest(manifest) == digest {
				result = ResourceRevision{manifest, revision, digest}
				return nil
			}
			next := d.SLO.SLO()
			if r.SLO.RuleDestination != "" && rules.ConnectionID(next) != rules.ConnectionID(r.SLO) {
				return model.Invalid("withdraw owned rules from the original connection before changing the SLO source")
			}
			next.RuleDestination = r.SLO.RuleDestination
			measurementChanged := MeasurementDigest(r.SLO) != MeasurementDigest(next)
			next.CreatedAt = r.SLO.CreatedAt
			next.Revision = revision + 1
			// A definition update ends an existing firing episode explicitly, then
			// starts evaluation of the new policy with a fresh pending timer.
			if len(r.Alert.Policies) > 0 {
				for name, state := range r.Alert.Policies {
					if state.Phase == "firing" {
						r.Events = append(r.Events, model.AlertEvent{ID: model.NewID(), SLOID: r.SLO.ID, Kind: "resolved", Reason: "configuration_changed", ConfigRevision: revision, Time: s.Now().UTC().Truncate(time.Duration(r.SLO.StepSeconds) * time.Second), Policy: name, Severity: state.Severity})
					}
				}
			} else if r.Alert.Phase == "firing" {
				r.Events = append(r.Events, model.AlertEvent{ID: model.NewID(), SLOID: r.SLO.ID, Kind: "resolved", Reason: "configuration_changed", ConfigRevision: revision, Time: s.Now().UTC().Truncate(time.Duration(r.SLO.StepSeconds) * time.Second)})
			}
			r.SLO = next
			// Store.Update archives the previous definition and observations atomically.
			// New measurement identities cannot reuse old interval counts or health.
			if measurementChanged {
				r.Points = map[int64]model.Point{}
			}
			if measurementChanged || next.ProviderWindow != nil {
				r.Windows = nil
				var measurement *v1.BindingHealth
				if previous := r.Collection.Measurement; previous != nil && !measurementChanged {
					copy := *previous
					copy.SLORevision = next.Revision
					measurement = &copy
				}
				r.Collection = v1.CollectionHealth{State: "not_observed", Measurement: measurement}
			}
			r.Alert = model.AlertState{Phase: "inactive"}
			result = ResourceRevision{*d.SLO, next.Revision, digest}
			return nil
		})
		return result, err
	}
	_ = old

	if !errors.Is(err, model.ErrNotFound) {
		return ResourceRevision{}, err
	}
	if expected != 0 {
		return ResourceRevision{}, model.ErrRevisionConflict
	}
	if err = s.Create(ctx, d.SLO.SLO()); err != nil {
		if errors.Is(err, model.ErrConflict) {
			err = model.ErrRevisionConflict
		}
		return ResourceRevision{}, err
	}
	return ResourceRevision{*d.SLO, 1, digest}, nil
}

func sourceID(name string) string {
	if name == "" {
		return "primary"
	}
	return name
}

// MeasurementDigest is shared by the API and optional Kubernetes controller so
// measurement edits can archive and reset observations without reinterpreting history.
func MeasurementDigest(s model.SLO) string {
	language := s.QueryLanguage
	if language == "promql" {
		language = ""
	}
	return model.DefinitionDigest(struct {
		Measurement                            *v1.MeasurementSpec
		Window                                 *v1.ProviderWindow
		Binding                                *v1.BindingReference
		Service, Source, Good, Total, Language string
		Step                                   int64
	}{s.Measurement, s.ProviderWindow, s.MeasurementBinding, s.Service, sourceID(s.Source), s.GoodQuery, s.TotalQuery, language, s.StepSeconds})
}

// ResolveJourney re-converts a v1beta1 journey with the tenant's SLOs, so an
// omitted link dimension follows the linked SLO's type and a contradicting one
// is refused. Offline parsing cannot see the SLOs and assumes availability.
func (s *Service) ResolveJourney(ctx context.Context, d model.Definition) (model.Definition, error) {
	if d.BetaJourney == nil {
		return d, nil
	}
	hub, notes, err := d.BetaJourney.ToHub(s.sloLookup(ctx))
	if err != nil {
		return d, model.Invalid("%v", err)
	}
	j := model.Journey(hub)
	if err = j.Validate(); err != nil {
		return d, err
	}
	d.Journey, d.Notes = &j, notes
	return d, nil
}

// ExportYAML renders a stored definition in the requested apiVersion:
// v1beta1 by default, or v1alpha1 while it remains supported. Digests and
// revision checks always use the stored form, so the choice never changes
// them.
func (s *Service) ExportYAML(ctx context.Context, d model.Definition, apiVersion string) ([]byte, error) {
	switch apiVersion {
	case "", v1beta1.APIVersion:
	case model.APIVersion:
		return yaml.Marshal(d.Manifest())
	default:
		return nil, model.Invalid("unsupported apiVersion %q; use %s or %s", apiVersion, v1beta1.APIVersion, model.APIVersion)
	}
	var out any
	switch {
	case d.SLO != nil:
		out = v1beta1.FromHub(v1.ServiceLevelObjective(*d.SLO))
	case d.Journey != nil:
		out = v1beta1.JourneyFromHub(v1.CriticalUserJourney(*d.Journey), s.sloLookup(ctx))
	case d.Binding != nil:
		out = v1beta1.BindingFromHub(v1.MeasurementBinding(*d.Binding))
	case d.DependencyMap != nil:
		out = v1beta1.DependencyMapFromHub(v1.ServiceDependencyMap(*d.DependencyMap))
	case d.Workflow != nil:
		out = v1beta1.WorkflowFromHub(v1.Workflow(*d.Workflow))
	case d.Skill != nil:
		out = v1beta1.SkillFromHub(v1.Skill(*d.Skill))
	default:
		return nil, model.Invalid("resource definition is required")
	}
	return yaml.Marshal(out)
}

func (s *Service) sloLookup(ctx context.Context) v1beta1.SLOLookup {
	return func(id string) (v1.SLOSpec, bool) {
		r, err := s.Store.Read(ctx, id)
		if err != nil {
			return v1.SLOSpec{}, false
		}
		return model.DefinitionFromSLO(r.SLO).Spec, true
	}
}

// keepProvenance carries an SLO's server-owned provenance (spec.intent, set
// when it was created from a goal) into a v1beta1 update, which cannot
// express it. Without this, editing such an SLO as v1beta1 would erase how it
// was made, including its recorded exclusions.
func (s *Service) keepProvenance(ctx context.Context, d model.Definition) model.Definition {
	if d.SLO == nil || d.SourceAPIVersion != v1beta1.APIVersion {
		return d
	}
	r, err := s.Store.Read(ctx, d.SLO.Metadata.Name)
	stored := err == nil
	slo := *d.SLO
	if stored && slo.Spec.Intent == nil && r.SLO.Intent != nil {
		slo.Spec.Intent = r.SLO.Intent
	}
	// A v1beta1 binding reference says only which binding is measured; the
	// queries or window come from that binding revision. Keep the stored ones
	// for the same revision (older SLOs may use per-interval queries), or
	// derive the window as compiling the binding does.
	if ref := slo.Spec.MeasurementBinding; ref != nil && slo.Spec.GoodQuery == "" && slo.Spec.TotalQuery == "" && slo.Spec.ProviderWindow == nil {
		if stored && r.SLO.MeasurementBinding != nil && *r.SLO.MeasurementBinding == *ref {
			slo.Spec.GoodQuery, slo.Spec.TotalQuery, slo.Spec.ProviderWindow = r.SLO.GoodQuery, r.SLO.TotalQuery, r.SLO.ProviderWindow
		} else if rev, err := s.ReadTopology(ctx, v1.BindingKind, ref.Name, ref.Revision); err == nil && rev.Digest == ref.Digest {
			var b model.MeasurementBinding
			if json.Unmarshal(rev.Manifest, &b) == nil {
				slo.Spec.ProviderWindow = BindingWindow(b)
			}
		}
	}
	d.SLO = &slo
	return d
}
