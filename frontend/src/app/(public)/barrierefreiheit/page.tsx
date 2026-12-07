import type { Metadata } from "next";
import { Prose } from "@/components/app/prose";

export const metadata: Metadata = { title: "Barrierefreiheit" };

export default function Barrierefreiheit() {
  return (
    <Prose title="Erklärung zur Barrierefreiheit" updated="Dezember 2026">
      <p>
        KanzleiPilot orientiert sich an WCAG 2.1 Stufe AA und den Anforderungen
        des Barrierefreiheitsstärkungsgesetzes (BFSG).
      </p>
      <h2>Umgesetzt</h2>
      <ul>
        <li>
          Vollständige Bedienung per Tastatur, sichtbarer Fokus und ein Link
          „Zum Inhalt springen“.
        </li>
        <li>
          Farbkontraste von mindestens 4,5 : 1 für Text; Status wird nie nur
          über Farbe vermittelt.
        </li>
        <li>
          Formularfelder mit Beschriftung, Fehlermeldungen werden vorgelesen.
        </li>
        <li>
          Tabellen werden auf kleinen Bildschirmen als Karten dargestellt;
          Diagramme haben eine Tabellen-Alternative.
        </li>
        <li>Reduzierte Bewegung wird respektiert.</li>
        <li>Automatische Prüfungen mit axe-core laufen in der Testpipeline.</li>
      </ul>
      <h2>Bekannte Einschränkungen</h2>
      <ul>
        <li>
          Die Vorschau hochgeladener PDF-Belege hängt vom Browser ab; die
          erkannten Felder stehen zusätzlich als Text zur Verfügung.
        </li>
      </ul>
      <h2>Feedback</h2>
      <p>
        Hinweise auf Barrieren nimmt der im Impressum genannte Betreiber
        entgegen.
      </p>
    </Prose>
  );
}
