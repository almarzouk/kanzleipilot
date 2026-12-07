import { expect, test } from "@playwright/test";
import { OWNER, PASSWORD, passwordLogin } from "./helpers";
import { invoicePdf } from "./pdf";

// Der Kernablauf mit einem beschreibbaren Konto:
// Upload → Erkennung durch den KI-Dienst → Vorschlag → menschliche Freigabe → Export-Vorschau.
test.describe("Kernablauf", () => {
  test.skip(!PASSWORD, "E2E_PASSWORD fehlt (Passwort der Seed-Konten)");

  test("Beleg hochladen, prüfen, freigeben, exportierbar", async ({ page }) => {
    test.setTimeout(120_000);
    await passwordLogin(page, OWNER);
    const clients = await (await page.request.get("/api/v1/clients?per_page=1&sort=client_no")).json();
    const client = clients.items[0];

    await page.goto(`/mandanten/${client.id}?tab=belege`);
    const no = `E2E-${Date.now()}`;
    const today = new Date().toLocaleDateString("de-DE", { day: "2-digit", month: "2-digit", year: "numeric" });
    const pdf = invoicePdf([
      "Buerobedarf Kranz GmbH, Hauptstrasse 5, 50667 Koeln",
      "USt-IdNr. DE123456789",
      `Rechnung Nr. ${no}`,
      `Rechnungsdatum: ${today}`,
      "Leistung: Bueromaterial und Druckerpapier",
      "Nettobetrag: 100,00 EUR",
      "Umsatzsteuer 19 %: 19,00 EUR",
      "Rechnungsbetrag: 119,00 EUR",
    ]);
    await page.locator('input[type="file"]').first().setInputFiles({ name: `${no}.pdf`, mimeType: "application/pdf", buffer: pdf });
    await expect(page.getByText(/hochgeladen/)).toBeVisible();

    // Der Worker verarbeitet den Beleg asynchron; die Liste zeigt danach „Zu prüfen“ oder „Duplikat“.
    const docs = await (await page.request.get(`/api/v1/documents?client_id=${client.id}&per_page=5&q=${no}`)).json();
    const id = docs.items[0].id;
    await expect
      .poll(async () => (await (await page.request.get(`/api/v1/documents/${id}`)).json()).document.status, { timeout: 60_000 })
      .toBe("needs_review");

    await page.goto(`/belege/${id}`);
    await page.getByRole("button", { name: "Bestätigen und buchen" }).first().click();
    await expect(page.getByText("Buchung freigegeben.")).toBeVisible();

    await page.goto("/export/neu");
    await page.getByLabel("Mandant").selectOption(client.id);
    await expect(page.getByRole("button", { name: /Export erstellen/ })).toBeVisible();
  });
});
