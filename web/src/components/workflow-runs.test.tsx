// @vitest-environment jsdom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createTenantSession } from "@/lib/api";
import type { WorkflowRun } from "@/lib/automation";
import { RunView } from "./workflow-runs";

const calls = vi.hoisted(() => ({ approve: vi.fn(), cancel: vi.fn() }));
vi.mock("@/lib/automation", async (original) => ({
  ...(await original<typeof import("@/lib/automation")>()),
  approveStep: calls.approve,
  cancelRun: calls.cancel,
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

const run: WorkflowRun = {
  id: "run-1",
  workflow: "triage",
  revision: 2,
  digest: "d",
  trigger: {
    kind: "burnOpened",
    eventKey: "burnOpened:b1",
    burn: "b1",
    slos: ["checkout"],
  },
  state: "waiting_approval",
  version: 7,
  createdAt: "2026-11-30T09:00:00Z",
  updatedAt: "2026-11-30T09:01:00Z",
  steps: [
    {
      id: "evidence",
      action: "captureEvidence",
      state: "succeeded",
      evidenceDigest: "abcdef0123456789abcdef",
      message: "Captured 1 SLOs and the burn.",
    },
    {
      id: "review",
      action: "runSkill",
      state: "succeeded",
      findings: true,
      review: "wf-123",
      message: "The review reported: insufficient evidence.",
    },
    {
      id: "approve",
      action: "requireApproval",
      state: "waiting_approval",
      message: "Waiting for approval: Check the review.",
    },
    { id: "follow-up", action: "addActionItem", state: "pending" },
  ],
};

async function show(role: "editor" | "viewer") {
  const onChange = vi.fn();
  await act(async () =>
    root.render(
      <RunView
        scope={createTenantSession("", "alpha", role, "csrf")}
        run={run}
        onChange={onChange}
      />,
    ),
  );
  return onChange;
}
const button = (text: string) =>
  [...document.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === text,
  );

test("a run shows what started it and each step's outcome, with links", async () => {
  await show("viewer");
  const text = host.textContent ?? "";
  expect(text).toContain("Waiting for approval");
  expect(text).toContain("A budget burn opened");
  expect(text).toContain("reported findings");
  expect(text).toContain("The review reported: insufficient evidence.");
  expect(
    host.querySelector('a[href="/tenants/alpha/reviews/wf-123"]'),
  ).not.toBeNull();
  expect(
    host.querySelector('a[href="/tenants/alpha/burns/b1"]'),
  ).not.toBeNull();
});

test("an editor approves the waiting step at the run's version", async () => {
  const onChange = await show("editor");
  calls.approve.mockResolvedValue({ ...run, state: "queued", version: 8 });
  await act(async () => button("Approve and continue")!.click());
  expect(calls.approve).toHaveBeenCalledWith(
    expect.anything(),
    run,
    "approve",
    "",
  );
  expect(onChange).toHaveBeenCalledWith(
    expect.objectContaining({ version: 8 }),
  );
});

test("viewers cannot approve or cancel", async () => {
  await show("viewer");
  expect(button("Approve and continue")).toBeUndefined();
  expect(button("Cancel run")).toBeUndefined();
});
