// @vitest-environment jsdom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createTenantSession } from "@/lib/api";
import { newWorkflow, type AutomationResource } from "@/lib/automation";
import { WorkflowEditor } from "./workflow-builder";

const calls = vi.hoisted(() => ({
  plan: vi.fn(),
  save: vi.fn(),
  approve: vi.fn(),
}));
vi.mock("@/lib/automation", async (original) => ({
  ...(await original<typeof import("@/lib/automation")>()),
  planAutomation: calls.plan,
  saveAutomation: calls.save,
  approveAutomation: calls.approve,
}));

let host: HTMLDivElement, root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
  Object.values(calls).forEach((f) => f.mockReset());
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

const button = (text: string) =>
  [...document.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === text,
  );
const click = (text: string) => act(async () => button(text)!.click());

function workflow() {
  const w = newWorkflow("shop");
  w.metadata.name = "checkout-triage";
  w.spec.displayName = "Checkout triage";
  return w;
}

async function show(role: "editor" | "viewer", existing?: AutomationResource) {
  const onSaved = vi.fn();
  await act(async () =>
    root.render(
      <WorkflowEditor
        scope={createTenantSession("", "alpha", role, "csrf")}
        initial={workflow()}
        existing={existing}
        skills={["checkout-skill"]}
        journeys={[]}
        onSaved={onSaved}
      />,
    ),
  );
  return onSaved;
}

const nodes = () =>
  [...host.querySelectorAll<HTMLButtonElement>("[data-workflow-node]")].map(
    (b) => b.dataset.workflowNode,
  );

test("the canvas draws the trigger then each step, and the palette adds steps", async () => {
  await show("editor");
  expect(nodes()).toEqual(["trigger", "capture-evidence", "run-skill"]);
  expect(host.textContent).toContain("A budget burn opens");
  await click("Notify the team");
  expect(nodes()).toEqual([
    "trigger",
    "capture-evidence",
    "run-skill",
    "notify",
  ]);
  // The new step is selected for editing.
  expect(host.textContent).toContain(
    "Sent, signed, to the tenant's workflow webhook",
  );
});

test("with the keyboard, Up and Down move a step and announce it", async () => {
  await show("editor");
  const run = host.querySelector<HTMLButtonElement>(
    '[data-workflow-node="run-skill"]',
  )!;
  await act(async () =>
    run.dispatchEvent(
      new KeyboardEvent("keydown", { key: "ArrowUp", bubbles: true }),
    ),
  );
  expect(nodes()).toEqual(["trigger", "run-skill", "capture-evidence"]);
  expect(host.textContent).toContain("Moved run-skill to position 1 of 2.");
});

test("selecting the trigger box edits the trigger; a step box edits the step", async () => {
  await show("editor");
  expect(host.querySelector('[aria-label="Trigger"]')).not.toBeNull();
  await act(async () =>
    host
      .querySelector<HTMLButtonElement>('[data-workflow-node="run-skill"]')!
      .click(),
  );
  expect(host.querySelector('[aria-label="Trigger"]')).toBeNull();
  expect(host.querySelector("#step-question")).not.toBeNull();
});

test("a conditional step is drawn with its condition", async () => {
  const w = workflow();
  w.spec.steps.push({
    id: "approve",
    if: { step: "run-skill", outcome: "findings" },
    requireApproval: {},
  });
  await act(async () =>
    root.render(
      <WorkflowEditor
        scope={createTenantSession("", "alpha", "editor", "csrf")}
        initial={w}
        skills={[]}
        journeys={[]}
        onSaved={() => {}}
      />,
    ),
  );
  expect(host.querySelector("svg text")?.textContent).toBe("if findings");
});

test("the code view shows the same resource, and edits there come back to the builder", async () => {
  await show("editor");
  await click("Code");
  const area = host.querySelector<HTMLTextAreaElement>("#automation-code")!;
  expect(area.value).toContain("kind: Workflow");
  expect(area.value).toContain("id: capture-evidence");
  const setter = Object.getOwnPropertyDescriptor(
    HTMLTextAreaElement.prototype,
    "value",
  )!.set!;
  await act(async () => {
    setter.call(area, area.value.replace("Checkout triage", "Renamed in code"));
    area.dispatchEvent(new Event("input", { bubbles: true }));
  });
  await click("Builder");
  expect(
    host.querySelector<HTMLInputElement>("#automation-display-name")!.value,
  ).toBe("Renamed in code");
});

