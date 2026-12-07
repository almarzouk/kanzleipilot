"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
} from "react";

/** Deutsch zuerst, Englisch als zweite Sprache für Navigation, Rahmen und Anmeldung.
 *  Fachbegriffe (DATEV, SKR03, Bescheid …) bleiben bewusst deutsch. */
export type Locale = "de" | "en";

const en: Record<string, string> = {
  Übersicht: "Overview",
  Mandanten: "Clients",
  Belege: "Documents",
  Prüfung: "Review",
  "DATEV-Export": "DATEV export",
  Fristen: "Deadlines",
  Aufgaben: "Tasks",
  Anforderungen: "Document requests",
  Bescheide: "Tax notices",
  Schreiben: "Letters",
  Nachrichten: "Messages",
  Freigaben: "Approvals",
  Assistent: "Assistant",
  Wissensbasis: "Knowledge base",
  Zeiterfassung: "Time tracking",
  Honorar: "Fees",
  "KI-Protokoll": "AI log",
  Kanzlei: "Firm",
  Arbeit: "Work",
  Buchhaltung: "Bookkeeping",
  Kommunikation: "Communication",
  Wissen: "Knowledge",
  Verwaltung: "Administration",
  Start: "Home",
  "Meine Belege": "My documents",
  "Meine Aufgaben": "My tasks",
  Datenschutz: "Privacy",
  "Mein Profil": "My profile",
  Abmelden: "Sign out",
  Benachrichtigungen: "Notifications",
  "Alle gelesen": "Mark all read",
  "Keine Benachrichtigungen": "No notifications",
  Anmelden: "Sign in",
  "E-Mail": "Email",
  Passwort: "Password",
  "Demo ansehen": "Try the demo",
  Mandantenportal: "Client portal",
  "Demo-Umgebung, keine echten Daten": "Demo environment, no real data",
  "Demo-Konten sind schreibgeschützt": "Demo accounts are read-only",
  "Menü öffnen": "Open menu",
  Sprache: "Language",
};

const Ctx = createContext<{
  locale: Locale;
  setLocale: (l: Locale) => void;
  t: (s: string) => string;
}>({
  locale: "de",
  setLocale: () => undefined,
  t: (s) => s,
});

export function I18nProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>("de");
  useEffect(() => {
    const saved = localStorage.getItem("kp_locale");
    if (saved === "en" || saved === "de") setLocaleState(saved);
  }, []);
  useEffect(() => {
    document.documentElement.lang = locale;
  }, [locale]);
  const setLocale = useCallback((l: Locale) => {
    localStorage.setItem("kp_locale", l);
    setLocaleState(l);
  }, []);
  const t = useCallback(
    (s: string) => (locale === "en" ? (en[s] ?? s) : s),
    [locale],
  );
  return (
    <Ctx.Provider value={{ locale, setLocale, t }}>{children}</Ctx.Provider>
  );
}

export const useI18n = () => useContext(Ctx);
