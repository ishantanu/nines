// @vitest-environment jsdom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Incidents } from "./incidents";
import { createTenantSession } from "@/lib/api";
import type { Incident } from "@/lib/incidents";

const calls = vi.hoisted(() => ({
  list: vi.fn(),
  links: vi.fn(),
  actions: vi.fn(),
}));
vi.mock("@/lib/incidents", async (original) => ({
  ...(await original<typeof import("@/lib/incidents")>()),
  listIncidents: calls.list,
  saveIncidentLinks: calls.links,
  saveActionItems: calls.actions,
}));

const incident: Incident = {
  id: "6292a3c0-6b63-4891-add3-367b74e49e9a",
  revision: 2,
  title: "Checkout success is burning its error budget",
  source: "alert",
  detectedBySLO: true,
  state: "monitoring",
  openedAt: "2026-11-22T13:41:00Z",
  slos: [
    {
      id: "checkout-success",
      configRevision: 1,
      policy: "fast-burn",
      firingSince: "2026-11-22T13:41:00Z",
      clearedAt: "2026-11-22T13:45:24Z",
      firing: false,
    },
  ],
  journeys: [],
  timeline: [
    {
      time: "2026-11-22T13:41:00Z",
      kind: "opened",
      message: "Opened by the critical burn alert on checkout-success.",
    },
  ],
  impact: [
    {
      sloId: "checkout-success",
      impactStartedAt: "2026-11-22T13:39:20Z",
      from: "2026-11-22T13:39:20Z",
      to: "2026-11-22T13:45:20Z",
      badEvents: 412,
      badEventsAtLeast: true,
      budgetConsumedFraction: null,
      coverage: 0.96,
      reason: "1 of 26 intervals during the incident have no data",
    },
  ],
  links: {},
  actionItems: [],
};

let host: HTMLDivElement, root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
  Object.values(calls).forEach((f) => f.mockReset());
  calls.list.mockResolvedValue([incident]);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

async function show(role: "editor" | "viewer") {
  const scope = createTenantSession("", "alpha", role, "csrf");
  await act(async () =>
    root.render(
      <Incidents
        scope={scope}
        objectives={[]}
        onSLO={() => {}}
        onJourney={() => {}}
      />,
    ),
  );
  return scope;
}
const button = (text: string) =>
  [...document.querySelectorAll("button")].find((b) =>
    b.textContent?.includes(text),
  );

test("the detail shows when impact started, the alert lag and why budget is unknown", async () => {
  await show("editor");
  const text = host.textContent ?? "";
  expect(text).toContain("Checkout success is burning its error budget");
  expect(text).toContain("1 min 40 s before the alert");
  expect(text).toContain("At least 412");
  expect(text).toContain("Unknown");
  expect(text).toContain("1 of 26 intervals during the incident have no data");
  expect(text).toContain("Definition revision 1");
  expect(text).not.toMatch(/\b0(\.0)?% of the error budget/);
});

function type(el: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    "value",
  )!.set!;
  setter.call(el, value);
  el.dispatchEvent(new Event("input", { bubbles: true }));
}

test("incidents close themselves: nothing to declare or transition", async () => {
  await show("editor");
  expect(button("Declare incident")).toBeUndefined();
  expect(button("Mark resolved")).toBeUndefined();
  expect(button("Start review")).toBeUndefined();
  expect(host.textContent).toContain("Recovering");
});

test("responders link the postmortem at the revision they read", async () => {
  await show("editor");
  calls.links.mockResolvedValue({ ...incident, revision: 3 });
  await act(async () => button("Edit links")!.click());
  await act(async () =>
    type(
      document.querySelector<HTMLInputElement>("#postmortem-link")!,
      "https://docs.example/pm",
    ),
  );
  await act(async () =>
    document.querySelector<HTMLInputElement>('input[type="checkbox"]')!.click(),
  );
  await act(async () => button("Save links")!.click());
  expect(calls.links).toHaveBeenCalledWith(expect.anything(), incident, {
    incident: undefined,
    postmortem: "https://docs.example/pm",
    postmortemPublished: true,
  });
});

