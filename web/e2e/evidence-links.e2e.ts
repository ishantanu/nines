import { expect, test } from "@playwright/test";
import { admin, api, signIn, tenant } from "./support";

// An owner sets the links once per connection; responders find them filled in
// on the SLO and on its budget burn.
test("an SLO and its budget burn link to logs filled in for the SLO", async ({
  page,
  request,
}) => {
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/telemetry-connections`);
  await page.getByRole("button", { name: "Add telemetry connection" }).click();
  const form = page.getByRole("dialog");
  await form.getByLabel("Connection name").fill("linked");
  await form.getByLabel("Query endpoint").fill("http://127.0.0.1:9");
  await form.getByRole("button", { name: "Add link" }).click();
  await form.getByLabel("Link 1 name").fill("Logs");
  const url = form.getByLabel("Link 1 URL");
  await url.fill("http://logs.example.test/?s=${service}");
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form.getByRole("alert")).toContainText("https://");
  await url.fill(
    "https://logs.example.test/?s=${service}&t=${label.team}&from=${from}&to=${to}",
  );
  await form.getByRole("button", { name: "Add link" }).click();
  await form.getByLabel("Link 2 name").fill("Traces");
  await form
    .getByLabel("Link 2 URL")
    .fill("https://traces.example.test/?r=${label.region}");
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form).toBeHidden();
  await expect(page.getByText("Logs, Traces", { exact: true })).toBeVisible();

  const applied = await api(request).apply(`apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: linked-checkout, project: golden}
spec:
  labels: {team: web pay}
  displayName: Linked checkout
  service: checkout
  connection: linked
  target: 0.99
  window: 1h
  queries:
    good: sum(increase(golden_requests_total{code="200"}[1m]))
    total: sum(increase(golden_requests_total[1m]))
`);
  expect(applied.status(), await applied.text()).toBe(200);

  await page.goto(`/tenants/${tenant}/slos/linked-checkout`);
  const logs = page.getByRole("link", { name: /^Logs/ });
  await expect(logs).toHaveAttribute(
    "href",
    /^https:\/\/logs\.example\.test\/\?s=checkout&t=web%20pay&from=\d{13}&to=\d{13}$/,
  );
  await expect(
    page.getByText("Traces needs the label region on this SLO."),
  ).toBeVisible();

  const started = new Date(Date.now() - 30 * 60_000);
  const burn = await api(request).alert([
    {
      source: "pagerduty",
      key: "linked-1",
      title: "Linked checkout is failing",
      status: "firing",
      startedAt: started.toISOString(),
      slos: ["linked-checkout"],
    },
  ]);
  expect(burn.status(), await burn.text()).toBe(200);
  await page.goto(`/tenants/${tenant}/burns`);
  await expect(
    page.getByRole("heading", {
      name: "Logs, traces and dashboards for Linked checkout",
    }),
  ).toBeVisible();
  const href = (await logs.getAttribute("href"))!;
  // From 15 minutes before the burn opened.
  expect(Number(new URL(href).searchParams.get("from"))).toBeLessThan(
    Date.now() - 14 * 60_000,
  );
});
