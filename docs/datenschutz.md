# Datenschutz und GoBD

KanzleiPilot verarbeitet Daten, die unter das Steuergeheimnis und die DSGVO fallen. Die Software setzt
dafür technische Regeln um; die rechtliche Verantwortung bleibt bei der Kanzlei. Die öffentliche Demo
enthält ausschließlich erfundene Daten.

## Betroffenenrechte

| Recht | Umsetzung |
| --- | --- |
| Auskunft (Art. 15) | Berater erzeugen je Mandant eine JSON-Datei mit Stammdaten, Kontakten, Belegen (Metadaten), Buchungen, Nachrichten, Honorarrechnungen und Freigaben. Mandanten laden ihre Daten im Portal unter „Datenschutz“ selbst herunter und können Auskunft oder Löschung beantragen. |
| Löschung (Art. 17) | Nach Eingabe des exakten Mandantennamens werden Stammdaten anonymisiert, Ansprechpartner und Assistenten-Verläufe gelöscht und Portalzugänge anonymisiert und abgemeldet. |
| Grenzen (Art. 17 Abs. 3 lit. b) | Buchungen und Belege bleiben gesperrt bis zum Ende der Aufbewahrungsfrist nach § 147 AO (einstellbar je Kanzlei, Standard 8 Jahre für Buchungsbelege nach der letzten Buchung). Das Ergebnis nennt das Datum. |
| Nachweis | Jede Auskunft, Löschung und Anfrage steht im unveränderlichen Audit-Protokoll. |

## GoBD

- **Unveränderbarkeit:** DATEV-Exporte, ihre Zeilen und das Audit-Protokoll lassen sich per Datenbank-Trigger
  nicht mehr ändern. Belege tragen eine SHA-256-Prüfsumme ab dem Upload.
- **Nachvollziehbarkeit:** Jeder Vorschlag speichert Quelle (Regel, Klassifikator, Modell), Sicherheit,
  Begründung und die Person, die ihn bestätigt oder korrigiert hat.
- **Korrekturen:** Buchungen werden storniert, nicht überschrieben; ein neuer Export ersetzt den alten
  sichtbar (`supersedes`).

## KI-Anbieter

- Standard ist der lokale Modus ohne externen Anbieter. OpenAI wird nur mit `LLM_PROVIDER=openai` und
  einem Schlüssel genutzt.
- Wer echte Mandantendaten an einen Anbieter sendet, braucht einen Auftragsverarbeitungsvertrag, eine
  Prüfung von Drittlandübermittlungen und die Einwilligung bzw. Rechtsgrundlage für Berufsgeheimnisträger
  (§ 203 StGB, § 62a StBerG). Die Software erzwingt das nicht; die Kanzlei muss es vor dem Einschalten klären.
- Jeder Aufruf wird mit Anbieter, Modell, Tokens, Kosten und einer kurzen Zusammenfassung protokolliert, nicht mit dem vollständigen Prompt.
- KI-Ausgaben sind in der Oberfläche gekennzeichnet und tragen den Hinweis „keine Steuerberatung“
  (siehe Seite „KI-Hinweise“).

## Pflichtseiten

Impressum, Datenschutzerklärung, Erklärung zur Barrierefreiheit und KI-Hinweise sind ohne Anmeldung
erreichbar. Es gibt keine Cookies außer den technisch nötigen Sitzungscookies, kein Tracking und keine
externen Schriften oder Skripte.
