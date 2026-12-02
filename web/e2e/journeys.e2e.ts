import {
  expect,
  test,
  type APIRequestContext,
  type Page,
} from "@playwright/test";

// The user journeys, in order, against the real server: an administrator
// signs in and adds a reviewer, who sets a password from a setup link; an
// alert opens a budget burn; one person builds a workflow and another
// approves it; it runs, and a run waits for a person's approval.

const tenant = "e2e";
const admin = { user: "admin", password: process.env.NINES_E2E_PASSWORD! };
const reviewer = { user: "reviewer", password: `rv-${Date.now()}-e2e` };

test.describe.configure({ mode: "serial" });

function api(request: APIRequestContext) {
  const headers = {
    Authorization: `Bearer ${process.env.NINES_E2E_TOKEN}`,
    "X-Nines-Tenant": tenant,
  };
  return {
    apply: (yaml: string, revision = 0) =>
      request.post("/api/resources/apply", {
        headers: {
          ...headers,
          "Content-Type": "application/yaml",
          "If-Match": `"${revision}"`,
        },
        data: yaml,
      }),
    alert: (signals: object[]) =>
      request.post("/api/burns/alerts", { headers, data: { signals } }),
    budget: async (slo: string) => {
      const r = await request.get(`/api/slos/${slo}/budget`, { headers });
      expect(r.status(), await r.text()).toBe(200);
      return r.json();
    },
  };
}

async function signIn(page: Page, who: { user: string; password: string }) {
  await page.goto("/login");
  await page.getByLabel("Username").fill(who.user);
  await page.getByLabel("Password", { exact: true }).fill(who.password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/tenants\/e2e\//);
}

async function signOut(page: Page) {
  await page.context().clearCookies();
}

test("an alert opens a budget burn that people can link and follow up", async ({
  page,
  request,
}) => {
  const slo = await api(request).apply(`apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: checkout, project: shop}
spec:
  displayName: Checkout availability
  service: checkout
  target: 0.99
  measurement:
    type: availability
    metric: checkout_requests_total
    labels: {service: checkout}
    successLabels: {code: "200"}
    observationPoint: Completed checkout requests at the load balancer.
`);
  expect(slo.status(), await slo.text()).toBe(200);
  const opened = await api(request).alert([
    {
      source: "pagerduty",
      key: "P-e2e-1",
      status: "firing",
      title: "Checkout errors after deploy",
      url: "https://pagerduty.example/incidents/P1",
      slos: ["checkout"],
    },
  ]);
  expect(opened.status(), await opened.text()).toBe(200);

  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/burns`);
  await expect(
    page.getByRole("heading", { name: "Checkout errors after deploy" }),
  ).toBeVisible();
  await expect(page.getByText("SLO didn't alert").first()).toBeVisible();
  await page.getByRole("button", { name: "Edit links" }).click();
  await page
    .getByLabel("Postmortem", { exact: true })
    .fill("https://docs.example/pm-1");
  await page.getByLabel("The postmortem is published").check();
  await page.getByRole("button", { name: "Save links" }).click();
  await expect(
    page.getByRole("link", { name: /Open the postmortem/ }),
  ).toBeVisible();
  await expect(page.getByText("Published", { exact: true })).toBeVisible();

  // A follow-up past its due date shows on the SLO and in its budget decision.
  await page.getByRole("button", { name: "Add action item" }).click();
  await page.getByLabel("Action 2", { exact: true }).fill("Cap client retries");
  await page.getByLabel("Action 2 owner").fill("payments");
  await page.getByLabel("Action 2 due").fill("2026-01-15");
  await page.getByRole("combobox", { name: "Action 2 SLO" }).click();
  await page.getByRole("option", { name: "Checkout availability" }).click();
  await page.getByRole("button", { name: "Save action items" }).click();
  await expect(
    page.getByRole("button", { name: "Save action items" }),
  ).toHaveCount(0);
  await page.goto(`/tenants/${tenant}/slos/checkout`);
  const open = page.locator('section[aria-labelledby="open-action-items"]');
  await expect(open.getByText("Cap client retries")).toBeVisible();
  await expect(open.getByText(/overdue/)).toBeVisible();
  const decision = await api(request).budget("checkout");
  expect(decision.overdueActionItems).toEqual([
    expect.objectContaining({ title: "Cap client retries", owner: "payments" }),
  ]);
});

test("an administrator adds a reviewer, who sets a password from the setup link", async ({
  page,
  browser,
}) => {
  await signIn(page, admin);
  await page.goto("/admin/users");
  await page.getByRole("button", { name: "Create user" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Username").fill(reviewer.user);
  await dialog.getByLabel("Display name").fill("Riya Reviewer");
  await dialog.getByRole("combobox", { name: "Tenant role" }).click();
  await page.getByRole("option", { name: "editor" }).click();
  await dialog.getByRole("button", { name: "Save change" }).click();

  // The link is shown once, and must stay on screen to be copied.
  const link = page.locator("#setup-link");
  await expect(link).toBeVisible();
  await page.waitForTimeout(1500);
  await expect(link).toBeVisible();
  const url = await link.inputValue();
  expect(url).toContain("/setup#");

  const fresh = await browser.newContext();
  const person = await fresh.newPage();
  await person.goto(url);
  await person.getByLabel("New password").fill(reviewer.password);
  await person.getByLabel("Confirm password").fill(reviewer.password);
  await person.getByRole("button", { name: "Set password" }).click();
  await expect(person.getByText("Password set")).toBeVisible();
  await signIn(person, reviewer);
  await fresh.close();
});

const flow = `apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: checkout-evidence, project: shop}
spec:
  displayName: Checkout evidence check
  trigger:
    burnOpened: {slos: [checkout]}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: check
      runSkill: {skill: evidence-check, question: Is checkout within target?}
    - id: approve
      if: {step: check, outcome: findings}
      requireApproval: {reason: The evidence check reported findings.}
    - id: follow-up
      addActionItem: {title: Look at the checkout evidence, kind: detect, owner: payments}
`;

test("one person builds a workflow and another approves it", async ({
  page,
}) => {
  await signIn(page, reviewer);
  await page.goto(`/tenants/${tenant}/workflows`);
  await page.getByRole("button", { name: "New workflow" }).first().click();
  await page.getByRole("button", { name: "Code", exact: true }).click();
  await page.getByLabel("YAML").fill(flow);
  await page.getByRole("button", { name: "Builder", exact: true }).click();

  // The canvas shows the trigger and the steps in order.
  const nodes = page.locator("[data-workflow-node]");
  await expect(nodes).toHaveCount(5);
  await expect(page.getByText("if findings")).toBeVisible();

  await page.getByRole("button", { name: "Check", exact: true }).click();
  await expect(page.getByText("Ready to save as revision 1.")).toBeVisible();
  await page
    .getByRole("button", { name: "Save revision", exact: true })
    .click();
  await expect(page.getByText("Revision 1 awaiting approval")).toBeVisible();
  // The author is not offered approval.
  await expect(
    page.getByText("Waiting for an owner or editor other than its author"),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Approve revision 1", exact: true }),
  ).toHaveCount(0);

  await signOut(page);
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/workflows`);
  await page.getByRole("button", { name: /Checkout evidence check/ }).click();
  await page
    .getByRole("button", { name: "Approve revision 1", exact: true })
    .click();
  await expect(page.getByText("Active · revision 1")).toBeVisible();
  await expect(page.getByText(/Approved by admin/)).toBeVisible();
});

