import type { Metadata } from "next";
import { Prose } from "@/components/app/prose";

export const metadata: Metadata = { title: "Datenschutz" };

export default function Datenschutz() {
  return (
    <Prose title="Datenschutzerklärung" updated="Dezember 2026">
      <p>
        Diese Demo verarbeitet ausschließlich erfundene Daten. Bitte laden Sie
        keine echten Belege oder personenbezogenen Daten hoch; Demo-Konten sind
        schreibgeschützt und alle Daten werden jede Nacht vollständig
        zurückgesetzt.
      </p>
      <h2>Verantwortlicher</h2>
      <p>Verantwortlich ist der im Impressum genannte Betreiber der Demo.</p>
      <h2>Server-Protokolle</h2>
      <p>
        Beim Aufruf werden technisch notwendige Daten verarbeitet (Zeitpunkt,
        aufgerufener Pfad, Statuscode). IP-Adressen werden nur für die Abwehr
        von Missbrauch (Anmeldeversuche, Ratenbegrenzung) kurzzeitig genutzt.
        Rechtsgrundlage ist Art. 6 Abs. 1 lit. f DSGVO.
      </p>
      <h2>Cookies</h2>
      <p>
        Es werden nur zwei technisch notwendige Cookies gesetzt: ein kurzlebiges
        Sitzungs-Token und ein Erneuerungs-Token (HttpOnly, SameSite). Es gibt
        keine Analyse-, Werbe- oder Tracking-Cookies, daher ist kein
        Einwilligungsbanner nötig (§ 25 Abs. 2 TDDDG).
      </p>
      <h2>KI-Verarbeitung</h2>
      <p>
        Belegerkennung und Kontierungsvorschläge laufen standardmäßig lokal ohne
        externen Dienst. Ist ein Sprachmodell eingeschaltet, werden nur die
        erfundenen Demo-Inhalte an den Anbieter übertragen; die Kosten jeder
        Anfrage werden protokolliert und durch ein Tagesbudget begrenzt.
      </p>
      <h2>Ihre Rechte</h2>
      <ul>
        <li>
          Auskunft (Art. 15 DSGVO): im Mandantenportal unter „Datenschutz“ als
          JSON-Export.
        </li>
        <li>
          Löschung (Art. 17 DSGVO): Antrag im Portal; die Kanzlei anonymisiert,
          soweit keine gesetzliche Aufbewahrungspflicht (§ 147 AO, GoBD)
          besteht.
        </li>
        <li>
          Berichtigung, Einschränkung, Widerspruch und Beschwerde bei einer
          Aufsichtsbehörde.
        </li>
      </ul>
      <h2>Aufbewahrung</h2>
      <p>
        Buchungsrelevante Unterlagen werden bis zum Ende der gesetzlichen
        Aufbewahrungsfrist gesperrt statt gelöscht und danach entfernt.
      </p>
    </Prose>
  );
}
