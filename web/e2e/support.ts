import { expect, type APIRequestContext, type Page } from "@playwright/test";

// Shared by the browser suites: the tenant the harness creates, its
// administrator, and API access with the owner token it generates.

export const tenant = "e2e";
export const admin = {
  user: "admin",
  password: process.env.NINES_E2E_PASSWORD!,
};

export function api(request: APIRequestContext) {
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
    samples: (slo: string, samples: object[]) =>
      request.post(`/api/slos/${slo}/samples`, {
        headers,
        data: { samples },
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

export async function signIn(
  page: Page,
  who: { user: string; password: string },
) {
  await page.goto("/login");
  await page.getByLabel("Username").fill(who.user);
  await page.getByLabel("Password", { exact: true }).fill(who.password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/tenants\/e2e\//);
}

export async function signOut(page: Page) {
  await page.context().clearCookies();
}
