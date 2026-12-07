import { defineConfig, devices } from "@playwright/test";

/**
 * End-to-End-Tests gegen laufende Dienste (lokal: `npm run dev` in api und frontend,
 * in CI: gebaute Server). Die Datenbank muss frisch mit `kpctl seed --yes` befüllt sein.
 * E2E_PASSWORD = SEED_PASSWORD der API (Passwort der nicht-Demo-Konten).
 */
export default defineConfig({
  testDir: "./e2e",
  globalSetup: "./e2e/global-setup.ts",
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  timeout: 60_000,
  expect: { timeout: 15_000 },
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: process.env.BASE_URL ?? "http://localhost:3010",
    locale: "de-DE",
    timezoneId: "Europe/Berlin",
    trace: "off",
    launchOptions: process.env.BROWSER_PATH ? { executablePath: process.env.BROWSER_PATH } : undefined,
  },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1440, height: 900 } } },
    { name: "mobile", use: { ...devices["Pixel 7"] }, grep: /@mobile/ },
  ],
});
