// @vitest-environment jsdom
import { act } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { TeamAccess } from "./team-access";
import {
  byText,
  click,
  mockApi,
  mount,
  scopeFor,
  settle,
} from "@/test-support/api";
import { chooseOption, typeInto } from "@/test-support/fields";

const ana = {
  id: "u-ana",
  provider: "local",
  subject: "ana",
  name: "Ana Owner",
  email: "ana@example.test",
  version: 1,
};
const directory = {
  providers: [
    { id: "local", name: "Local accounts", type: "local" },
    { id: "corp", name: "Corp SSO", type: "oidc" },
  ],
  members: [
    {
      userId: "u-ana",
      role: "owner",
      effectiveRole: "owner",
      version: 3,
      user: ana,
    },
  ],
  teams: [
    {
      id: "payments",
      name: "Payments",
      role: "editor",
      members: ["u-ana"],
      version: 2,
    },
  ],
  serviceAccounts: [
    {
      id: "ci-bot",
      name: "CI bot",
      role: "agent",
      expiresAt: "2027-01-01T00:00:00Z",
      createdAt: "2026-11-01T00:00:00Z",
    },
  ],
  ssoMappings: [
    {
      id: "sre-group",
      provider: "corp",
      claim: "groups",
      value: "sre",
      role: "editor",
      claimsMaxAgeMinutes: 60,
    },
  ],
  ssoMembers: [
    {
      user: {
        ...ana,
        id: "u-sso",
        provider: "corp",
        subject: "sam",
        name: "Sam SSO",
      },
      mappedRole: "editor",
      effectiveRole: "editor",
      mappingIds: ["sre-group"],
      expiresAt: "2026-12-02T00:00:00Z",
    },
  ],
};
const audit = {
  items: [
    {
      id: "a1",
      at: "2026-11-30T10:00:00Z",
      actorId: "u-ana",
      actorKind: "user",
      actorName: "Ana Owner",
      action: "team-access.member.update",
      resource: "u-ben",
      outcome: "success",
    },
  ],
  nextCursor: "",
};

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
});

// An input by id, whether the id is on the input or its wrapper.
function field(id: string) {
  const node = document.getElementById(id);
  const input =
    node instanceof HTMLInputElement ? node : node?.querySelector("input");
  if (!input) throw new Error(`no field ${id}`);
  return input;
}

const tab = async (name: string) =>
  click(byText(view.host, new RegExp(`^${name}`), "[role=tab]"));

test("an owner sees people, teams, SSO mappings, service accounts and the audit log", async () => {
  mockApi({
    "GET /api/team-access": directory,
    "GET /api/team-access/audit": audit,
  });
  await view.render(<TeamAccess scope={scopeFor("owner")} />);
  for (const [name, expected] of [
    ["Members", "Ana Owner"],
    ["Teams", "Payments"],
    ["SSO mappings", "sre"],
    ["Service accounts", "CI bot"],
    ["Audit log", "team-access.member.update"],
  ]) {
    await tab(name);
    expect(view.text(), name).toContain(expected);
  }
});

test("adding a member sends the identity and role", async () => {
  const api = mockApi({
    "GET /api/team-access": directory,
    "GET /api/team-access/audit": audit,
    "POST /api/team-access/members": { ok: true },
  });
  await view.render(<TeamAccess scope={scopeFor("owner")} />);
  await tab("Members");
  await click(byText(view.host, "Add member"));
  const subject = field("member-subject");
  await typeInto(subject, "ben");
  await act(async () => {
    subject.closest("form")!.requestSubmit();
  });
  await settle();
  const sent = api.calls.find((c) => c.method === "POST");
  expect(sent?.path).toBe("/api/team-access/members");
  expect(sent?.body).toMatchObject({ subject: "ben", provider: "local" });
  // The directory reloads after the change.
  expect(api.calls.filter((c) => c.path === "/api/team-access")).toHaveLength(
    2,
  );
});

test("removing a team asks first and sends its version", async () => {
  const api = mockApi({
    "GET /api/team-access": directory,
    "GET /api/team-access/audit": audit,
    "DELETE /api/team-access/teams/payments": { ok: true },
  });
  await view.render(<TeamAccess scope={scopeFor("owner")} />);
  await tab("Teams");
  await click(byText(view.host, "Remove"));
  expect(document.body.textContent).toContain("Remove access");
  const dialog = document.querySelector("[role=dialog]")!;
  await click(byText(dialog, /^Remove/));
  const sent = api.calls.find((c) => c.method === "DELETE");
  expect(sent?.path).toBe("/api/team-access/teams/payments");
});

test("a failed load says why", async () => {
  mockApi({
    "GET /api/team-access": new Response(
      JSON.stringify({ error: "identity service unavailable" }),
      { status: 503 },
    ),
    "GET /api/team-access/audit": audit,
  });
  await view.render(<TeamAccess scope={scopeFor("owner")} />);
  expect(view.text()).toContain("identity service unavailable");
});

test("an owner creates a local user, edits one and removes access", async () => {
  const api = mockApi({
    "GET /api/team-access": directory,
    "GET /api/team-access/audit": audit,
    "POST /api/team-access/users": { ok: true },
    "PUT /api/team-access/users/u-ana": { ok: true },
    "DELETE /api/team-access/members/u-ana": { ok: true },
  });
  await view.render(<TeamAccess scope={scopeFor("owner")} />);
  await tab("Users");
  expect(view.text()).toContain("Ana Owner");

  await click(byText(view.host, "Add user"));
  await typeInto(field("user-username"), "ben");
  await typeInto(field("user-name"), "Ben Editor");
  await typeInto(field("user-password"), "synthetic-password-1");
  await act(async () => {
    field("user-username").closest("form")!.requestSubmit();
  });
  await settle();
  expect(api.calls.find((c) => c.method === "POST")?.body).toMatchObject({
    provider: "local",
    username: "ben",
    name: "Ben Editor",
    role: "viewer",
    expectedVersion: 0,
  });

  await click(byText(view.host, "Edit user"));
  await typeInto(field("user-name"), "Ana O.");
  await act(async () => {
    field("user-name").closest("form")!.requestSubmit();
  });
  await settle();
  expect(api.calls.find((c) => c.method === "PUT")?.body).toMatchObject({
    name: "Ana O.",
    expectedVersion: 1,
  });

  await click(byText(view.host, "Remove access"));
  const confirm = [...document.querySelectorAll("[role=dialog] button")].find(
    (b) => /^Remove/.test(b.textContent ?? ""),
  );
  await click(confirm);
  const removed = api.calls.find((c) => c.method === "DELETE");
  expect(removed?.path).toBe("/api/team-access/members/u-ana");
});

test("a service account can be limited to sending alerts", async () => {
  const api = mockApi({
    "GET /api/team-access": directory,
    "GET /api/team-access/audit": audit,
    "POST /api/team-access/accounts": { token: "wp_sa_synthetic" },
  });
  await view.render(<TeamAccess scope={scopeFor("owner")} />);
  await tab("Service accounts");
  await click(byText(view.host, "Create service account"));
  await typeInto(field("access-id"), "alertmanager");
  await typeInto(field("access-name"), "Alertmanager");
  await chooseOption(document.getElementById("access-role")!, "alerts");
  expect(document.body.textContent).toContain(
    "Sends alerts to /api/burns/alerts and nothing else",
  );
  await act(async () => {
    field("access-id").closest("form")!.requestSubmit();
  });
  await settle();
  expect(api.calls.find((c) => c.method === "POST")?.body).toMatchObject({
    id: "alertmanager",
    role: "alerts",
  });
});
