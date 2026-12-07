import type { Metadata } from "next";
import { Prose } from "@/components/app/prose";

export const metadata: Metadata = { title: "KI-Hinweise" };

export default function KiHinweise() {
  return (
    <Prose title="Hinweise zum Einsatz von KI" updated="Dezember 2026">
      <p>
        KanzleiPilot nutzt KI-Verfahren als Assistenz. Entscheidungen trifft
        immer ein Mensch in der Kanzlei. Diese Seite beschreibt, wo KI
        eingesetzt wird und welche Grenzen gelten (Transparenz nach Art. 50
        KI-Verordnung).
      </p>
      <h2>Wo KI mitwirkt</h2>
      <ul>
        <li>
          Belegerkennung: Felder aus PDF-Text und E-Rechnungen; jedes Feld zeigt
          seine Quelle und Sicherheit.
        </li>
        <li>
          Kontierungsvorschlag: gelernte Regeln des Mandanten haben Vorrang vor
          jedem Modellvorschlag.
        </li>
        <li>
          Assistent: Antworten ausschließlich aus Kanzleiwissen und Belegen des
          gewählten Mandanten, mit Quellenangaben.
        </li>
        <li>
          Schreiben und Einsprüche: Entwürfe, die vor dem Versand freigegeben
          werden müssen; Einsprüche nur durch eine Steuerberaterin oder einen
          Steuerberater.
        </li>
      </ul>
      <h2>Kennzeichnung</h2>
      <p>
        KI-Ausgaben tragen ein violettes „KI“-Zeichen. Jede KI-Ausgabe wird mit
        Modell, Kosten und Ergebnis der menschlichen Prüfung im KI-Protokoll
        erfasst.
      </p>
      <h2>Grenzen</h2>
      <ul>
        <li>Keine Steuerberatung: Ausgaben sind Entwürfe ohne Gewähr.</li>
        <li>
          Nichts wird ohne menschliche Freigabe exportiert oder an Mandanten
          gesendet.
        </li>
        <li>
          Die Suche ist mandantengetrennt: Inhalte anderer Mandanten werden nie
          in eine Antwort einbezogen.
        </li>
        <li>
          Ein Tagesbudget begrenzt die Kosten externer Modelle; ist es erreicht,
          arbeitet das System lokal weiter.
        </li>
      </ul>
    </Prose>
  );
}
