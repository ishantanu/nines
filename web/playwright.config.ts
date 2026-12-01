import { randomBytes } from "node:crypto";
import { defineConfig, devices } from "@playwright/test";

// End-to-end tests drive Chromium against the real server, started by the
// Go harness in integration/e2e with a fresh PostgreSQL database from
// TEST_DATABASE_URL. Credentials are generated per run and never stored.
const port = Number(process.env.NINES_E2E_PORT ?? 18300);
process.env.NINES_E2E_URL ??= `http://127.0.0.1:${port}`;
process.env.NINES_E2E_PASSWORD ??= randomBytes(12).toString("hex");
process.env.NINES_E2E_TOKEN ??= randomBytes(24).toString("hex");

export default defineConfig({
  testDir: "e2e",
  testMatch: "**/*.e2e.ts",
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 15_000 },
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: process.env.NINES_E2E_URL,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    // Built, then run directly: `go run` would not pass the stop signal on,
    // and the harness would never drop its database.
    command:
      "go build -o web/node_modules/.cache/nines-e2e ./integration/e2e && exec web/node_modules/.cache/nines-e2e",
    cwd: "..",
    url: `${process.env.NINES_E2E_URL}/healthz`,
    timeout: 240_000,
    reuseExistingServer: false,
    gracefulShutdown: { signal: "SIGTERM", timeout: 20_000 },
    stdout: "pipe",
    stderr: "pipe",
    env: {
      NINES_E2E_ADDR: `127.0.0.1:${port}`,
      API_TOKEN: process.env.NINES_E2E_TOKEN,
      NINES_BOOTSTRAP_PASSWORD: process.env.NINES_E2E_PASSWORD,
    },
  },
});
