import { expect, type Page } from "@playwright/test";

export const ROLES = ["berater", "sachbearbeiter", "sekretariat", "mandant"] as const;
export type Role = (typeof ROLES)[number];
export const stateFile = (role: Role) => `e2e/.auth/${role}.json`;

/** Passwort der beschreibbaren Seed-Konten (SEED_PASSWORD der API). Ohne Wert werden Schreibtests übersprungen. */
export const PASSWORD = process.env.E2E_PASSWORD ?? "";
export const OWNER = "katrin.lindner@lindner-partner.example";

export function origin() {
  return new URL(process.env.BASE_URL ?? "http://localhost:3010").origin;
}

/** Demo-Anmeldung per API; die Cookies landen im Browser-Kontext. */
export async function demoLogin(page: Page, role: Role) {
  const res = await page.request.post("/api/v1/auth/demo", { data: { role }, headers: { origin: origin() } });
  expect(res.status(), `Demo-Anmeldung ${role}`).toBe(200);
}

export async function passwordLogin(page: Page, email: string) {
  const res = await page.request.post("/api/v1/auth/login", { data: { email, password: PASSWORD }, headers: { origin: origin() } });
  expect(res.status(), `Anmeldung ${email}`).toBe(200);
}
