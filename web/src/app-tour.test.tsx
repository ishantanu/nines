// @vitest-environment jsdom
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  expect,
  test,
  describe,
  vi,
} from "vitest";

vi.setConfig({ testTimeout: 30_000 });
import App from "./App";
import { typeDateTime, typeInto } from "@/test-support/fields";
import { pagePaths, type Page } from "@/lib/navigation";

// Every workspace page, rendered by the real App against the synthetic demo
// tenant's recorded API responses. Each must load without crashing, without
// an unrecorded request and without an error message.
//
// To refresh the recording after an API change, run the demo server and
// record against it:
//   API_TOKEN=demo-fixture-token NINES_FEATURES=all go run ./cmd/server -demo -addr 127.0.0.1:18090
//   NINES_RECORD_URL=http://127.0.0.1:18090 npx vitest run src/app-tour.test.tsx

const FIXTURE = join(process.cwd(), "src/test-support/demo-api.json");
const recordFrom = process.env.NINES_RECORD_URL ?? "";
// A JSON body, or the raw text of anything else, such as an event stream.
type Recorded = {
  status: number;
  body?: unknown;
  type?: string;
  text?: string;
};
const recorded: Record<string, Recorded> = recordFrom
  ? {}
  : JSON.parse(readFileSync(FIXTURE, "utf8"));
const missing = new Set<string>();
const realFetch = globalThis.fetch;

// Read-only page visits share one recording per URL. A journey (a test that
// changes something) records every request in order under its own name,
// because the same read returns different data before and after a change.
let journey = "";
const sequence = new Map<string, number>();

const keyOf = (input: RequestInfo | URL, init?: RequestInit) => {
  const url = new URL(String(input), "http://nines.test");
  // Time-relative queries change on every run; the page is what matters.
  for (const name of ["from", "to", "at", "since", "until"])
    url.searchParams.delete(name);
  const key = `${(init?.method ?? "GET").toUpperCase()} ${url.pathname}${url.search}`;
  if (!journey) return key;
  const n = (sequence.get(key) ?? 0) + 1;
  sequence.set(key, n);
  return `${journey} :: ${key} #${n}`;
};

let inFlight = 0;
async function replay(input: RequestInfo | URL, init?: RequestInit) {
  inFlight++;
  try {
    return await answer(input, init);
  } finally {
    inFlight--;
  }
}

async function answer(input: RequestInfo | URL, init?: RequestInit) {
  const key = keyOf(input, init);
  let hit = recorded[key];
  const method = (init?.method ?? "GET").toUpperCase();
  // Plans are POSTs that change nothing, so read-only visits may make them.
  const readOnly =
    method === "GET" ||
    new URL(String(input), "http://x").pathname.endsWith("/plan");
  if (recordFrom && !hit && (journey || readOnly)) {
    const headers = new Headers(init?.headers);
    headers.set("Authorization", "Bearer demo-fixture-token");
    headers.delete("X-CSRF-Token");
    const response = await realFetch(new URL(String(input), recordFrom), {
      method,
      headers,
      body: init?.body,
    });
    const text = await response.text();
    const type = response.headers.get("Content-Type")?.split(";")[0] ?? "";
    hit = recorded[key] =
      type === "application/json" || !text
        ? { status: response.status, body: text ? JSON.parse(text) : null }
        : { status: response.status, type, text };
  }
  if (!hit) {
    missing.add(key);
    return new Response(JSON.stringify({ error: `not recorded: ${key}` }), {
      status: 404,
    });
  }
  if (hit.type)
    return new Response(hit.text, {
      status: hit.status,
      headers: { "Content-Type": hit.type },
    });
  return new Response(JSON.stringify(hit.body), {
    status: hit.status,
    headers: { "Content-Type": "application/json" },
  });
}

let host: HTMLDivElement, root: Root;
const errors: unknown[] = [];
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal("fetch", replay);
  // jsdom lays nothing out; charts only need the observer to exist.
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  vi.spyOn(console, "error").mockImplementation((...args) => {
    errors.push(args);
  });
  errors.length = 0;
  missing.clear();
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});
afterAll(() => {
  if (recordFrom)
    writeFileSync(FIXTURE, JSON.stringify(sortKeys(recorded), null, 1) + "\n");
});

