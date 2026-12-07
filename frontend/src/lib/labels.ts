export type Tone =
  | "neutral"
  | "info"
  | "success"
  | "warning"
  | "danger"
  | "primary"
  | "promo"
  | "ai";
type Map = Record<string, { label: string; tone: Tone }>;

export const ROLE_LABEL: Record<string, string> = {
  berater: "Steuerberater/in",
  sachbearbeiter: "Sachbearbeitung",
  sekretariat: "Sekretariat",
  mandant: "Mandant",
};

export const DOC_STATUS: Map = {
  uploaded: { label: "Hochgeladen", tone: "neutral" },
  processing: { label: "Wird gelesen", tone: "info" },
  needs_review: { label: "Zu prüfen", tone: "warning" },
  booked: { label: "Gebucht", tone: "success" },
  exported: { label: "Exportiert", tone: "primary" },
  filed: { label: "Abgelegt", tone: "neutral" },
  rejected: { label: "Abgelehnt", tone: "danger" },
  failed: { label: "Fehlgeschlagen", tone: "danger" },
  duplicate: { label: "Duplikat", tone: "neutral" },
};

export const DOC_TYPE: Record<string, string> = {
  incoming_invoice: "Eingangsrechnung",
  outgoing_invoice: "Ausgangsrechnung",
  receipt: "Kassenbeleg",
  bank_statement: "Kontoauszug",
  contract: "Vertrag",
  tax_assessment: "Steuerbescheid",
  payroll: "Lohnunterlage",
  other: "Sonstiges",
  unknown: "Unbekannt",
};

export const FIELD_LABEL: Record<string, string> = {
  supplier: "Lieferant",
  supplier_vat_id: "USt-IdNr.",
  invoice_no: "Rechnungsnummer",
  invoice_date: "Rechnungsdatum",
  due_date: "Fällig am",
  net_cents: "Netto",
  vat_cents: "Umsatzsteuer",
  gross_cents: "Brutto",
  vat_rate: "Steuersatz %",
  iban: "IBAN",
  description: "Leistung",
  buyer: "Empfänger",
  currency: "Währung",
};

export const FIELD_SOURCE: Record<string, string> = {
  xml: "E-Rechnung",
  pdf_text: "PDF-Text",
  ocr: "Texterkennung",
  llm: "KI-Modell",
  manual: "Manuell",
};

export const SUGGESTION_STATUS: Map = {
  open: { label: "Offen", tone: "warning" },
  confirmed: { label: "Bestätigt", tone: "success" },
  corrected: { label: "Korrigiert", tone: "info" },
  rejected: { label: "Abgelehnt", tone: "danger" },
  superseded: { label: "Ersetzt", tone: "neutral" },
};

export const SEVERITY: Map = {
  info: { label: "Hinweis", tone: "neutral" },
  warning: { label: "Abweichung", tone: "warning" },
  critical: { label: "Erheblich", tone: "danger" },
};

export const SUGGESTION_SOURCE: Map = {
  rule: { label: "Gelernte Regel", tone: "success" },
  model: { label: "KI-Vorschlag", tone: "ai" },
  heuristic: { label: "Standardkonto", tone: "neutral" },
};

export const CLIENT_STATUS: Map = {
  active: { label: "Aktiv", tone: "success" },
  onboarding: { label: "Aufnahme", tone: "info" },
  paused: { label: "Pausiert", tone: "warning" },
  terminated: { label: "Beendet", tone: "neutral" },
};

export const DEADLINE_STATUS: Map = {
  open: { label: "Offen", tone: "warning" },
  done: { label: "Erledigt", tone: "success" },
  missed: { label: "Versäumt", tone: "danger" },
  extended: { label: "Verlängert", tone: "info" },
};

export const TASK_STATUS: Map = {
  open: { label: "Offen", tone: "warning" },
  in_progress: { label: "In Arbeit", tone: "info" },
  done: { label: "Erledigt", tone: "success" },
  cancelled: { label: "Abgebrochen", tone: "neutral" },
};

export const PRIORITY: Map = {
  low: { label: "Niedrig", tone: "neutral" },
  normal: { label: "Normal", tone: "info" },
  high: { label: "Hoch", tone: "danger" },
};

export const REQUEST_STATUS: Map = {
  draft: { label: "Entwurf", tone: "neutral" },
  open: { label: "Offen", tone: "warning" },
  fulfilled: { label: "Vollständig", tone: "success" },
  cancelled: { label: "Zurückgezogen", tone: "neutral" },
};

export const ASSESSMENT_STATUS: Map = {
  to_check: { label: "Zu prüfen", tone: "warning" },
  ok: { label: "Korrekt", tone: "success" },
  objection_drafted: { label: "Einspruch entworfen", tone: "ai" },
  objection_sent: { label: "Einspruch eingelegt", tone: "primary" },
  closed: { label: "Abgeschlossen", tone: "neutral" },
};

export const TAX_TYPE: Record<string, string> = {
  est: "Einkommensteuer",
  kst: "Körperschaftsteuer",
  gewst: "Gewerbesteuer",
  ust: "Umsatzsteuer",
};

export const LETTER_STATUS: Map = {
  draft: { label: "Entwurf", tone: "warning" },
  approved: { label: "Freigegeben", tone: "info" },
  sent: { label: "Versendet", tone: "success" },
  discarded: { label: "Verworfen", tone: "neutral" },
};

