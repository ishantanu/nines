import { expect, test } from "@playwright/test";
import { admin, signIn, tenant } from "./support";

// On wide screens the tenant switcher is the sidebar heading, with the rest of
// the navigation; on narrow screens, where the sidebar is hidden, the header
// keeps it.

test("the sidebar heading names the current tenant and lists tenants", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/home`);
  const sidebar = page.getByRole("complementary", {
    name: "Workspace navigation",
  });
  // The heading names the current tenant and opens the tenant menu.
  const trigger = sidebar.getByRole("button", { name: /, Open menu$/ });
  await expect(trigger).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Switch tenant" }),
  ).toBeHidden();

  // From the keyboard the menu opens on the current tenant and Escape returns
  // focus to the heading.
  await trigger.focus();
  await page.keyboard.press("Enter");
  const current = page.getByRole("menuitem", { name: new RegExp(tenant) });
  await expect(current).toBeFocused();
  await expect(current).toHaveAttribute("aria-current", "true");
  await page.keyboard.press("Escape");
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await expect(trigger).toBeFocused();
});

test("narrow screens keep the tenant switcher in the header", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/home`);
  await page.getByRole("button", { name: "Switch tenant" }).click();
  await expect(
    page.getByRole("dialog", { name: "Switch tenant" }),
  ).toBeVisible();
});

// The theme switch follows the same split: the sidebar footer on wide
// screens, the header on narrow ones.
test("the theme switch sits in the sidebar footer on wide screens", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/home`);
  const sidebar = page.getByRole("complementary", {
    name: "Workspace navigation",
  });
  const banner = page.getByRole("banner");
  const toggle = sidebar.getByRole("button", {
    name: /^Switch to (light|dark) mode$/,
  });
  await expect(toggle).toBeVisible();
  await expect(
    banner.getByRole("button", { name: /^Switch to (light|dark) mode$/ }),
  ).toBeHidden();
  const html = page.locator("html");
  const wasDark = await html.evaluate((el) => el.classList.contains("dark"));
  await toggle.click();
  await expect(html).toHaveClass(wasDark ? /^(?!.*\bdark\b)/ : /\bdark\b/);
});

test("narrow screens keep the theme switch in the header", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await signIn(page, admin);
  await page.goto(`/tenants/${tenant}/home`);
  await expect(
    page
      .getByRole("banner")
      .getByRole("button", { name: /^Switch to (light|dark) mode$/ }),
  ).toBeVisible();
});
