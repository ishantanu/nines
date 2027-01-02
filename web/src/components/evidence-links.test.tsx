// @vitest-environment jsdom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { EvidenceLinks } from "./evidence-links";
import { createTenantSession } from "@/lib/api";
import { evidenceRange, type Incident } from "@/lib/incidents";

let root: Root, host: HTMLDivElement;
let paths: string[];
let links: object[];
const scope = createTenantSession("synthetic-key", "alpha", "viewer");
beforeEach(() => {
  paths = [];
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      paths.push(path);
      return new Response(JSON.stringify({ links }));
    }),
  );
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});
const show = (range: { from?: string; to?: string } = {}) =>
  act(async () =>
    root.render(
      <EvidenceLinks
        scope={scope}
        slo="checkout"
        title="Logs, traces and dashboards"
        rangeLabel="Opens the last hour."
        {...range}
      />,
    ),
  );

test("shows ready links and says what an incomplete one needs", async () => {
  links = [
    { name: "Logs", url: "https://logs.example.test/?s=checkout" },
    { name: "Traces", missing: ["label.team"] },
  ];
  await show({ from: "2026-11-22T13:24:20.000Z" });
  expect(paths).toEqual([
    "/api/slos/checkout/evidence-links?from=2026-11-22T13%3A24%3A20.000Z",
  ]);
  const anchors = [...host.querySelectorAll("a")];
  expect(anchors.map((a) => a.getAttribute("href"))).toEqual([
    "https://logs.example.test/?s=checkout",
  ]);
  expect(anchors[0].target).toBe("_blank");
  expect(anchors[0].rel).toContain("noopener");
  expect(host.textContent).toContain(
    "Traces needs the label team on this SLO.",
  );
});

test("shows nothing when the connection has no links", async () => {
  links = [];
  await show();
  expect(host.textContent).toBe("");
});

test("a burn's range starts before users were affected and ends when alerts cleared", () => {
  const slo = {
    id: "checkout",
    configRevision: 1,
    firing: true,
    firingSince: "2026-11-22T13:41:00Z",
  };
  const incident = {
    openedAt: "2026-11-22T13:41:00Z",
    impact: [{ sloId: "checkout", impactStartedAt: "2026-11-22T13:39:20Z" }],
  } as Incident;
  expect(evidenceRange(incident, slo)).toEqual({
    from: "2026-11-22T13:24:20.000Z",
    to: undefined,
  });
  expect(
    evidenceRange(incident, {
      ...slo,
      firing: false,
      clearedAt: "2026-11-22T13:45:24Z",
    }).to,
  ).toBe("2026-11-22T13:45:24Z");
});