test("a test run waits for a person when the review reports findings", async ({
  page,
}) => {
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/workflows`);
  await page.getByRole("button", { name: /Checkout evidence check/ }).click();
  await page.getByRole("combobox", { name: "Run it for" }).click();
  await page.getByRole("option", { name: /Burn: Checkout errors/ }).click();
  await page.getByRole("button", { name: "Test run", exact: true }).click();

  // The SLO has no data, so the review cannot say it is within target.
  await expect(page.getByText("Waiting for approval").first()).toBeVisible({
    timeout: 45_000,
  });
  await expect(page.getByText(/· reported findings/)).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Open the review" }),
  ).toBeVisible();
  await page.getByLabel("Reason (optional)").fill("Checked the review.");
  await page
    .getByRole("button", { name: "Approve and continue", exact: true })
    .click();
  await expect(
    page.getByText(/Approved by admin: Checked the review/),
  ).toBeVisible({
    timeout: 30_000,
  });
  await expect(
    page.getByText("Added action item: Look at the checkout evidence"),
  ).toBeVisible({
    timeout: 30_000,
  });

  // The action item is on the burn.
  await page
    .getByRole("link", { name: "See the action item on the burn" })
    .click();
  const items = page.locator(
    'section[aria-labelledby="incident-actions"] input:not([type="checkbox"])',
  );
  await expect
    .poll(() =>
      items.evaluateAll((all) => all.map((i) => (i as HTMLInputElement).value)),
    )
    .toContain("Look at the checkout evidence");
});

test("a skill's evals run in the contract tier, and approval shows what was evaluated", async ({
  page,
}) => {
  await signIn(page, reviewer);
  await page.goto(`/tenants/${tenant}/workflows`);
  await page.getByRole("tab", { name: "Skills" }).click();
  await page.getByRole("button", { name: "New skill", exact: true }).click();
  await page.getByRole("button", { name: "Code", exact: true }).click();
  await page.getByLabel("YAML").fill(`apiVersion: nines.dev/v1beta1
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
  await page.getByRole("button", { name: "Check", exact: true }).click();
  await page
    .getByRole("button", { name: "Save revision", exact: true })
    .click();
  await expect(page.getByText("Revision 1 awaiting approval")).toBeVisible();
  await expect(
    page.getByText(/No behaviour evaluation recorded for this revision/),
  ).toBeVisible();

  await page
    .getByRole("button", { name: "Run contract checks", exact: true })
    .click();
  await expect(page.getByText("Contract checks: 1 of 1 passed")).toBeVisible();
  // The server has no model, and says so.
  await page
    .getByRole("button", { name: "Run with the model", exact: true })
    .click();
  await expect(page.getByText(/no model is configured/)).toBeVisible();
});

test("labels added while defining an SLO reach its YAML", async ({ page }) => {
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/slos`);
  await page.getByRole("button", { name: "Define objective" }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByText(/^Optional settings: per-customer, labels/).click();
  await dialog.getByRole("button", { name: "Add label" }).click();
  // The new row stays until it is filled in.
  await dialog.getByLabel("Label name").last().fill("team");
  await dialog.getByLabel("Value", { exact: true }).last().fill("payments");
  await dialog.getByRole("tab", { name: "YAML" }).click();
  await expect(
    dialog.getByLabel("ServiceLevelObjective manifest (YAML)"),
  ).toHaveValue(/labels:\s*\n\s*team: payments/);
});
