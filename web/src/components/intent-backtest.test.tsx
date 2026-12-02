// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { IntentBacktestPanel } from "./intent-backtest";
import {
  byText,
  click,
  json,
  mockApi,
  mount,
  scopeFor,
} from "@/test-support/api";
import type { IntentDocument } from "@/lib/intent";

const intent = {
  apiVersion: "nines.dev/v1alpha1",
  kind: "SLOIntent",
  metadata: { name: "checkout-success", project: "commerce" },
  spec: {
    service: "checkout",
    source: "prometheus",
    target: 0.99,
    windowSeconds: 2_592_000,
  },
} as unknown as IntentDocument;

const point = (minute: number, reliability: number | null) => ({
  at: new Date(Date.UTC(2026, 10, 30, 10, minute)).toISOString(),
  reliability,
  coverage: reliability === null ? 0 : 1,
  dataStatus: reliability === null ? "missing" : "complete",
  targetViolated: reliability !== null && reliability < 0.99,
  shortBurn: reliability === null ? null : (1 - reliability) / 0.01,
  longBurn: reliability === null ? null : (1 - reliability) / 0.01,
  shortCoverage: 1,
  longCoverage: 1,
  burnThresholdExceeded: reliability !== null && reliability < 0.95,
});

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
});

test("a backtest replays the goal over past data, unknowns included", async () => {
  const api = mockApi({
    "POST /api/intents/backtest": {
      from: "2026-11-30T10:00:00Z",
      to: "2026-11-30T10:15:00Z",
      resolutionSeconds: 300,
      completeCutoffs: 2,
      unknownCutoffs: 1,
      noTrafficCutoffs: 0,
      targetViolationCutoffs: 1,
      burnThresholdCutoffs: 1,
      warnings: ["One interval had no samples."],
      points: [point(0, 0.999), point(5, 0.9), point(10, null)],
    },
  });
  await view.render(
    <IntentBacktestPanel
      scope={scopeFor("editor")}
      intent={intent}
      binding={{ name: "checkout-requests", revision: 2 }}
      step={60}
    />,
  );
  expect(view.text()).toContain("Historical validation");
  await click(byText(view.host, "Run historical validation"));
  const sent = api.calls[0].body as {
    plan: { binding: unknown };
    resolutionSeconds: number;
  };
  expect(sent.plan.binding).toEqual({
    name: "checkout-requests",
    expectedRevision: 2,
  });
  expect(sent.resolutionSeconds).toBe(300);
  expect(view.text()).toContain("Unknown cutoffs");
  expect(view.text()).toContain("One interval had no samples.");
});

test("a failed backtest says why", async () => {
  mockApi({
    "POST /api/intents/backtest": json(
      { error: "the range exceeds the retained data" },
      400,
    ),
  });
  await view.render(
    <IntentBacktestPanel
      scope={scopeFor("editor")}
      intent={intent}
      step={60}
    />,
  );
  await click(byText(view.host, "Run historical validation"));
  expect(view.text()).toContain("the range exceeds the retained data");
});
