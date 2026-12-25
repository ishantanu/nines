import { expect, test } from "@playwright/test";
import { admin, signIn, tenant } from "./support";

// A saved credential is only ever sent to the address it was entered for.
test("changing a connection's address asks for its credential again", async ({
  page,
}) => {
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/telemetry-connections`);
  await page.getByRole("button", { name: "Add telemetry connection" }).click();
  const form = page.getByRole("dialog");
  await form.getByLabel("Connection name").fill("metrics");
  await form.getByLabel("Query endpoint").fill("http://127.0.0.1:9");
  await form.getByLabel(/^Bearer token/).fill("synthetic-first-token");
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form).toBeHidden();

  const edit = page.getByRole("button", { name: "Edit telemetry connection" });
  await edit.click();
  const token = form.getByLabel(/^Bearer token/);
  await expect(form.getByText("leave blank to retain")).toBeVisible();
  await form.getByLabel("Query endpoint").fill("http://127.0.0.1:10");
  await expect(form.getByText("The address changed.")).toBeVisible();
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form).toBeVisible();
  await expect(token).toBeFocused();
  await token.fill("synthetic-second-token");
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form).toBeHidden();
  await expect(page.getByText("http://127.0.0.1:10")).toBeVisible();

  // An edit that keeps the address keeps the credential.
  await edit.click();
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form).toBeHidden();

  await page
    .getByRole("button", { name: "Delete telemetry connection" })
    .click();
  await page.getByRole("dialog").getByRole("button", { name: /^Delete/ }).click();
  await expect(edit).toHaveCount(0);
});
