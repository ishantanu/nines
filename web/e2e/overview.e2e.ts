import { expect, test } from "@playwright/test";
import { admin, api, signIn, tenant } from "./support";

// The overview leads with what needs attention: summary counts, the budget
// chart and a table where an exhausted objective is listed for review.

const slo = `apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: overview-payments, project: overview}
spec:
  displayName: Overview payments
  service: payments
  target: 0.99
  window: 1h
  queries:
    good: sum(increase(overview_requests_total{code="200"}[1m]))
    total: sum(increase(overview_requests_total[1m]))
`;

test("the overview lists an exhausted objective for review and opens it", async ({
  page,
  request,
}) => {
  test.setTimeout(120_000);
  const applied = await api(request).apply(slo);
  expect(applied.status(), await applied.text()).toBe(200);
  // An hour of complete minutes with 5% bad requests spends five times the
  // 1% budget, so the objective is degraded with its budget exhausted.
  const intoMinute = Date.now() % 60_000;
  if (intoMinute > 20_000) await page.waitForTimeout(60_500 - intoMinute);
  const now = Math.floor(Date.now() / 60_000) * 60_000;
  const samples = Array.from({ length: 60 }, (_, i) => ({
    time: new Date(now - (60 - i) * 60_000).toISOString(),
    good: 950,
    total: 1000,
  }));
  const pushed = await api(request).samples("overview-payments", samples);
  expect(pushed.status(), await pushed.text()).toBe(200);

  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/home`);
  await expect(
    page
      .locator(".notch-metric", { hasText: "Burning budget" })
      .locator("dt + dd"),
  ).not.toHaveText("0");
  await expect(
    page.getByRole("heading", { name: "SLI against SLO target" }),
  ).toBeVisible();
  // The SLI chart opens on the objective that most needs attention.
  await expect(
    page.getByRole("combobox", {
      name: "Objective for the SLI chart",
    }),
  ).toContainText("Overview payments");

  await page.getByRole("button", { name: /^Needs review/ }).click();
  const row = page.locator('[data-slot="overview-slo-row"]', {
    hasText: "Overview payments",
  });
  await expect(row).toContainText("99.00%");
  await expect(row).toContainText("1h");
  await expect(row).toContainText("degraded");
  await row.getByRole("button", { name: "Overview payments" }).click();
  await expect(page).toHaveURL(
    new RegExp(`/tenants/${tenant}/slos/overview-payments`),
  );
});
