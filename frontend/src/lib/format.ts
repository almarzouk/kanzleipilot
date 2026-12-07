const eur = new Intl.NumberFormat("de-DE", {
  style: "currency",
  currency: "EUR",
});
const num = new Intl.NumberFormat("de-DE");
const date = new Intl.DateTimeFormat("de-DE", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  timeZone: "Europe/Berlin",
});
const dateTime = new Intl.DateTimeFormat("de-DE", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "Europe/Berlin",
});
const month = new Intl.DateTimeFormat("de-DE", {
  month: "short",
  year: "2-digit",
  timeZone: "UTC",
});

export const money = (cents: number | null | undefined) =>
  cents == null ? "–" : eur.format(cents / 100);
export const number = (n: number | null | undefined) =>
  n == null ? "–" : num.format(n);
export const percent = (v: number, digits = 0) =>
  new Intl.NumberFormat("de-DE", {
    style: "percent",
    maximumFractionDigits: digits,
  }).format(v);

function toDate(v: string | Date) {
  if (v instanceof Date) return v;
  // reines Datum (YYYY-MM-DD) als Mittag interpretieren, damit keine Zeitzonenverschiebung entsteht
  if (/^\d{4}-\d{2}-\d{2}$/.test(v)) return new Date(v + "T12:00:00Z");
  // Postgres-Text wie „2026-12-04 13:31:56.796+01“ in ISO-Form bringen
  return new Date(v.replace(" ", "T").replace(/([+-]\d{2})$/, "$1:00"));
}
export const fmtDate = (v: string | Date | null | undefined) =>
  v ? date.format(toDate(v)) : "–";
export const fmtDateTime = (v: string | Date | null | undefined) =>
  v ? dateTime.format(toDate(v)) : "–";
/** „2026-12“, „2026-12-01“ oder ISO-Zeitpunkt → „Dezember 2026“ */
export const fmtMonth = (v: string) =>
  month.format(new Date(v.slice(0, 7) + "-15T12:00:00Z"));

export function relative(v: string | Date) {
  const diff = (toDate(v).getTime() - Date.now()) / 1000;
  const rtf = new Intl.RelativeTimeFormat("de-DE", { numeric: "auto" });
  const abs = Math.abs(diff);
  if (abs < 60) return rtf.format(Math.round(diff), "second");
  if (abs < 3600) return rtf.format(Math.round(diff / 60), "minute");
  if (abs < 86400) return rtf.format(Math.round(diff / 3600), "hour");
  if (abs < 86400 * 30) return rtf.format(Math.round(diff / 86400), "day");
  return fmtDate(v);
}

/** Eingabe "12,50" → 1250 Cent */
/** „1.234,56", „1234,5" oder „12.50" → Cent; leer oder ungültig → null */
export function parseEuro(v: string): number | null {
  let t = v.replace(/\s|€/g, "");
  if (!t) return null;
  if (t.includes(",")) t = t.replace(/\./g, "").replace(",", ".");
  else if (!/^\d+\.\d{1,2}$/.test(t)) t = t.replace(/\./g, "");
  const n = Number(t);
  return Number.isFinite(n) && n >= 0 ? Math.round(n * 100) : null;
}
export const centsToInput = (c: number | null | undefined) =>
  c == null ? "" : (c / 100).toFixed(2).replace(".", ",");

export const todayIso = () => new Date().toISOString().slice(0, 10);
export const addDaysIso = (days: number) =>
  new Date(Date.now() + days * 86400_000).toISOString().slice(0, 10);
