import { expect, test, type Page } from "@playwright/test";
import { admin, api, signIn, tenant } from "./support";

// Layout checks that need a real browser: jsdom lays nothing out. On every
// workspace page, at a short desktop window and at phone width, nothing may
// scroll sideways, and every dialog a page opens must scroll with the mouse
// wheel to its last control, fit the window and not overflow sideways.

const pages = [
  "home",
  "slos",
  "slos/layout-checkout",
  "critical-user-journeys",
  "critical-user-journeys/layout-purchase",
  "service-dependencies",
  "measurements",
  "reviews",
  "burns",
  "intents",
  "workflows",
  "alerts",
  "agent-evidence",
  "replays",
  "telemetry-connections",
  "audit",
  "access-control",
  "clients",
];

const sizes = [
  { name: "desktop", width: 1280, height: 640 },
  { name: "phone", width: 390, height: 740 },
];

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ request }) => {
  // Content for the pages to lay out, under names the journeys do not use.
  for (const yaml of [
    `apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata: {name: layout-checkout, project: layout}
spec:
  displayName: Checkout availability for the layout checks, with a long name
  service: checkout
  target: 0.99
  measurement:
    type: availability
    metric: checkout_requests_total
    labels: {service: checkout}
    successLabels: {code: "200"}
    observationPoint: Completed checkout requests at the load balancer.
`,
    `apiVersion: nines.dev/v1beta1
kind: CriticalUserJourney
metadata: {name: layout-purchase, project: layout}
spec:
  displayName: Purchase
  description: People pay for their basket.
  owner: payments
  criticality: high
  slos: [{id: layout-checkout, required: true}]
  steps: [{id: pay, name: Pay, actor: user, sloRefs: [layout-checkout]}]
`,
  ]) {
    const response = await api(request).apply(yaml);
    expect(response.status(), await response.text()).toBe(200);
  }
});

// Problems are collected, so one run reports every broken page and dialog.
async function checkPage(page: Page, where: string, problems: string[]) {
  const sideways = await page.evaluate(
    () =>
      document.documentElement.scrollWidth -
      document.documentElement.clientWidth,
  );
  if (sideways > 1)
    problems.push(`${where}: the page scrolls ${sideways}px sideways`);
  const triggers = page.locator('main button[aria-haspopup="dialog"]:visible');
  const count = await triggers.count();
  for (let i = 0; i < count; i++) {
    const trigger = triggers.nth(i);
    if (await trigger.isDisabled()) continue;
    const label =
      ((await trigger.textContent()) ?? "").trim() || `dialog ${i + 1}`;
    await trigger.click();
    const dialog = page.getByRole("dialog").last();
    if (!(await dialog.isVisible().catch(() => false))) continue;
    await checkDialog(page, dialog, `${where} › ${label}`, problems);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);
  }
}

async function checkDialog(
  page: Page,
  dialog: ReturnType<Page["getByRole"]>,
  where: string,
  problems: string[],
) {
  // Let the opening animation settle before measuring.
  await page.waitForTimeout(250);
  const viewport = page.viewportSize()!;
  const box = (await dialog.boundingBox())!;
  if (box.y < -1 || box.y + box.height > viewport.height + 1)
    problems.push(`${where}: the dialog does not fit the window`);
  // The element that scrolls: the dialog body, or any scroller inside a
  // dialog or sheet that is taller than its box.
  const scroller = await dialog.evaluateHandle((d) => {
    const overflowing = (n: HTMLElement) =>
      /auto|scroll/.test(getComputedStyle(n).overflowY) &&
      n.scrollHeight > n.clientHeight + 2;
    const body = d.querySelector<HTMLElement>("[data-slot=dialog-body]");
    const all = [d, ...d.querySelectorAll<HTMLElement>("*")] as HTMLElement[];
    return (body && overflowing(body) ? body : all.find(overflowing)) ?? null;
  });
  const element = scroller.asElement();
  if (element) {
    // One turn of the wheel must move it: a nested scroller with nothing to
    // scroll, or a cancelled wheel event, leaves it where it is.
    // Wheel where the scroller itself is the nearest one: a canvas or list
    // inside it rightly scrolls first.
    const point = await element.evaluate((n) => {
      const r = n.getBoundingClientRect();
      const top = Math.max(r.top, 0);
      const bottom = Math.min(r.bottom, innerHeight);
      const x = r.left + r.width / 2;
      // From the middle outwards, where a person scrolls the content.
      const middle = (top + bottom) / 2;
      const ys: number[] = [];
      for (let d = 0; d < (bottom - top) / 2 - 10; d += 15)
        ys.push(middle + d, middle - d);
      for (const y of ys) {
        let hit = document.elementFromPoint(x, y) as HTMLElement | null;
        while (hit && hit !== n) {
          const s = getComputedStyle(hit).overflowY;
          if (/auto|scroll/.test(s) && hit.scrollHeight > hit.clientHeight)
            break;
          hit = hit.parentElement;
        }
        if (hit === n) return { x, y };
      }
      return { x, y: (top + bottom) / 2 };
    });
    await page.mouse.move(point.x, point.y);
    const before = await element.evaluate((n) => n.scrollTop);
    await page.mouse.wheel(0, 200);
    await page.waitForTimeout(200);
    if ((await element.evaluate((n) => n.scrollTop)) <= before)
      problems.push(`${where}: the mouse wheel does not scroll it`);
    await element.evaluate((n) => n.scrollTo({ top: n.scrollHeight }));
    await page.waitForTimeout(100);
  }
  const sideways = await (element ?? dialog).evaluate(
    (n) => n.scrollWidth - n.clientWidth,
  );
  if (sideways > 1)
    problems.push(`${where}: the dialog overflows ${sideways}px sideways`);
  const last = dialog.locator("button:visible").last();
  if (await last.count()) {
    const b = await last.boundingBox();
    if (b && (b.y + b.height > viewport.height + 1 || b.y < 0))
      problems.push(`${where}: its last button is outside the window`);
  }
}

for (const size of sizes) {
  test(`every page and dialog lays out at ${size.name} size`, async ({
    page,
  }) => {
    test.setTimeout(240_000);
    await page.setViewportSize({ width: size.width, height: size.height });
    await signIn(page, admin);
    const problems: string[] = [];
    for (const path of pages) {
      await page.goto(`/tenants/${tenant}/${path}`);
      await expect(page.locator("main h1").first()).toBeVisible();
      // Lazy pages and their data settle before measuring.
      await page.waitForLoadState("networkidle");
      await checkPage(page, `${size.name} ${path}`, problems);
    }
    expect(problems).toEqual([]);
  });
}
