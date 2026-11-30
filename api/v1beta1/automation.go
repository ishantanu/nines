package v1beta1

import (
	"fmt"

	v1alpha1 "github.com/ishantanu/nines/api/v1alpha1"
)

const (
	WorkflowKind = v1alpha1.WorkflowKind
	SkillKind    = v1alpha1.SkillKind
)

// Workflow and Skill were introduced in v1beta1; their stored form is the
// same shape under the v1alpha1 apiVersion.
type (
	SkillSpec    = v1alpha1.SkillSpec
	WorkflowSpec = v1alpha1.WorkflowSpec
)

type Skill struct {
	APIVersion string    `json:"apiVersion" yaml:"apiVersion"`
	Kind       string    `json:"kind" yaml:"kind"`
	Metadata   Metadata  `json:"metadata" yaml:"metadata"`
	Spec       SkillSpec `json:"spec" yaml:"spec"`
}

type Workflow struct {
	APIVersion string       `json:"apiVersion" yaml:"apiVersion"`
	Kind       string       `json:"kind" yaml:"kind"`
	Metadata   Metadata     `json:"metadata" yaml:"metadata"`
	Spec       WorkflowSpec `json:"spec" yaml:"spec"`
}

func (s Skill) ToHub() (v1alpha1.Skill, error) {
	if s.APIVersion != APIVersion || s.Kind != SkillKind {
		return v1alpha1.Skill{}, fmt.Errorf("expected apiVersion %s and kind %s", APIVersion, SkillKind)
	}
	return v1alpha1.Skill{APIVersion: v1alpha1.APIVersion, Kind: SkillKind, Metadata: s.Metadata, Spec: s.Spec}, nil
}

func SkillFromHub(h v1alpha1.Skill) Skill {
	return Skill{APIVersion: APIVersion, Kind: SkillKind, Metadata: h.Metadata, Spec: h.Spec}
}

func (w Workflow) ToHub() (v1alpha1.Workflow, error) {
	if w.APIVersion != APIVersion || w.Kind != WorkflowKind {
		return v1alpha1.Workflow{}, fmt.Errorf("expected apiVersion %s and kind %s", APIVersion, WorkflowKind)
	}
	return v1alpha1.Workflow{APIVersion: v1alpha1.APIVersion, Kind: WorkflowKind, Metadata: w.Metadata, Spec: w.Spec}, nil
}

func WorkflowFromHub(h v1alpha1.Workflow) Workflow {
	return Workflow{APIVersion: APIVersion, Kind: WorkflowKind, Metadata: h.Metadata, Spec: h.Spec}
}
