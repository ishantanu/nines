import { expect, test } from "@playwright/test";
import { admin, api, signIn, tenant } from "./support";

// The core path: define an SLO, measure it, read its status and error
// budget, and meet a conflicting change made by someone else.

const slo = `apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: golden-checkout, project: golden}
spec:
  displayName: Golden checkout
  service: checkout
  target: 0.99
  window: 1h
  queries:
    good: sum(increase(golden_requests_total{code="200"}[1m]))
    total: sum(increase(golden_requests_total[1m]))
`;

test("a person defines an SLO, reads its status and budget, and meets a conflicting edit", async ({
  page,
  request,
}) => {
  // It may wait up to 40 seconds for the start of a minute.
  test.setTimeout(120_000);
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/slos`);
  await page.getByRole("button", { name: "Define objective" }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("tab", { name: "YAML" }).click();
  await dialog.getByLabel("ServiceLevelObjective manifest (YAML)").fill(slo);
  await dialog.getByRole("button", { name: "Validate and plan" }).click();
  await expect(dialog.getByText(/SHA-256/)).toBeVisible();
  await dialog.getByRole("button", { name: "Apply definition" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);

  // An hour of complete minutes, 999 of 1000 requests good. The window moves
  // on at each minute, so start early in one: the status below must be read
  // before the next minute leaves the oldest sample outside the window.
  const intoMinute = Date.now() % 60_000;
  if (intoMinute > 20_000) await page.waitForTimeout(60_500 - intoMinute);
  const now = Math.floor(Date.now() / 60_000) * 60_000;
  const samples = Array.from({ length: 60 }, (_, i) => ({
    time: new Date(now - (60 - i) * 60_000).toISOString(),
    good: 999,
    total: 1000,
  }));
  const pushed = await api(request).samples("golden-checkout", samples);
  expect(pushed.status(), await pushed.text()).toBe(200);

  await page.goto(`/tenants/${tenant}/slos/golden-checkout`);
  const metric = (label: string) =>
    page.locator(".summary-metric", { hasText: label });
  await expect(metric("Observed SLI")).toContainText("99.900%");
  // A 99% target allows 1% bad; 0.1% was bad, so 90% of the budget is left.
  await expect(metric("Budget left")).toContainText("90.0%");
  await expect(metric("Data coverage")).toContainText("100.0%");

  // Someone else changes the SLO after this person planned an edit.
  await page.getByRole("tab", { name: /Configuration/ }).click();
  await page.getByRole("button", { name: "Edit definition" }).click();
  const edit = page.getByRole("dialog");
  await edit.getByRole("tab", { name: "YAML" }).click();
  await edit
    .getByLabel("ServiceLevelObjective manifest (YAML)")
    .fill(slo.replace("Golden checkout", "Golden checkout (renamed)"));
  await edit.getByRole("button", { name: "Validate and plan" }).click();
  await expect(edit.getByText(/SHA-256/)).toBeVisible();
  const other = await api(request).apply(
    slo.replace("target: 0.99", "target: 0.995"),
    1,
  );
  expect(other.status(), await other.text()).toBe(200);
  await edit.getByRole("button", { name: "Apply definition" }).click();
  await expect(edit.getByRole("alert")).toContainText(
    /changed|conflict|revision/i,
  );
});

test("an SLO without policies gets the standard alerts for its own window", async ({
  page,
  request,
}) => {
  const applied = await api(request).apply(`apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: default-alerts, project: golden}
spec:
  displayName: Default alerts
  service: checkout
  target: 0.999
  queries:
    good: sum(increase(golden_requests_total{code="200"}[1m]))
    total: sum(increase(golden_requests_total[1m]))
`);
  expect(applied.status(), await applied.text()).toBe(200);
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/slos/default-alerts`);
  await page.getByRole("tab", { name: /Configuration/ }).click();
  await page.getByRole("button", { name: "Edit definition" }).click();
  const edit = page.getByRole("dialog");
  // The default 28-day window spends 2% of the budget in an hour at 13.44x
  // and 5% in six hours at 5.6x; 14.4 and 6 are the 30-day rates.
  const thresholds = edit.getByLabel("Burn threshold");
  await expect(thresholds).toHaveCount(3);
  await expect(thresholds.nth(0)).toHaveValue("13.44");
  await expect(thresholds.nth(1)).toHaveValue("5.6");
  await expect(thresholds.nth(2)).toHaveValue("1");
});
