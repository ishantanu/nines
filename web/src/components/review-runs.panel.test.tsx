// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { ReviewRuns } from "./review-runs";
import {
  byText,
  click,
  json,
  mockApi,
  mount,
  scopeFor,
  settle,
} from "@/test-support/api";
import { chooseOption, typeInto } from "@/test-support/fields";
import type { Investigation, ReviewRun } from "@/lib/investigations";

const actor = { subject: "u-ana", name: "Ana", kind: "user" };
const review: Investigation = {
  apiVersion: "nines.dev/v1alpha1",
  tenant: "alpha",
  id: "review-1",
  title: "Checkout",
  version: 3,
  scope: {
    kind: "ServiceLevelObjective",
    resourceId: "checkout",
    expectedRevision: 2,
    at: "2026-11-30T10:00:00Z",
  },
  createdAt: "2026-11-30T10:01:00Z",
  updatedAt: "2026-11-30T10:01:00Z",
  createdBy: actor,
  entries: [
    {
      id: "m-1",
      kind: "message",
      actor,
      createdAt: "2026-11-30T10:01:00Z",
      text: "Is checkout within target?",
    },
  ],
};
const skill = (name: string, mode: "deterministic" | "model") => ({
  apiVersion: "nines.dev/v1alpha1",
  kind: "ReviewSkill",
  metadata: { name, version: "1.0.0" },
  digest: name[0].repeat(64),
  spec: {
    displayName:
      name === "evidence-check" ? "Evidence check" : "Reliability review",
    description: `${name} description`,
    mode,
    scopeKinds: ["ServiceLevelObjective"],
    toolAllowlist: ["read_context", "read_assessment"],
    requiredTools: [],
    evidenceObligations: [],
    inputSchema: {},
    outputSchema: {},
    instructions: "",
  },
});
const run = (status: ReviewRun["status"], version = 1): ReviewRun => ({
  apiVersion: "nines.dev/v1alpha1",
  tenant: "alpha",
  id: "run-1",
  investigationId: "review-1",
  version,
  reviewVersion: 3,
  scope: review.scope,
  requestedBy: actor,
  status,
  createdAt: "2026-11-30T10:02:00Z",
  updatedAt: "2026-11-30T10:02:00Z",
  deadlineAt: "2026-11-30T10:07:00Z",
  attempts: 1,
  steps: [{ tool: "read_context", status: "completed", attempts: 1 }],
});
const base = {
  "GET /api/review-skills": {
    items: [
      skill("evidence-check", "deterministic"),
      skill("reliability-review", "model"),
    ],
  },
  "GET /api/investigations/capabilities": {
    apiVersion: "nines.dev/v1alpha1",
    tenant: "alpha",
    model: {
      provider: "openai-compatible",
      model: "synthetic-model",
      local: true,
    },
    maxModelCalls: 4,
    maxToolCalls: 4,
    maxOutputTokens: 2048,
    maxInputBytes: 65536,
  },
};
// The run's progress stream ends with the run's final state.
const stream = (value: ReviewRun) =>
  new Response(
    `event: run\ndata: ${JSON.stringify(value)}\n\nevent: done\ndata: {}\n\n`,
    {
      headers: { "Content-Type": "text/event-stream" },
    },
  );

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
});

test("an evidence check runs with its pinned skill and its progress streams in", async () => {
  const api = mockApi({
    ...base,
    "GET /api/investigations/review-1/runs": { items: [] },
    "POST /api/investigations/review-1/runs": run("running"),
    "GET /api/investigations/review-1/runs/run-1/events": () =>
      stream(run("completed", 2)),
  });
  await view.render(
    <ReviewRuns
      scope={scopeFor("editor")}
      review={review}
      writable
      onConflict={() => {}}
    />,
  );
  expect(view.text()).toContain("No runs recorded.");
  expect(view.text()).toContain("evidence-check description");
  await click(byText(view.host, "Run review"));
  await settle(10);
  const sent = api.calls.find((c) => c.method === "POST");
  expect(sent?.body).toMatchObject({
    expectedVersion: 3,
    skill: { id: "evidence-check", version: "1.0.0" },
  });
  expect(view.text()).toContain("completed");
  await click(byText(view.host, "Refresh runs"));
  expect(
    api.calls.filter(
      (c) =>
        c.path === "/api/investigations/review-1/runs" && c.method === "GET",
    ),
  ).toHaveLength(2);
});

test("a model review sends the question to the configured model's skill", async () => {
  const api = mockApi({
    ...base,
    "GET /api/investigations/review-1/runs": { items: [] },
    "POST /api/investigations/review-1/runs": run("completed"),
  });
  await view.render(
    <ReviewRuns
      scope={scopeFor("editor")}
      review={review}
      writable
      onConflict={() => {}}
    />,
  );
  await chooseOption(document.getElementById("review-mode")!, "Model review");
  const question = document.getElementById(
    "model-review-question",
  ) as HTMLTextAreaElement;
  expect(question.value).toBe("Is checkout within target?");
  await typeInto(question, "Did the deploy burn budget?");
  await click(byText(view.host, "Run review"));
  expect(api.calls.find((c) => c.method === "POST")?.body).toMatchObject({
    mode: "model",
    question: "Did the deploy burn budget?",
    skill: { id: "reliability-review" },
  });
});

test("a running run can be cancelled, and a conflict rereads it", async () => {
  const api = mockApi({
    ...base,
    "GET /api/investigations/review-1/runs": { items: [run("running")] },
    "GET /api/investigations/review-1/runs/run-1/events": () =>
      new Response("", { status: 503 }),
    "POST /api/investigations/review-1/runs/run-1/cancel": () =>
      json({ error: "The run changed. Reload it." }, 409),
    "GET /api/investigations/review-1/runs/run-1": run("cancelled", 3),
  });
  await view.render(
    <ReviewRuns
      scope={scopeFor("editor")}
      review={review}
      writable
      onConflict={() => {}}
    />,
  );
  await click(byText(view.host, "Cancel run"));
  expect(api.calls.some((c) => c.path.endsWith("/cancel"))).toBe(true);
  expect(view.text()).toContain("The run changed. Reload it.");
  expect(view.text()).toContain("Cancelled by");
});

test("a stale review version asks the page to reload", async () => {
  const conflict = vi.fn();
  mockApi({
    ...base,
    "GET /api/investigations/review-1/runs": { items: [] },
    "POST /api/investigations/review-1/runs": () =>
      json({ error: "The review changed." }, 409),
  });
  await view.render(
    <ReviewRuns
      scope={scopeFor("editor")}
      review={review}
      writable
      onConflict={conflict}
    />,
  );
  await click(byText(view.host, "Run review"));
  expect(conflict).toHaveBeenCalledOnce();
  expect(view.text()).toContain("The review changed.");
});