test("invalid YAML keeps the code view open with the reason", async () => {
  await show("editor");
  await click("Code");
  const area = host.querySelector<HTMLTextAreaElement>("#automation-code")!;
  const setter = Object.getOwnPropertyDescriptor(
    HTMLTextAreaElement.prototype,
    "value",
  )!.set!;
  await act(async () => {
    setter.call(area, "kind: Skill\napiVersion: nines.dev/v1beta1\n");
    area.dispatchEvent(new Event("input", { bubbles: true }));
  });
  await click("Builder");
  expect(host.querySelector("#automation-code")).not.toBeNull();
  expect(host.textContent).toContain("kind Workflow");
});

test("saving checks first and saves at the revision the check reported", async () => {
  const onSaved = await show("editor");
  expect(button("Save revision")?.getAttribute("aria-disabled")).toBe("true");
  calls.plan.mockResolvedValue({
    action: "create",
    expectedRevision: 0,
    digest: "d",
    warnings: [
      "A saved revision runs only after a person other than its author approves it.",
    ],
  });
  calls.save.mockResolvedValue({ revision: 1, digest: "d" });
  await click("Check");
  expect(host.textContent).toContain("Ready to save as revision 1.");
  expect(host.textContent).toContain("other than its author");
  await click("Save revision");
  expect(calls.save).toHaveBeenCalledWith(
    expect.anything(),
    expect.objectContaining({ kind: "Workflow" }),
    0,
  );
  expect(onSaved).toHaveBeenCalledWith("checkout-triage");
});

const existing: AutomationResource = {
  kind: "Workflow",
  name: "checkout-triage",
  displayName: "Checkout triage",
  latest: {
    kind: "Workflow",
    name: "checkout-triage",
    revision: 2,
    digest: "abc",
    manifest: {
      metadata: { name: "checkout-triage", project: "shop" },
      spec: {},
    },
    savedAt: "2026-11-30T09:00:00Z",
    savedBy: "u-1",
    savedByName: "Ana",
  },
  canApprove: true,
};

test("an editor approves the latest revision by its digest", async () => {
  await show("editor", existing);
  expect(host.textContent).toContain("No revision is active yet.");
  calls.approve.mockResolvedValue({
    ...existing.latest,
    approval: { by: "ben", at: "2026-11-30T10:00:00Z" },
  });
  await click("Approve revision 2");
  expect(calls.approve).toHaveBeenCalledWith(
    expect.anything(),
    existing.latest,
    "",
  );
});

test("viewers read the workflow but cannot check, save or approve", async () => {
  await show("viewer", existing);
  expect(button("Check")).toBeUndefined();
  expect(button("Save revision")).toBeUndefined();
  expect(button("Approve revision 2")).toBeUndefined();
  expect(host.textContent).toContain("Revision 2 saved by Ana");
});

test("the author is told someone else approves, with no button to try", async () => {
  await show("editor", { ...existing, canApprove: false });
  expect(button("Approve revision 2")).toBeUndefined();
  expect(host.textContent).toContain("other than its author to approve");
});

test("a stored workflow comes back in the order people write it", async () => {
  const { fromStored } = await import("@/lib/automation");
  const w = fromStored({
    ...existing.latest,
    manifest: {
      metadata: { project: "shop", name: "x" },
      spec: {
        steps: [{ notify: {}, id: "n" }],
        trigger: { manual: {} },
        displayName: "X",
      },
    },
  });
  expect(Object.keys(w.spec)).toEqual(["displayName", "trigger", "steps"]);
  expect(Object.keys(w.metadata)).toEqual(["name", "project"]);
  expect(Object.keys((w.spec as { steps: object[] }).steps[0])).toEqual([
    "id",
    "notify",
  ]);
});
