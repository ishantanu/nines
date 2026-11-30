package model

import (
	"strings"
	"testing"
)

const workflowYAML = `apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: checkout-burn-triage, project: shop}
spec:
  displayName: Triage checkout burns
  trigger:
    burnOpened: {journeys: [checkout], coverage: [alerted, silent]}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: triage
      runSkill: {skill: checkout-triage, question: 'What changed before the burn?'}
    - id: approve
      if: {step: triage, outcome: findings}
      requireApproval: {reason: Check the findings before paging.}
    - id: follow-up
      addActionItem: {title: Review checkout alerts, kind: detect, owner: payments}
    - id: notify
      notify: {message: Checkout triage finished.}
`

const skillYAML = `apiVersion: nines.dev/v1beta1
kind: Skill
metadata: {name: checkout-triage, project: shop}
spec:
  displayName: Checkout triage
  scopeKinds: [CriticalUserJourney]
  tools: [read_context, read_assessment]
  instructions: Compare the burn with the journey's linked SLOs. Separate facts from hypotheses.
`

func TestWorkflowAndSkillParseFromV1beta1(t *testing.T) {
	d, err := ParseDefinition([]byte(workflowYAML))
	if err != nil || d.Workflow == nil || d.Kind() != "Workflow" || d.Workflow.APIVersion != APIVersion || len(d.Workflow.Spec.Steps) != 5 || d.Metadata().Name != "checkout-burn-triage" {
		t.Fatalf("%+v %v", d, err)
	}
	k, err := ParseDefinition([]byte(skillYAML))
	if err != nil || k.Skill == nil || k.Kind() != "Skill" || k.Skill.Spec.Tools[1] != "read_assessment" {
		t.Fatalf("%+v %v", k, err)
	}
}

func TestWorkflowValidation(t *testing.T) {
	for name, tc := range map[string]struct{ from, to, want string }{
		"two triggers":            {"burnOpened: {journeys: [checkout], coverage: [alerted, silent]}", "{manual: {}, burnOpened: {}}", "exactly one of manual"},
		"no trigger":              {"burnOpened: {journeys: [checkout], coverage: [alerted, silent]}", "{}", "exactly one of manual"},
		"unknown coverage":        {"coverage: [alerted, silent]", "coverage: [paged]", "trigger coverage"},
		"bad cron":                {"burnOpened: {journeys: [checkout], coverage: [alerted, silent]}", "schedule: {cron: '61 * * * *', slos: [checkout]}", "field 1"},
		"schedule without target": {"burnOpened: {journeys: [checkout], coverage: [alerted, silent]}", "schedule: {cron: '0 9 * * 1'}", "name the SLOs or journeys"},
		"action item off a burn":  {"burnOpened: {journeys: [checkout], coverage: [alerted, silent]}", "manual: {}", "addActionItem needs a burnOpened"},
		"two actions in a step":   {"captureEvidence: {}", "captureEvidence: {}\n      notify: {}", "exactly one of captureEvidence"},
		"duplicate step id":       {"id: notify", "id: evidence", "unique id"},
		"if on a later step":      {"if: {step: triage, outcome: findings}", "if: {step: notify, outcome: findings}", "earlier step"},
		"unknown outcome":         {"outcome: findings}", "outcome: maybe}", "earlier step and an outcome"},
		"empty question":          {"question: 'What changed before the burn?'", "question: ' '", "runSkill.question"},
		"bad action kind":         {"kind: detect", "kind: fix", "prevent, detect or mitigate"},
	} {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(workflowYAML, tc.from, tc.to, 1)
			if body == workflowYAML {
				t.Fatal("fixture did not change")
			}
			if _, err := ParseDefinition([]byte(body)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSkillValidation(t *testing.T) {
	for name, tc := range map[string]struct{ from, to, want string }{
		"built-in name":   {"name: checkout-triage", "name: reliability-review", "is built in"},
		"write tool":      {"tools: [read_context, read_assessment]", "tools: [apply_definition]", "tools: use each of"},
		"no scope":        {"scopeKinds: [CriticalUserJourney]", "scopeKinds: []", "scopeKinds"},
		"long text":       {"instructions: Compare", "instructions: " + strings.Repeat("x", 4001) + " Compare", "instructions: 1 to 4000"},
		"no display name": {"displayName: Checkout triage", "displayName: ''", "displayName"},
	} {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(skillYAML, tc.from, tc.to, 1)
			if _, err := ParseDefinition([]byte(body)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestParseCron(t *testing.T) {
	c, err := ParseCron("*/15 9-17 * * 1-5")
	if err != nil || !c.Minute[0] || !c.Minute[45] || c.Minute[10] || !c.Hour[9] || c.Hour[18] || c.Weekday[0] || !c.Weekday[5] || !c.Day[31] {
		t.Fatal(c, err)
	}
	if c, err = ParseCron("0 9 * * 1"); err != nil || !c.Weekday[1] || c.Weekday[2] {
		t.Fatal(c, err)
	}
	if c, err = ParseCron("5/20 * * * *"); err != nil || !c.Minute[5] || !c.Minute[25] || c.Minute[0] {
		t.Fatal(c, err)
	}
	for _, bad := range []string{"", "* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *", "* * * 13 *", "* * * * 7", "5-1 * * * *", "*/0 * * * *", "a * * * *"} {
		if _, err := ParseCron(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
