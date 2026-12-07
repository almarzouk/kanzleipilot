import type { Metadata } from "next";
import { Prose } from "@/components/app/prose";

export const metadata: Metadata = { title: "Impressum" };

export default function Impressum() {
  return (
    <Prose title="Impressum" updated="Dezember 2026">
      <p>
        Diese Anwendung ist ein Portfolio-Projekt. Die dargestellte Kanzlei
        „Lindner &amp; Partner Steuerberater mbB“, alle Mitarbeitenden,
        Mandanten, Belege und Beträge sind frei erfunden. Ähnlichkeiten mit
        realen Personen oder Unternehmen sind zufällig.
      </p>
      <h2>Angaben gemäß § 5 DDG</h2>
      <p>
        Jumaa Almarzouk
        <br />
        Softwareentwicklung, Portfolio-Demo
        <br />
        Kontakt über das GitHub-Profil{" "}
        <a
          className="text-primary underline"
          href="https://github.com/almarzouk"
          rel="noopener noreferrer"
        >
          github.com/almarzouk
        </a>
      </p>
      <h2>Kein Angebot von Steuerberatung</h2>
      <p>
        KanzleiPilot erbringt keine Steuerberatung im Sinne des
        Steuerberatungsgesetzes. Inhalte, Vorschläge und Antworten der Demo,
        insbesondere KI-gestützte Ausgaben, sind Beispiele und ersetzen keine
        Beratung durch eine Steuerberaterin oder einen Steuerberater.
      </p>
      <h2>Haftung für Links</h2>
      <p>
        Für Inhalte externer Seiten sind ausschließlich deren Betreiber
        verantwortlich.
      </p>
    </Prose>
  );
}
