// Bildschirmfotos einzelner Seiten (lokale Prüfung).
// Aufruf: node scripts/shot.mjs <ausgabeordner> <rolle|-> <pfad> [<pfad> …]
// Rollen: berater, sachbearbeiter, sekretariat, mandant (Demo-Anmeldung).
// BROWSER_PATH zeigt auf einen Chromium-basierten Browser, falls Playwright keinen eigenen hat.
import { chromium } from "@playwright/test";
import { mkdirSync } from "node:fs";

const [out, role, ...paths] = process.argv.slice(2);
const BASE = process.env.BASE_URL ?? "http://localhost:3010";
mkdirSync(out, { recursive: true });
const browser = await chromium.launch({ executablePath: process.env.BROWSER_PATH || undefined, headless: true });
for (const [label, viewport] of [
  ["desktop", { width: 1440, height: 900 }],
  ["mobile", { width: 390, height: 844 }],
]) {
  if (process.env.ONLY && process.env.ONLY !== label) continue;
  const ctx = await browser.newContext({ viewport, deviceScaleFactor: Number(process.env.DPR ?? 1), locale: "de-DE", timezoneId: "Europe/Berlin" });
  const page = await ctx.newPage();
  page.on("pageerror", (e) => console.error("pageerror", e.message));
  page.on("console", (m) => m.type() === "error" && console.error("console", m.text()));
  if (role && role !== "-") {
    const r = await page.request.post(`${BASE}/api/v1/auth/demo`, { data: { role }, headers: { origin: BASE } });
    if (!r.ok()) throw new Error("login failed " + r.status());
  }
  for (const p of paths) {
    await page.goto(BASE + p, { waitUntil: "networkidle" });
    await page.waitForTimeout(Number(process.env.WAIT ?? 1200));
    const name = `${label}-${role ?? "-"}-${p.replace(/[/?=&]+/g, "_").replace(/^_/, "") || "root"}.png`;
    await page.screenshot({ path: `${out}/${name}`, fullPage: process.env.FULL !== "0" });
    console.log(name);
  }
  await ctx.close();
}
await browser.close();
