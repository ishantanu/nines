// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { MeasurementBindings } from "./measurement-bindings";
import {
  byText,
  click,
  mockApi,
  mount,
  scopeFor,
  settle,
} from "@/test-support/api";
import { typeInto } from "@/test-support/fields";

const binding = {
  apiVersion: "nines.dev/v1beta1",
  kind: "MeasurementBinding",
  metadata: { name: "checkout-requests", project: "commerce" },
  spec: {
    displayName: "Checkout requests",
    service: "checkout",
    source: "prometheus",
    measurement: "availability",
    metric: "http_requests_total",
    labels: { service: "checkout" },
    successLabels: { code: "200" },
    stepSeconds: 60,
    scrapeIntervalSeconds: 15,
    observationPoint: "Completed checkout requests at the load balancer.",
  },
};
const routes = {
  "GET /api/connections": {
    connections: [
      { id: "prometheus", kind: "prometheus" },
      { id: "demo", kind: "synthetic" },
    ],
  },
  "GET /api/topology/resources": {
    items: [
      {
        kind: "MeasurementBinding",
        id: "checkout-requests",
        displayName: "Checkout requests",
        revision: 2,
        digest: "a".repeat(64),
        appliedAt: "2026-11-30T10:00:00Z",
      },
    ],
  },
  "GET /api/bindings/checkout-requests": {
    resource: { manifest: binding, revision: 2 },
  },
  "GET /api/connections/prometheus/metrics": {
    names: ["http_requests_total", "http_request_duration_seconds_bucket"],
    truncated: false,
  },
  "GET /api/connections/prometheus/telemetry": {
    metric: "http_requests_total",
    metadata: [{ type: "counter", unit: "", help: "Requests served." }],
    series: [
      { service: "checkout", code: "200" },
      { service: "checkout", code: "500" },
    ],
    from: "2026-11-30T09:00:00Z",
    to: "2026-11-30T10:00:00Z",
    truncated: false,
    fingerprint: "f".repeat(64),
    warnings: [],
  },
  "GET /api/bindings/checkout-requests/health": {
    state: "satisfied",
    message: "The metric exists with the declared labels.",
    checkedAt: "2026-11-30T10:00:00Z",
  },
  "POST /api/bindings/checkout-requests/compile": {
    yaml: "apiVersion: nines.dev/v1beta1\nkind: ServiceLevelObjective\n",
    digest: "c".repeat(64),
    compilerVersion: "1",
    warnings: ["Coverage is assumed complete."],
  },
};

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
});

test("discovers a metric, inspects its series and checks the binding's contract", async () => {
  const api = mockApi(routes);
  await view.render(<MeasurementBindings scope={scopeFor("editor")} />);
  // Only Prometheus-compatible connections can be searched.
  expect(view.text()).toContain("Discover provider telemetry");
  await typeInto(
    document.getElementById("discovery-metric") as HTMLInputElement,
    "http_",
  );
  await click(byText(view.host, "Find names"));
  expect(api.calls.at(-1)?.query.get("prefix")).toBe("http_");
  await click(byText(view.host, "http_requests_total"));
  await click(byText(view.host, "Inspect metric"));
  expect(view.text()).toContain("Requests served.");
  expect(view.text()).toContain("500");

  await click(byText(view.host, "Check measurement contract"));
  expect(
    api.calls
      .find((c) => c.path.endsWith("/health"))
      ?.query.get("expectedRevision"),
  ).toBe("2");
  expect(view.text()).toContain("Contract status: satisfied");
});

test("compiles an SLO preview from the binding", async () => {
  const api = mockApi(routes);
  await view.render(<MeasurementBindings scope={scopeFor("editor")} />);
  await click(byText(view.host, "Verify telemetry & compile preview"));
  await settle();
  const compiled = api.calls.find((c) => c.path.endsWith("/compile"));
  expect(compiled?.method).toBe("POST");
  expect(view.text()).toContain("Coverage is assumed complete.");
});

test("a failed binding read says why", async () => {
  mockApi({
    ...routes,
    "GET /api/bindings/checkout-requests": new Response(
      JSON.stringify({ error: "binding checkout-requests not found" }),
      { status: 404 },
    ),
  });
  await view.render(<MeasurementBindings scope={scopeFor("editor")} />);
  expect(view.text()).toContain("binding checkout-requests not found");
});

test("an editor reviews and saves a binding through the measurement editor", async () => {
  const plan = {
    action: "update",
    expectedRevision: 2,
    digest: "b".repeat(64),
    manifest: {
      ...binding,
      spec: { ...binding.spec, displayName: "Checkout API requests" },
    },
  };
  const api = mockApi({
    ...routes,
    "POST /api/resources/plan": plan,
    "POST /api/resources/apply": { revision: 3 },
  });
  await view.render(<MeasurementBindings scope={scopeFor("editor")} />);
  await click(byText(view.host, "Edit measurement"));
  const dialog = document.querySelector<HTMLElement>("[role=dialog]")!;
  const display = [...dialog.querySelectorAll<HTMLInputElement>("input")].find(
    (n) => n.id.endsWith("-displayName"),
  );
  if (display) await typeInto(display, "Checkout API requests");
  await click(byText(dialog, "Review measurement"));
  expect(api.calls.find((c) => c.path === "/api/resources/plan")).toBeDefined();
  expect(dialog.textContent).toContain("b".repeat(16));
  await click(byText(dialog, "Save reviewed measurement"));
  const applied = api.calls.find((c) => c.path === "/api/resources/apply");
  expect(applied?.method).toBe("POST");
});
