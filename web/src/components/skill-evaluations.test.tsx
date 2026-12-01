// @vitest-environment jsdom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createTenantSession } from "@/lib/api";
import type { AutomationRevision } from "@/lib/automation";
import { SkillEvaluations } from "./skill-evaluations";

const calls = vi.hoisted(() => ({ evaluate: vi.fn() }));
vi.mock("@/lib/automation", async (original) => ({
  ...(await original<typeof import("@/lib/automation")>()),
  evaluateSkill: calls.evaluate,
}));

let host: HTMLDivElement, root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
  calls.evaluate.mockReset();
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

const revision: AutomationRevision = {
  kind: "Skill",
  name: "checkout-triage",
  revision: 2,
  digest: "d",
  manifest: {
    metadata: { name: "checkout-triage", project: "shop" },
    spec: {},
  },
  savedAt: "2026-12-01T09:00:00Z",
  savedBy: "u-1",
  evaluations: [
    {
      tier: "behaviour",
      at: "2026-12-01T09:05:00Z",
      by: "Ana",
      model: { provider: "local", model: "small" },
      suiteDigest: "s",
      passed: 1,
      total: 2,
      cases: [
        { name: "partial", passed: true, answer: "Impact is unknown." },
        {
          name: "below",
          passed: false,
          answer: "All good.",
          problems: ['does not say "below"'],
        },
      ],
    },
  ],
};

async function show(role: "editor" | "viewer") {
  const onEvaluated = vi.fn();
  await act(async () =>
    root.render(
      <SkillEvaluations
        scope={createTenantSession("", "alpha", role, "csrf")}
        revision={revision}
        onEvaluated={onEvaluated}
      />,
    ),
  );
  return onEvaluated;
}
const button = (text: string) =>
  [...document.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === text,
  );

test("results show each case, what the model answered and why it failed", async () => {
  await show("viewer");
  const text = host.textContent ?? "";
  expect(text).toContain("Behaviour with the model: 1 of 2 passed");
  expect(text).toContain("local small");
  expect(text).toContain('does not say "below"');
  expect(button("Run contract checks")).toBeUndefined();
});

test("an editor runs the contract tier for the revision shown", async () => {
  const onEvaluated = await show("editor");
  calls.evaluate.mockResolvedValue({});
  await act(async () => button("Run contract checks")!.click());
  expect(calls.evaluate).toHaveBeenCalledWith(
    expect.anything(),
    "checkout-triage",
    2,
    "contract",
  );
  expect(onEvaluated).toHaveBeenCalled();
});