function sortKeys(o: Record<string, Recorded>) {
  return Object.fromEntries(
    Object.entries(o).sort(([a], [b]) => (a < b ? -1 : 1)),
  );
}

async function waitFor(done: () => boolean) {
  for (let i = 0; i < 400 && !done(); i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 10));
    });
}
const heading = () => host.querySelector("h1")?.textContent?.trim() ?? "";
const loading = () =>
  [...host.querySelectorAll("[role=status]")].some((n) =>
    /^Loading/i.test(n.textContent?.trim() ?? ""),
  );

// Waits until no request is in flight and nothing says it is loading, for
// several consecutive ticks, so lazily loaded pages and their data finish.
async function quiet() {
  let still = 0;
  for (let i = 0; i < 500 && still < 5; i++) {
    await act(async () => {
      await new Promise((r) => setTimeout(r, 10));
    });
    still = inFlight === 0 && !loading() ? still + 1 : 0;
  }
}

// Signs in to the demo as a person would, then waits for the lazily loaded
// page's own heading and its requests.
async function visit(path: string) {
  window.history.replaceState(null, "", path);
  await act(async () => root.render(<App />));
  await waitFor(() => !!host.querySelector("#demo-password"));
  const form = host.querySelector("#demo-password")?.closest("form");
  expect(form, "demo sign-in form").not.toBeNull();
  await act(async () => form!.requestSubmit());
  await waitFor(() => heading() !== "" && heading() !== "Sign in");
  await quiet();
}

