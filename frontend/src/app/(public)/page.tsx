"use client";

import {
  ArrowRight,
  BookCheck,
  FileSearch,
  FileSpreadsheet,
  MessagesSquare,
  ScanLine,
  ShieldCheck,
  Sparkles,
  UserCheck,
} from "lucide-react";
import Link from "next/link";
import { DEMO_ROLES, useDemoLogin } from "@/lib/demo";

const steps = [
  {
    icon: ScanLine,
    title: "Beleg hochladen",
    text: "Der Mandant fotografiert oder lädt Rechnungen im Portal hoch. E-Rechnungen (XRechnung/ZUGFeRD) werden direkt gelesen.",
  },
  {
    icon: FileSearch,
    title: "Felder erkennen",
    text: "Lieferant, Rechnungsnummer, Beträge und USt-IdNr. werden extrahiert, jeweils mit Herkunft und Sicherheit.",
  },
  {
    icon: Sparkles,
    title: "Konto vorschlagen",
    text: "Gelernte Mandantenregeln haben Vorrang, danach folgt der Vorschlag mit Begründung und Konfidenz.",
  },
  {
    icon: UserCheck,
    title: "Prüfen und freigeben",
    text: "Die Sachbearbeitung bestätigt oder korrigiert. Aus jeder Korrektur kann eine Regel für den Mandanten werden.",
  },
  {
    icon: FileSpreadsheet,
    title: "DATEV-Export",
    text: "Nur freigegebene Buchungen gehen in den EXTF-Stapel. Exporte sind unveränderlich und mit SHA-256 gesichert.",
  },
];

const pillars = [
  {
    icon: ShieldCheck,
    title: "Mensch entscheidet",
    text: "Nichts wird ohne Freigabe exportiert oder an Mandanten verschickt. Jede KI-Ausgabe ist gekennzeichnet und protokolliert.",
  },
  {
    icon: BookCheck,
    title: "GoBD und DSGVO",
    text: "Unveränderliche Exporte, Aufbewahrungsfristen, Auskunft nach Art. 15 und Löschung nach Art. 17 DSGVO.",
  },
  {
    icon: MessagesSquare,
    title: "Antworten mit Quellen",
    text: "Der Assistent antwortet nur aus Kanzleiwissen und Mandantenbelegen, mit nummerierten Belegstellen.",
  },
];

