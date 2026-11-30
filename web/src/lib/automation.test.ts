import { expect, test } from "vitest";
import {
  fromYAML,
  idList,
  keepConditionsValid,
  newStep,
  newWorkflow,
  stepKind,
  stepSummary,
  toYAML,
  type WorkflowResource,
} from "./automation";

test("the builder's resource and its YAML round-trip exactly", () => {
  const w = newWorkflow("shop");
  w.metadata.name = "checkout-triage";
  w.spec.displayName = "Checkout triage";
  w.spec.trigger = { schedule: { cron: "0 9 * * 1", slos: ["checkout"] } };
  w.spec.steps.push({
    id: "approve",
    if: { step: "run-skill", outcome: "findings" },
    requireApproval: { reason: "Check findings." },
  });
  const text = toYAML(w);
  expect(text).toContain("cron: 0 9 * * 1");
  expect(fromYAML<WorkflowResource>(text, "Workflow")).toEqual(w);
});

test("YAML of another kind or version is refused", () => {
  expect(() =>
    fromYAML("kind: Skill\napiVersion: nines.dev/v1beta1\n", "Workflow"),
  ).toThrow("kind Workflow");
  expect(() => fromYAML("- a\n- b\n", "Workflow")).toThrow("one resource");
  expect(() =>
    fromYAML("apiVersion: nines.dev/v1beta1\nkind: Workflow\n", "Workflow"),
  ).toThrow("metadata and spec");
});

test("new steps get unique IDs and say what they do", () => {
  const first = newStep("runSkill", []);
  const second = newStep("runSkill", [first.id]);
  expect(first.id).toBe("run-skill");
  expect(second.id).toBe("run-skill-2");
  expect(stepKind(second)).toBe("runSkill");
  expect(stepSummary(newStep("notify", []))).toBe(
    "Signed event to the webhook",
  );
  expect(newStep("proposeJourneyChange", []).id).toBe("propose-journey-change");
});

test("ID lists drop blanks", () => {
  expect(idList(" a, ,b ,")).toEqual(["a", "b"]);
});

test("conditions that no longer name an earlier step are dropped", () => {
  const { steps, dropped } = keepConditionsValid([
    { id: "notify", if: { step: "triage", outcome: "findings" }, notify: {} },
    {
      id: "triage",
      runSkill: { skill: "reliability-review", question: "Why?" },
    },
    {
      id: "approve",
      if: { step: "triage", outcome: "findings" },
      requireApproval: {},
    },
  ]);
  expect(dropped).toEqual(["notify"]);
  expect(steps[0].if).toBeUndefined();
  expect(steps[2].if).toEqual({ step: "triage", outcome: "findings" });
});