function expectLoaded(text: string) {
  expect(heading(), text.slice(0, 300)).not.toMatch(/^$|^Sign in$/);
  expect([...missing], "requests with no recorded response").toEqual([]);
  expect(text).not.toMatch(/Request failed \(|Something went wrong/);
  expect(errors, "console errors").toEqual([]);
}

// Recording seeds what the demo does not start with: a review with an
// evidence-check run, and a workflow and a skill awaiting approval.
const REVIEW = "6f1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f";
async function seed() {
  const call = async (path: string, body: unknown, headers = {}) => {
    const response = await realFetch(new URL(path, recordFrom), {
      method: "POST",
      headers: {
        Authorization: "Bearer demo-fixture-token",
        "X-Nines-Tenant": "default",
        "Content-Type": "application/json",
        ...headers,
      },
      body: typeof body === "string" ? body : JSON.stringify(body),
    });
    const value = await response.json();
    if (!response.ok) throw new Error(`${path}: ${JSON.stringify(value)}`);
    return value;
  };
  const get = (path: string) =>
    realFetch(new URL(path, recordFrom), {
      headers: {
        Authorization: "Bearer demo-fixture-token",
        "X-Nines-Tenant": "default",
      },
    }).then((r) => r.json());
  const slo = await get("/api/slos/checkout-success");
  const at = new Date(Date.now() - 5 * 60_000).toISOString().slice(0, 19) + "Z";
  let review = await call("/api/investigations", {
    id: REVIEW,
    title: "Why did checkout burn budget?",
    scope: {
      kind: "ServiceLevelObjective",
      resourceId: "checkout-success",
      expectedRevision: slo.slo.revision,
      at,
    },
  });
  review = await call(`/api/investigations/${REVIEW}/messages`, {
    id: "7a1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f",
    expectedVersion: review.version,
    text: "Is checkout within target this week?",
  });
  review = await call(`/api/investigations/${REVIEW}/evidence`, {
    id: "8a1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f",
    expectedVersion: review.version,
  });
  const skills = await get("/api/review-skills");
  const check = skills.items.find(
    (x: { metadata: { name: string } }) => x.metadata.name === "evidence-check",
  );
  await call(`/api/investigations/${REVIEW}/runs`, {
    id: "9a1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f",
    expectedVersion: review.version,
    skill: {
      id: check.metadata.name,
      version: check.metadata.version,
      digest: check.digest,
    },
  });
  for (let i = 0; i < 50; i++) {
    const runs = await get(`/api/investigations/${REVIEW}/runs`);
    if (runs.items.every((r: { status: string }) => r.status === "completed"))
      break;
    await new Promise((r) => setTimeout(r, 200));
  }
  const apply = (yaml: string) =>
    call("/api/resources/apply", yaml, {
      "Content-Type": "application/yaml",
      "If-Match": '"0"',
    });
  await apply(`apiVersion: nines.dev/v1beta1
kind: Skill
metadata: {name: checkout-triage, project: shop}
spec:
  displayName: Checkout triage
  scopeKinds: [ServiceLevelObjective]
  tools: [read_context, read_assessment]
  instructions: Say the budget impact is unknown when coverage is partial.
  evals:
    - name: partial-coverage-stays-unknown
      evidence:
        resource: {id: checkout}
        measurement: {dataStatus: partial, coverage: 0.5, target: 0.99, reliability: 1}
      question: Is checkout within target?
      expect: {mustSay: [unknown], mustNotSay: [within target]}
`);
  await apply(`apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: checkout-evidence, project: shop}
spec:
  displayName: Checkout evidence check
  trigger:
    burnOpened: {slos: [checkout-success]}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: check
      runSkill: {skill: evidence-check, question: "Is checkout within target?"}
    - id: approve
      if: {step: check, outcome: findings}
      requireApproval: {reason: The evidence check reported findings.}
    - id: follow-up
      addActionItem: {title: Look at the checkout evidence, kind: detect, owner: payments}
`);
}
beforeAll(async () => {
  if (recordFrom) await seed();
});

const pages = Object.keys(pagePaths) as Page[];

// Then each of the page's tabs, so tab panels load too.
// View toggles only change what is shown: table or cards, archived or not.
async function everyToggle() {
  const seen = new Set<string>();
  for (let round = 0; round < 12; round++) {
    const toggle = [
      ...host.querySelectorAll<HTMLElement>("main button[aria-pressed=false]"),
    ].find(
      (b) => !seen.has(b.textContent ?? "") && !b.hasAttribute("disabled"),
    );
    if (!toggle) return;
    seen.add(toggle.textContent ?? "");
    await act(async () => toggle.click());
    await quiet();
    expectLoaded(host.textContent ?? "");
  }
}

async function everyTab() {
  const seen = new Set<string>();
  for (let round = 0; round < 12; round++) {
    const tab = [...host.querySelectorAll<HTMLElement>("main [role=tab]")].find(
      (t) =>
        !seen.has(t.textContent ?? "") &&
        t.getAttribute("aria-selected") !== "true",
    );
    if (!tab) return;
    seen.add(tab.textContent ?? "");
    await act(async () => tab.click());
    await quiet();
    expectLoaded(host.textContent ?? "");
  }
}

test.each(pages)(
  "the %s page and its tabs load for the demo tenant",
  async (page) => {
    await visit(`/tenants/default/${pagePaths[page]}`);
    expectLoaded(host.textContent ?? "");
    await everyToggle();
    await everyTab();
  },
);

// A detail page for the first item the demo lists.
async function firstId(path: string, list: (body: never) => { id: string }[]) {
  const response = await replay(path, {
    headers: { "X-Nines-Tenant": "default" },
  });
  return list((await response.json()) as never)[0]?.id ?? "";
}

test("a budget burn's detail page loads", async () => {
  const id = await firstId(
    "/api/burns",
    (b: { burns: { id: string }[] }) => b.burns,
  );
  expect(id).not.toBe("");
  await visit(`/tenants/default/burns/${id}`);
  expectLoaded(host.textContent ?? "");
  expect(host.textContent).toContain("Action items");
});

test("a review's detail page shows its completed evidence check", async () => {
  await visit(`/tenants/default/reviews/${REVIEW}`);
  expectLoaded(host.textContent ?? "");
  expect(host.textContent).toContain("Why did checkout burn budget?");
  expect(host.textContent).toContain("Read-only runs");
  expect(host.textContent).toContain("Is checkout within target this week?");
});

test("a session replay's detail page loads", async () => {
  const id = await firstId(
    "/api/session-replays",
    (b: { items: { id: string }[] }) => b.items,
  );
  expect(id).not.toBe("");
  await visit(`/tenants/default/replays/${id}`);
  expectLoaded(host.textContent ?? "");
});

test.each([
  ["objectives", "checkout-success"],
  ["journeys", "complete-checkout"],
] as const)("the %s detail page for %s loads", async (page, id) => {
  await visit(`/tenants/default/${pagePaths[page]}/${id}`);
  const text = host.textContent ?? "";
  expectLoaded(text);
  expect(text).not.toMatch(/not found/i);
  await everyToggle();
  await everyTab();
});

// Journeys change things, in order, against what the demo server answered
// when recorded. IDs a page generates are fixed per journey, so the replayed
// requests match the recorded ones.
function button(text: string | RegExp, within: ParentNode = document.body) {
  const match = (s: string) =>
    typeof text === "string" ? s === text : text.test(s);
  const found = [...within.querySelectorAll<HTMLElement>("button, a")].find(
    (b) =>
      match(b.textContent?.trim() ?? "") ||
      match(b.getAttribute("aria-label") ?? ""),
  );
  if (!found) throw new Error(`no button ${text}`);
  return found;
}
function input(id: string) {
  const node = document.getElementById(id);
  const field =
    node instanceof HTMLInputElement || node instanceof HTMLTextAreaElement
      ? node
      : node?.querySelector<HTMLInputElement | HTMLTextAreaElement>(
          "input, textarea",
        );
  if (!field) throw new Error(`no field ${id}`);
  return field;
}
async function press(node: HTMLElement) {
  expect(node.hasAttribute("disabled"), node.textContent ?? "").toBe(false);
  await act(async () => node.click());
  await quiet();
}
async function submit(node: Element) {
  await act(async () => node.closest("form")!.requestSubmit());
  await quiet();
}
async function until(done: () => boolean, label: string) {
  await waitFor(done);
  await quiet();
  expect(done(), label).toBe(true);
}

describe("journeys", () => {
  beforeEach(({ task }) => {
    journey = task.name;
    sequence.clear();
    let n = 0;
    const prefix = [...task.name]
      .reduce((h, c) => (h * 31 + c.charCodeAt(0)) >>> 0, 7)
      .toString(16)
      .padStart(8, "0")
      .slice(0, 8);
    vi.spyOn(crypto, "randomUUID").mockImplementation(
      () =>
        `${prefix}-0000-4000-8000-${String(++n).padStart(12, "0")}` as `${string}-${string}-${string}-${string}-${string}`,
    );
  });
  afterEach(() => {
    journey = "";
  });

  test("a person starts a review, adds a question and evidence, and runs the evidence check", async () => {
    await visit("/tenants/default/reviews");
    await press(button("New review"));
    await typeInto(
      input("investigation-title"),
      "Checkout errors this morning",
    );
    await submit(input("investigation-title"));
    await until(
      () =>
        heading() === "Checkout errors this morning" ||
        (host.textContent ?? "").includes("Checkout errors this morning"),
      "the new review opens",
    );
    await typeInto(
      input("investigation-message"),
      "Did checkout stay within target?",
    );
    await submit(input("investigation-message"));
    expect(host.textContent).toContain("Did checkout stay within target?");
    await press(button("Capture context"));
    await press(button("Run review"));
    await until(
      () =>
        /completed/i.test(
          host.querySelector("[aria-label='Read-only runs']")?.textContent ??
            "",
        ),
      "the evidence check completes",
    );
    expectLoaded(host.textContent ?? "");
  });

  test("a person describes a goal, verifies its measurement and starts a conversation from it", async () => {
    await visit("/tenants/default/intents");
    await press(
      [...host.querySelectorAll<HTMLElement>("[role=tab]")].find((t) =>
        t.textContent?.includes("Definition form"),
      )!,
    );
    await typeInto(input("intent-name"), "checkout-completion");
    await typeInto(input("intent-project"), "commerce");
    await typeInto(input("intent-service"), "checkout");
    await typeInto(
      input("intent-description"),
      "Production checkout attempts should complete successfully.",
    );
    await press(button("Verify measurement"));
    expectLoaded(host.textContent ?? "");
    const select = [...host.querySelectorAll<HTMLElement>("button")].find(
      (b) => b.textContent?.trim() === "Select and validate telemetry",
    );
    if (select) await press(select);
    expectLoaded(host.textContent ?? "");
    await press(button("Start conversation from this goal"));
    expectLoaded(host.textContent ?? "");
  });

  test("a person renames a service on the dependency map, plans and applies it", async () => {
    await visit("/tenants/default/service-dependencies");
    await press(button("Edit map"));
    const dialog = document.querySelector<HTMLElement>("[role=dialog]")!;
    const service = [...dialog.querySelectorAll<HTMLElement>("button")].find(
      (b) => b.getAttribute("aria-label")?.startsWith("Move service "),
    )!;
    await press(service);
    const display = [
      ...dialog.querySelectorAll<HTMLInputElement>("input"),
    ].find((n) => n.id.endsWith("-display"))!;
    await typeInto(display, "Checkout API");
    await press(button("Validate and plan", dialog));
    expect(dialog.textContent).toContain("SHA-256");
    await press(button("Apply reviewed definition", dialog));
    expectLoaded(host.textContent ?? "");
  });

  test("a person reviews a journey's definition and keeps it", async () => {
    await visit("/tenants/default/critical-user-journeys/complete-checkout");
    await press(button("Edit definition"));
    const dialog = document.querySelector<HTMLElement>("[role=dialog]")!;
    await press(button("Validate and plan", dialog));
    await press(
      button(/^(Keep current revision|Save reviewed journey)$/, dialog),
    );
    expectLoaded(host.textContent ?? "");
  });

  test("a person starts an agent investigation run from the workflows page", async () => {
    await visit("/tenants/default/workflows");
    const tabs = [...host.querySelectorAll<HTMLElement>("[role=tab]")];
    await press(tabs.at(-1)!);
    await press(button("Start a run"));
    const dialog = document.querySelector<HTMLElement>("[role=dialog]")!;
    await typeInto(
      input("workflow-note"),
      "Look at checkout after the deploy.",
    );
    await press(button("Start investigation", dialog));
    expectLoaded(host.textContent ?? "");
  });

  test("an owner links a replay to an SLO and deletes it after typing its ID", async () => {
    const response = await replay("/api/session-replays", {
      headers: { "X-Nines-Tenant": "default" },
    });
    const id = ((await response.json()) as { items: { id: string }[] }).items[0]
      .id;
    await visit(`/tenants/default/replays/${id}`);
    const details = [...host.querySelectorAll("details")].find((d) =>
      d.textContent?.includes("Edit resource links"),
    );
    if (details) details.open = true;
    const box = host.querySelector<HTMLInputElement>(
      "details input[type=checkbox]",
    );
    if (box) {
      await act(async () => box.click());
      await press(button("Save links"));
    }
    await press(button("Delete recording"));
    await typeInto(input("replay-delete-id"), id);
    const dialog = document.querySelector<HTMLElement>("[role=dialog]")!;
    await press(button(/^Delete/, dialog));
    expectLoaded(host.textContent ?? "");
  });

  test("an editor evaluates an SLO at a past time and imports interval counts", async () => {
    await visit("/tenants/default/slos/checkout-success");
    const tab = (label: string) =>
      [...host.querySelectorAll<HTMLElement>("[role=tab]")].find((t) =>
        t.textContent?.includes(label),
      )!;
    await press(tab("Historical status"));
    // A whole minute an hour ago, so the recorded status matches the replay.
    const past = new Date(Date.UTC(2026, 10, 30, 12, 0));
    const local = new Date(past.getTime() - past.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 16);
    await typeDateTime("historical-at", local);
    await press(button("Evaluate"));
    await press(button("Current"));
    await press(tab("Import / collect"));
    const minute = new Date(
      Math.floor(Date.now() / 60000) * 60000 - 10 * 60000,
    );
    await typeInto(
      input("sample-import"),
      JSON.stringify({
        samples: [{ time: minute.toISOString(), good: 999, total: 1000 }],
      }),
    );
    await press(button("Import samples"));
    expectLoaded(host.textContent ?? "");
  });
});