export default function Landing() {
  const demo = useDemoLogin();
  return (
    <>
      <section className="border-b bg-gradient-to-b from-card to-background">
        <div className="mx-auto grid max-w-6xl gap-10 px-4 py-14 lg:grid-cols-[1.15fr_1fr] lg:py-20">
          <div>
            <p className="inline-flex items-center gap-2 rounded-full bg-ai-soft px-3 py-1 text-xs font-medium text-ai">
              <Sparkles className="size-3.5" aria-hidden /> KI-Assistenz mit
              menschlicher Freigabe
            </p>
            <h1 className="mt-4 text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
              Vom Beleg zur DATEV-Buchung, nachvollziehbar und geprüft.
            </h1>
            <p className="mt-4 max-w-xl text-lg text-muted-foreground">
              KanzleiPilot verbindet Mandantenportal, Belegerkennung,
              Kontierungsvorschläge, Fristen und Bescheidprüfung für
              Steuerkanzleien.
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <button
                type="button"
                onClick={() => demo.demoLogin("sachbearbeiter")}
                disabled={!!demo.busy}
                className="inline-flex items-center gap-2 rounded-xl bg-primary px-5 py-3 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-60"
              >
                {demo.busy ? "Anmeldung läuft …" : "Demo als Sachbearbeitung"}{" "}
                <ArrowRight className="size-4" aria-hidden />
              </button>
              <Link
                href="/login"
                className="inline-flex items-center gap-2 rounded-xl border bg-card px-5 py-3 text-sm font-medium hover:bg-accent"
              >
                Alle Demo-Rollen
              </Link>
            </div>
            {demo.error && (
              <p role="alert" className="mt-3 text-sm text-destructive">
                {demo.error}
              </p>
            )}
          </div>
          <div className="rounded-2xl border bg-card p-5 shadow-[var(--shadow-pop)]">
            <p className="text-sm font-medium">Beispiel aus der Prüfung</p>
            <div className="mt-4 space-y-3 text-sm">
              {[
                ["Lieferant", "Rheintank Energie GmbH"],
                ["Rechnung", "RHE-2610-1145 vom 24.10.2026"],
                ["Brutto", "119,00 €"],
              ].map(([k, v]) => (
                <div
                  key={k}
                  className="flex justify-between gap-4 border-b pb-2"
                >
                  <span className="text-muted-foreground">{k}</span>
                  <span className="font-medium">{v}</span>
                </div>
              ))}
              <div className="rounded-xl bg-ai-soft p-3">
                <p className="flex items-center gap-1.5 text-xs font-medium text-ai">
                  <Sparkles className="size-3.5" aria-hidden /> Vorschlag · 91 %
                </p>
                <p className="mt-1 font-medium">
                  4530 Laufende Kfz-Betriebskosten · BU 9
                </p>
                <p className="mt-1 text-xs text-muted-foreground">
                  Stichwörter erkannt: Diesel, Tankstelle → Laufende
                  Kfz-Betriebskosten (SKR03).
                </p>
              </div>
              <div className="flex gap-2">
                <span className="flex-1 rounded-lg bg-success-soft px-3 py-2 text-center text-xs font-medium text-success">
                  Bestätigen
                </span>
                <span className="flex-1 rounded-lg bg-secondary px-3 py-2 text-center text-xs font-medium">
                  Korrigieren + Regel
                </span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section
        className="mx-auto max-w-6xl px-4 py-14"
        aria-labelledby="ablauf"
      >
        <h2 id="ablauf" className="text-2xl font-semibold tracking-tight">
          So läuft ein Beleg durch die Kanzlei
        </h2>
        <ol className="mt-8 grid gap-4 md:grid-cols-5">
          {steps.map((s, i) => (
            <li
              key={s.title}
              className="rounded-2xl border bg-card p-4 shadow-[var(--shadow-card)]"
            >
              <span className="flex items-center gap-2 text-xs font-medium text-muted-foreground">
                <span className="grid size-6 place-items-center rounded-full bg-primary-soft text-primary tabular">
                  {i + 1}
                </span>
                <s.icon className="size-4" aria-hidden />
              </span>
              <h3 className="mt-3 font-medium">{s.title}</h3>
              <p className="mt-1 text-sm text-muted-foreground">{s.text}</p>
            </li>
          ))}
        </ol>
      </section>

      <section className="border-y bg-card">
        <div className="mx-auto grid max-w-6xl gap-6 px-4 py-14 md:grid-cols-3">
          {pillars.map((p) => (
            <div key={p.title}>
              <p.icon className="size-5 text-primary" aria-hidden />
              <h3 className="mt-3 font-medium">{p.title}</h3>
              <p className="mt-1 text-sm text-muted-foreground">{p.text}</p>
            </div>
          ))}
        </div>
      </section>

      <section
        className="mx-auto max-w-6xl px-4 py-14"
        aria-labelledby="rollen"
      >
        <h2 id="rollen" className="text-2xl font-semibold tracking-tight">
          Vier Rollen, ein System
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Jede Demo-Rolle ist schreibgeschützt; die Rechte werden im Backend
          geprüft, nicht nur in der Oberfläche.
        </p>
        <ul className="mt-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {DEMO_ROLES.map((r) => (
            <li key={r.role}>
              <button
                type="button"
                onClick={() => demo.demoLogin(r.role)}
                disabled={!!demo.busy}
                className="flex h-full w-full flex-col rounded-2xl border bg-card p-4 text-left shadow-[var(--shadow-card)] hover:border-primary/40 disabled:opacity-60"
              >
                <r.icon className="size-5 text-primary" aria-hidden />
                <span className="mt-3 font-medium">{r.label}</span>
                <span className="mt-1 text-sm text-muted-foreground">
                  {r.text}
                </span>
                <span className="mt-auto pt-3 text-sm font-medium text-primary">
                  {demo.busy === r.role ? "Anmeldung läuft …" : "Demo öffnen →"}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
