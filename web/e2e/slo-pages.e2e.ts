import { expect, test } from "@playwright/test";
import { admin, api, signIn, tenant } from "./support";

// Many objectives page through the overview table and the SLO inventory
// instead of being cut off or listed in one long page.

const slo = (i: number) => `apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: paging-${i}, project: paging}
spec:
  displayName: Paging ${i}
  service: paging
  target: 0.99
  window: 1h
  queries:
    good: sum(increase(paging_requests_total{code="200"}[1m]))
    total: sum(increase(paging_requests_total[1m]))
`;

test("many objectives page through the overview and the SLO inventory", async ({
  page,
  request,
}) => {
  test.setTimeout(120_000);
  for (let i = 1; i <= 13; i++) {
    const applied = await api(request).apply(slo(i));
    expect(applied.status(), await applied.text()).toBe(200);
  }
  await signIn(page, admin);

  await page.goto(`/tenants/${tenant}/home`);
  const overviewPages = page.getByRole("navigation", {
    name: "Overview objective pages",
  });
  await expect(overviewPages).toBeVisible();
  const rows = page.locator('[data-slot="overview-slo-row"]');
  await expect(rows).toHaveCount(8);
  const first = await rows.first().textContent();
  await overviewPages.getByRole("button", { name: /next/i }).click();
  await expect(rows.first()).not.toHaveText(first ?? "");

  await page.goto(`/tenants/${tenant}/slos`);
  const sloPages = page.getByRole("navigation", { name: "SLO pages" });
  await expect(sloPages).toBeVisible();

  // The inventory opens on the least budget remaining and offers other orders.
  const sort = page.getByRole("combobox", { name: "Sort by" });
  await expect(sort).toContainText("Least budget remaining");
  await sort.click();
  await page.getByRole("option", { name: "Name (A–Z)" }).click();
  await expect(sort).toContainText("Name (A–Z)");
  const titles = await page
    .locator('[data-slot="slo-metric-card"]')
    .evaluateAll((cards) =>
      cards.map((c) =>
        (
          c.querySelector("h1,h2,h3,h4,h5,h6,[role=heading]")?.textContent ?? ""
        ).trim(),
      ),
    );
  expect(titles.length).toBe(12);
  expect(titles).toEqual(
    [...titles].sort(new Intl.Collator(undefined, { numeric: true }).compare),
  );
  await expect(page.locator('[data-slot="slo-metric-card"]')).toHaveCount(12);
  await sloPages.getByRole("button", { name: /next/i }).click();
  await expect(
    page.locator('[data-slot="slo-metric-card"]').first(),
  ).toBeVisible();
  expect(
    await page.locator('[data-slot="slo-metric-card"]').count(),
  ).toBeLessThanOrEqual(12);
});
