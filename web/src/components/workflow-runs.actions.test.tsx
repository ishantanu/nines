// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { TestRun, WorkflowRuns } from "./workflow-runs";
import {
  byText,
  click,
  mockApi,
  mount,
  scopeFor,
  settle,
} from "@/test-support/api";
import type { WorkflowRun } from "@/lib/automation";

const waiting: WorkflowRun = {
  id: "run-1",
  workflow: "checkout-evidence",
  revision: 1,
  digest: "d".repeat(64),
  trigger: {
    kind: "burnOpened",
    eventKey: "burn/b-1/opened",
    burn: "b-1",
    slos: ["checkout"],
  },
  state: "waiting_approval",
  steps: [
    {
      id: "evidence",
      action: "captureEvidence",
      state: "succeeded",
      evidenceDigest: "e".repeat(64),
    },
    {
      id: "check",
      action: "runSkill",
      state: "succeeded",
      findings: true,
      review: "r-1",
      message: "The evidence check reported findings.",
    },
    { id: "approve", action: "requireApproval", state: "waiting_approval" },
    { id: "follow-up", action: "addActionItem", state: "pending" },
  ],
  createdAt: "2026-11-30T10:00:00Z",
  updatedAt: "2026-11-30T10:01:00Z",
  version: 3,
};
const done: WorkflowRun = {
  ...waiting,
  id: "run-0",
  state: "failed",
  trigger: { kind: "manual", eventKey: "manual/1", startedBy: "ana" },
  steps: [
    {
      id: "notify",
      action: "notify",
      state: "failed",
      message: "No workflow webhook is configured for this tenant.",
    },
    { id: "skipped", action: "addActionItem", state: "skipped" },
  ],
  createdAt: "2026-11-29T10:00:00Z",
};

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

test("an older run shows why it failed, and an active run can be cancelled", async () => {
  const api = mockApi({
    "GET /api/workflow-runs": { items: [waiting, done] },
    "POST /api/workflow-runs/run-1/cancel": { ...waiting, state: "cancelled" },
  });
  await view.render(<WorkflowRuns scope={scopeFor("editor")} />);
  // Without a workflow, every run names its workflow.
  await click(byText(view.host, /^checkout-evidence · Failed/));
  expect(view.text()).toContain("No workflow webhook is configured");
  await click(byText(view.host, /^checkout-evidence · Waiting/));
  await click(byText(view.host, "Cancel run"));
  expect(api.calls.some((c) => c.path.endsWith("/cancel"))).toBe(true);
  expect(view.text()).toContain("Cancelled");
});

test("no runs, and a failed list, each say so", async () => {
  mockApi({ "GET /api/workflow-runs": { items: [] } });
  await view.render(<WorkflowRuns scope={scopeFor("editor")} />);
  expect(view.text()).toContain("No runs yet");
  await view.unmount();
  view = mount();
  mockApi({
    "GET /api/workflow-runs": new Response(
      JSON.stringify({ error: "workflows are turned off" }),
      { status: 404 },
    ),
  });
  await view.render(<WorkflowRuns scope={scopeFor("editor")} />);
  expect(view.text()).toContain("workflows are turned off");
});

test("a test run starts the workflow for a chosen burn or SLO", async () => {
  const started = vi.fn();
  const api = mockApi({
    "GET /api/burns": {
      burns: [
        {
          id: "b-1",
          title: "Checkout errors",
          revision: 1,
          source: "alert",
          state: "burning",
          openedAt: "2026-11-30T10:00:00Z",
          slos: [],
          journeys: [],
          timeline: [],
          impact: [],
          links: {},
          actionItems: [],
        },
      ],
    },
    "GET /api/slos": [{ slo: { id: "checkout" } }],
    "POST /api/workflow-definitions/checkout-evidence/runs": waiting,
  });
  await view.render(
    <TestRun
      scope={scopeFor("editor")}
      workflow="checkout-evidence"
      onStarted={started}
    />,
  );
  await click(document.getElementById("test-run-target"));
  const options = [...document.querySelectorAll("[role=option]")].map((o) =>
    o.textContent?.trim(),
  );
  expect(options).toEqual([
    "Nothing in particular",
    "Burn: Checkout errors",
    "SLO: checkout",
  ]);
  await click(byText(document.body, "SLO: checkout", "[role=option]"));
  await click(byText(view.host, "Test run"));
  await settle();
  expect(api.calls.find((c) => c.method === "POST")?.body).toEqual({
    slos: ["checkout"],
  });
  expect(started).toHaveBeenCalledOnce();
});
