package reviewskills

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

// Team skills are written by a tenant. They run with the contract of the
// built-in model review skill: its schemas and evidence obligations, the
// read-only tools the team allowed, and the team's instructions after the
// server's. A run pins the compiled skill, so the runner never looks it up
// in a catalog another tenant could reach.

const teamBase = "reliability-review"

// FromTeam compiles one revision of a tenant Skill.
func FromTeam(name string, revision int64, spec v1.SkillSpec) (v1.ReviewSkill, error) {
	var base v1.ReviewSkill
	for _, c := range catalog {
		if c.skill.Metadata.Name == teamBase && c.skill.Metadata.Version == "1.0.0" {
			base = c.skill
		}
	}
	if base.Metadata.Name == "" {
		return v1.ReviewSkill{}, errors.New("base review skill missing")
	}
	tools := append([]string{}, spec.Tools...)
	tools = append(tools, "finish_review")
	s := v1.ReviewSkill{
		APIVersion: v1.APIVersion,
		Kind:       "ReviewSkill",
		Metadata:   v1.ReviewSkillMetadata{Name: name, Version: "r" + strconv.FormatInt(revision, 10)},
		Spec: v1.ReviewSkillSpec{
			DisplayName:         spec.DisplayName,
			Description:         spec.Description,
			Mode:                "model",
			ScopeKinds:          append([]string{}, spec.ScopeKinds...),
			ToolAllowlist:       tools,
			RequiredTools:       []string{},
			EvidenceObligations: append([]string{}, base.Spec.EvidenceObligations...),
			InputSchema:         base.Spec.InputSchema,
			OutputSchema:        base.Spec.OutputSchema,
			Instructions:        spec.Instructions,
		},
	}
	b, err := json.Marshal(s)
	if err != nil {
		return s, err
	}
	s.Digest = Digest(b)
	return s, nil
}

// TeamDigestValid reports whether a pinned team skill still has the digest
// it was compiled with.
func TeamDigestValid(s v1.ReviewSkill) bool {
	digest := s.Digest
	s.Digest = ""
	b, err := json.Marshal(s)
	return err == nil && digest != "" && Digest(b) == digest
}

// ValidateSkill checks a value against a skill's input or output schema.
func ValidateSkill(s v1.ReviewSkill, output bool, value any) error {
	schema := s.Spec.InputSchema
	if output {
		schema = s.Spec.OutputSchema
	}
	b, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	var parsed jsonschema.Schema
	if err = json.Unmarshal(b, &parsed); err != nil {
		return err
	}
	resolved, err := parsed.Resolve(nil)
	if err != nil {
		return err
	}
	b, err = json.Marshal(value)
	if err != nil {
		return err
	}
	var v any
	if json.Unmarshal(b, &v) != nil {
		return errors.New("invalid skill value")
	}
	if err = resolved.Validate(v); err != nil {
		return fmt.Errorf("skill schema mismatch: %w", err)
	}
	return nil
}