export const LETTER_KIND: Record<string, string> = {
  objection: "Einspruch",
  document_request: "Unterlagenanforderung",
  client_letter: "Mandantenschreiben",
  reminder: "Erinnerung",
};

export const FEE_STATUS: Map = {
  draft: { label: "Entwurf", tone: "neutral" },
  issued: { label: "Offen", tone: "warning" },
  paid: { label: "Bezahlt", tone: "success" },
  cancelled: { label: "Storniert", tone: "neutral" },
};

export const APPROVAL_STATUS: Map = {
  pending: { label: "Wartet auf Mandant", tone: "warning" },
  approved: { label: "Freigegeben", tone: "success" },
  declined: { label: "Abgelehnt", tone: "danger" },
};

export const DSGVO_STATUS: Map = {
  open: { label: "Offen", tone: "warning" },
  completed: { label: "Erledigt", tone: "success" },
  rejected: { label: "Abgelehnt", tone: "neutral" },
};

export const DSGVO_KIND: Record<string, string> = {
  export: "Auskunft (Art. 15 DSGVO)",
  erasure: "Löschung (Art. 17 DSGVO)",
};

export const AI_OUTCOME: Map = {
  pending: { label: "Offen", tone: "warning" },
  accepted: { label: "Übernommen", tone: "success" },
  corrected: { label: "Korrigiert", tone: "info" },
  rejected: { label: "Verworfen", tone: "danger" },
  informational: { label: "Information", tone: "neutral" },
};

export const AI_KIND: Record<string, string> = {
  extraction: "Belegerkennung",
  booking_suggestion: "Kontierungsvorschlag",
  chat_answer: "Assistent",
  letter_draft: "Schreiben-Entwurf",
  assessment_check: "Bescheidprüfung",
  classification: "Klassifizierung",
};

export const ENGAGEMENT_KIND: Record<string, string> = {
  fibu: "Finanzbuchhaltung",
  lohn: "Lohnabrechnung",
  jahresabschluss: "Jahresabschluss",
  est: "Einkommensteuer",
  ust: "Umsatzsteuer",
  beratung: "Laufende Beratung",
};

export const ASSIGNMENT_ROLE: Record<string, string> = {
  bearbeitung: "Bearbeitung",
  vertretung: "Vertretung",
  leitung: "Mandatsleitung",
};

export const VAT_PERIOD: Record<string, string> = {
  monthly: "monatlich",
  quarterly: "vierteljährlich",
  yearly: "jährlich",
};

export const TAX_YEAR_STATUS: Map = {
  open: { label: "Offen", tone: "neutral" },
  in_progress: { label: "In Arbeit", tone: "info" },
  filed: { label: "Erklärt", tone: "primary" },
  assessed: { label: "Beschieden", tone: "success" },
  closed: { label: "Abgeschlossen", tone: "neutral" },
};

export const LEGAL_FORMS = [
  "Einzelunternehmen",
  "Freiberufler",
  "GbR",
  "GmbH",
  "UG (haftungsbeschränkt)",
  "GmbH & Co. KG",
  "OHG",
  "Privatperson",
  "e.V.",
] as const;

export const confidenceTone = (c: number): Tone =>
  c >= 0.85 ? "success" : c >= 0.6 ? "warning" : "danger";

/** Spiegel von domain.AssessmentFields (Backend), nur für das Erfassungsformular. */
export const ASSESSMENT_FIELDS: Record<
  string,
  { key: string; label: string }[]
> = {
  est: [
    { key: "einkuenfte_gewerbe", label: "Einkünfte aus Gewerbebetrieb" },
    {
      key: "einkuenfte_selbststaendig",
      label: "Einkünfte aus selbständiger Arbeit",
    },
    {
      key: "einkuenfte_nichtselbststaendig",
      label: "Einkünfte aus nichtselbständiger Arbeit",
    },
    {
      key: "einkuenfte_vermietung",
      label: "Einkünfte aus Vermietung und Verpachtung",
    },
    { key: "sonderausgaben", label: "Sonderausgaben" },
    { key: "zu_versteuerndes_einkommen", label: "Zu versteuerndes Einkommen" },
    { key: "festgesetzte_est", label: "Festgesetzte Einkommensteuer" },
    { key: "solidaritaetszuschlag", label: "Solidaritätszuschlag" },
    { key: "kirchensteuer", label: "Kirchensteuer" },
  ],
  kst: [
    { key: "einkommen", label: "Zu versteuerndes Einkommen" },
    { key: "festgesetzte_kst", label: "Festgesetzte Körperschaftsteuer" },
    { key: "solidaritaetszuschlag", label: "Solidaritätszuschlag" },
  ],
  gewst: [
    { key: "gewerbeertrag", label: "Gewerbeertrag" },
    { key: "messbetrag", label: "Steuermessbetrag" },
  ],
  ust: [
    { key: "umsaetze_19", label: "Steuerpflichtige Umsätze 19 %" },
    { key: "umsaetze_7", label: "Steuerpflichtige Umsätze 7 %" },
    { key: "vorsteuer", label: "Abziehbare Vorsteuer" },
    { key: "zahllast", label: "Umsatzsteuer-Zahllast" },
  ],
};
