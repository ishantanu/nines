import { expect, test, type Page } from "@playwright/test";
import { admin, signIn } from "./support";

// A platform administrator creates a tenant and its first owner; the owner
// sets a password from the setup link and signs in; the tenant is retired,
// which makes it read-only, and then deleted with its ID typed.

const owner = { user: "ana", password: `ana-${Date.now()}-e2e` };

async function dialogSubmit(page: Page) {
  await page.locator('[role="dialog"] button[type="submit"]').click();
}

test("a platform administrator runs a tenant's lifecycle from the console", async ({
  page,
  browser,
}) => {
  await signIn(page, admin);
  await page.goto("/admin/tenants");
  await page.getByRole("button", { name: "Create tenant" }).click();
  await page.locator("#tenant-id").fill("acme");
  await page.locator("#tenant-name").fill("Acme");
  await page.locator("#tenant-username").fill(owner.user);
  await page.locator("#tenant-owner-name").fill("Ana Owner");
  await page.locator("#tenant-reason").fill("Onboard Acme");
  await dialogSubmit(page);

  // The first owner gets a setup link, shown once; never a password.
  const link = page.locator("#setup-link");
  await expect(link).toBeVisible();
  const url = await link.inputValue();
  expect(url).toContain("/setup#");
  await page.getByRole("button", { name: "Done" }).click();
  await expect(page.getByRole("row", { name: /Acme/ })).toBeVisible();

  const fresh = await browser.newContext();
  const person = await fresh.newPage();
  await person.goto(url);
  await person.getByLabel("New password").fill(owner.password);
  await person.getByLabel("Confirm password").fill(owner.password);
  await person.getByRole("button", { name: "Set password" }).click();
  await expect(person.getByText("Password set")).toBeVisible();
  await person.goto("/login");
  await person.getByLabel("Username").fill(owner.user);
  await person.getByLabel("Password", { exact: true }).fill(owner.password);
  await person.getByRole("button", { name: "Sign in" }).click();
  await expect(person).toHaveURL(/\/tenants\/acme\//);

  // Retiring makes the tenant read-only.
  await page.getByRole("button", { name: "Retire Acme" }).click();
  await page.locator("#tenant-reason").fill("Acme left");
  await dialogSubmit(page);
  await expect(
    page.getByRole("row", { name: /Acme/ }).getByText("Retired"),
  ).toBeVisible();
  // The owner's portal says so and offers no edits; the server refuses
  // changes on its own (internal/httpapi/router_test.go).
  await person.goto("/tenants/acme/slos");
  await expect(
    person.getByText("This tenant is retired and read-only"),
  ).toBeVisible();
  await expect(
    person.getByRole("heading", { name: "Service level objectives" }),
  ).toBeVisible();
  await expect(
    person.getByRole("button", { name: "Define objective" }),
  ).toHaveCount(0);
  await fresh.close();

  // Deleting needs the tenant's ID typed exactly.
  await page.getByRole("button", { name: "Delete Acme" }).click();
  await page.locator("#tenant-reason").fill("Acme left");
  await page.locator("#tenant-confirm").fill("Acme");
  await expect(
    page.locator('[role="dialog"] button[type="submit"]'),
  ).toHaveAttribute("aria-disabled", "true");
  await page.locator("#tenant-confirm").fill("acme");
  await dialogSubmit(page);
  await expect(page.getByRole("row", { name: /Acme/ })).toHaveCount(0);
});