test("action items are saved with the incident's revision", async () => {
  await show("editor");
  calls.actions.mockResolvedValue({ ...incident, revision: 3 });
  await act(async () => button("Add action item")!.click());
  await act(async () =>
    type(
      document.querySelector<HTMLInputElement>(
        'section[aria-labelledby="incident-actions"] input:not([type="checkbox"])',
      )!,
      "Alert on replication lag",
    ),
  );
  await act(async () => button("Save action items")!.click());
  const [, sent, items] = calls.actions.mock.calls[0];
  expect(sent).toBe(incident);
  expect(items).toMatchObject([
    { title: "Alert on replication lag", kind: "prevent", done: false },
  ]);
});

test("viewers see links and action items but cannot change them", async () => {
  calls.list.mockResolvedValue([
    {
      ...incident,
      links: {
        incident: "https://pagerduty.example/i/1",
        postmortem: "https://docs.example/pm",
        postmortemPublished: true,
      },
    },
  ]);
  await show("viewer");
  expect(button("Edit links")).toBeUndefined();
  expect(button("Add action item")).toBeUndefined();
  expect(
    host.querySelector('a[href="https://docs.example/pm"]'),
  ).not.toBeNull();
  expect(host.textContent).toContain("Published");
});

test("a burn no SLO covers says so and offers to define one", async () => {
  const external: Incident = {
    ...incident,
    source: "external",
    detectedBySLO: false,
    slos: [],
    impact: [],
    signals: [
      {
        source: "alertmanager",
        key: "g",
        title: "Postgres primary is down",
        url: "https://alertmanager.example",
        firing: true,
        firingSince: "2026-11-22T12:00:00Z",
      },
    ],
  };
  calls.list.mockResolvedValue([external]);
  const define = vi.fn();
  const scope = createTenantSession("", "alpha", "editor", "csrf");
  await act(async () =>
    root.render(
      <Incidents
        scope={scope}
        objectives={[]}
        onDefineSLO={define}
        onSLO={() => {}}
        onJourney={() => {}}
      />,
    ),
  );
  const text = host.textContent ?? "";
  expect(text).toContain("No SLO covers this");
  expect(text).toContain("A page from Alertmanager opened this");
  expect(text).toContain("Opened by an alert from Alertmanager");
  expect(text).toContain("Postgres primary is down");
  expect(
    host.querySelector('a[href="https://alertmanager.example"]'),
  ).not.toBeNull();
  await act(async () => button("Define an SLO")!.click());
  expect(define).toHaveBeenCalled();
});

test("the incident says when the policy requires a postmortem, and why", async () => {
  calls.list.mockResolvedValue([
    {
      ...incident,
      postmortemRequirement: {
        required: true,
        reasons: [
          { sloId: "checkout-success", consumed: 0.34, threshold: 0.2 },
        ],
        published: false,
      },
    },
  ]);
  await show("editor");
  expect(host.textContent).toContain("Postmortem required");
  expect(host.textContent).toContain(
    "checkout-success consumed 34% of its error budget; its policy requires a postmortem above 20%.",
  );
});

test("an unknown requirement is stated, never assumed satisfied", async () => {
  calls.list.mockResolvedValue([
    {
      ...incident,
      postmortemRequirement: {
        required: false,
        reasons: [],
        unknown: ["checkout-success"],
        published: false,
      },
    },
  ]);
  await show("editor");
  expect(host.textContent).toContain(
    "is unknown: checkout-success has missing data",
  );
  expect(host.textContent).not.toContain("Postmortem required");
});

test("a page whose SLOs stayed quiet asks to tune their alerts, with impact measured", async () => {
  calls.list.mockResolvedValue([
    {
      ...incident,
      source: "external",
      detectedBySLO: false,
      coverage: "silent",
      slos: [{ ...incident.slos[0], firingSince: undefined }],
      signals: [
        {
          source: "pagerduty",
          key: "P1",
          title: "Checkout errors",
          firing: true,
        },
      ],
    },
  ]);
  await show("editor");
  const text = host.textContent ?? "";
  expect(text).toContain("SLO didn't alert");
  expect(text).toContain("A page from PagerDuty came first");
  expect(text).toContain("At least 412");
  expect(button("Define an SLO")).toBeUndefined();
});
