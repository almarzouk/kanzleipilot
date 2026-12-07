import { expect, test } from "@playwright/test";
import { demoLogin, origin, type Role } from "./helpers";

const HOME: Record<Role, { path: string; heading: RegExp }> = {
  berater: { path: "/uebersicht", heading: /Guten (Morgen|Tag|Abend), Daniela/ },
  sachbearbeiter: { path: "/uebersicht", heading: /Guten (Morgen|Tag|Abend), Jonas/ },
  sekretariat: { path: "/uebersicht", heading: /Guten (Morgen|Tag|Abend), Mira/ },
  mandant: { path: "/portal", heading: /Willkommen, Tobias/ },
};

test.describe("Anmeldung je Rolle", () => {
  for (const role of Object.keys(HOME) as Role[]) {
    test(`Demo ${role} landet auf der eigenen Startseite @mobile`, async ({ page }) => {
      await page.goto("/login");
      await page.getByRole("button", { name: new RegExp(role === "berater" ? "Steuerberaterin" : role === "sachbearbeiter" ? "Sachbearbeitung" : role === "sekretariat" ? "Sekretariat" : "^Mandant") }).click();
      await expect(page).toHaveURL(new RegExp(HOME[role].path + "$"));
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(HOME[role].heading);
      await expect(page.getByText("Demo-Umgebung, keine echten Daten")).toBeVisible();
    });
  }

  test("Falsches Passwort wird abgelehnt", async ({ page }) => {
    await page.goto("/login");
    await page.getByLabel("E-Mail").fill("katrin.lindner@lindner-partner.example");
    await page.getByLabel("Passwort").fill("falsch-falsch-falsch");
    await page.getByRole("button", { name: "Anmelden" }).click();
    await expect(page.getByText(/E-Mail oder Passwort/)).toBeVisible();
  });

  test("Ohne Anmeldung führt jeder Bereich zum Login", async ({ page }) => {
    await page.goto("/belege");
    await expect(page).toHaveURL(/\/login\?weiter=%2Fbelege/);
  });
});

test.describe("Zugriffsgrenzen", () => {
  test("Mandant kommt nicht in den Kanzleibereich", async ({ page }) => {
    await demoLogin(page, "mandant");
    await page.goto("/uebersicht");
    await expect(page).toHaveURL(/\/portal$/);
    const api = await page.request.get("/api/v1/clients");
    expect(api.status()).toBe(403);
  });

  test("Kanzlei kommt nicht ins Mandantenportal", async ({ page }) => {
    await demoLogin(page, "sachbearbeiter");
    await page.goto("/portal");
    await expect(page).toHaveURL(/\/uebersicht$/);
  });

  test("Sekretariat sieht keine Prüfung und keine Buchungen", async ({ page }) => {
    await demoLogin(page, "sekretariat");
    await page.goto("/pruefung");
    await expect(page.getByText("Kein Zugriff")).toBeVisible();
    await expect(page.getByRole("link", { name: "Prüfung" })).toHaveCount(0);
    const api = await page.request.get("/api/v1/review-queue");
    expect(api.status()).toBe(403);
  });

  test("Sachbearbeitung sieht nur zugeordnete Mandanten", async ({ page }) => {
    await demoLogin(page, "berater");
    const all = await (await page.request.get("/api/v1/clients?per_page=1")).json();
    await page.context().clearCookies();
    await demoLogin(page, "sachbearbeiter");
    const mine = await (await page.request.get("/api/v1/clients?per_page=1")).json();
    expect(mine.total).toBeGreaterThan(0);
    expect(mine.total).toBeLessThan(all.total);
  });

  test("Demo-Konten sind im Backend schreibgeschützt", async ({ page }) => {
    await demoLogin(page, "berater");
    const res = await page.request.post("/api/v1/tasks", {
      data: { title: "Test", description: "", audience: "internal", priority: "normal" },
      headers: { origin: origin() },
    });
    expect(res.status()).toBe(403);
    expect((await res.json()).code).toBe("demo_read_only");
  });

  test("Fremde Herkunft wird abgewiesen", async ({ page }) => {
    const res = await page.request.post("/api/v1/auth/demo", { data: { role: "berater" }, headers: { origin: "https://evil.example" } });
    expect(res.status()).toBe(403);
  });
});
