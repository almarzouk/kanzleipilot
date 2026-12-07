import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { stateFile, type Role } from "./helpers";

const pages: { role?: Role; paths: string[] }[] = [
  { paths: ["/", "/login", "/impressum", "/datenschutz", "/barrierefreiheit", "/ki-hinweise"] },
  { role: "berater", paths: ["/uebersicht", "/mandanten", "/belege", "/pruefung", "/export", "/fristen", "/bescheide", "/schreiben", "/assistent", "/honorar", "/ki-protokoll", "/kanzlei"] },
  { role: "sekretariat", paths: ["/aufgaben", "/anforderungen", "/nachrichten", "/zeiten"] },
  { role: "mandant", paths: ["/portal", "/portal/belege", "/portal/aufgaben", "/portal/nachrichten", "/portal/freigaben", "/portal/datenschutz", "/portal/profil"] },
];

for (const group of pages) {
  test.describe(group.role ?? "öffentlich", () => {
  if (group.role) test.use({ storageState: stateFile(group.role) });
  for (const path of group.paths) {
    test(`Barrierefreiheit ${path}${group.role ? ` (${group.role})` : ""} @mobile`, async ({ page }) => {
      await page.goto(path);
      await page.waitForLoadState("networkidle");
      await expect(page.locator("main").first()).toBeVisible();
      const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).exclude("nextjs-portal").analyze();
      const serious = result.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
      expect(serious.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).slice(0, 3).join(", ")}`)).toEqual([]);
    });
  }
  });
}
