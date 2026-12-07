# Sicherheit

## Rollen und Rechte

Die Rechte stehen als Fähigkeitsmatrix in `api/internal/access` (zum Beispiel `review.decide`,
`export.create`, `letters.approve`, `privacy.erase`). Jede Service-Methode prüft zuerst die Fähigkeit des
angemeldeten `Principal` und danach den Zugriff auf den Mandanten:

| Rolle | Darf |
| --- | --- |
| Berater | alles in der Kanzlei: Mandanten anlegen, Team und Zuordnungen, Einstellungen, Wissen, Honorar, Einsprüche, KI- und Audit-Protokoll, Datenschutz |
| Sachbearbeitung | Belege, Prüfung, Regeln, Export, Fristen, Aufgaben, Anforderungen, Bescheide, Schreiben, Nachrichten, Assistent; nur für zugeordnete Mandanten |
| Sekretariat | Mandanten lesen, Belege hochladen, Fristen, Aufgaben, Anforderungen, Schreiben, Nachrichten, Zeiten; keine Buchungen, Prüfung oder Exporte |
| Mandant | nur das eigene Portal: Belege hochladen, Anforderungen, Nachrichten, Freigaben, eigene Daten |

Die Oberfläche blendet nicht erlaubte Aktionen aus und zeigt verweigerte Seiten mit einer Erklärung. Das
ist Komfort; die Grenze ist die API. Integrations- und Playwright-Tests prüfen für jede Rolle erlaubte und
verweigerte Zugriffe, die Mandantentrennung für Sachbearbeitung und die Trennung der Suche.

## Anmeldung und Sitzungen

- Passwörter mit Argon2id (Salt je Konto, Vergleich in konstanter Zeit).
- Access-Token (15 Minuten) und Refresh-Token (14 Tage) als httpOnly-Cookies; `Secure` in Produktion,
  `SameSite=Lax` bzw. `Strict` für den Refresh-Pfad. Das Frontend sieht keine Tokens.
- Refresh-Tokens rotieren bei jeder Nutzung und gehören zu einer Familie. Wird ein bereits benutzter Token
  erneut vorgelegt, sperrt die API die ganze Familie (Diebstahlerkennung). Abmelden widerruft die Familie.
- Refresh-Tokens liegen nur als Hash in der Datenbank.
- Schreibende Anfragen brauchen eine passende `Origin` (CSRF-Schutz zusätzlich zu SameSite).
- Rate-Limit je IP für die Anmeldung und Sperre nach zu vielen Fehlversuchen je E-Mail.

## Demo-Betrieb

Mit `DEMO_MODE=true` gibt es vier öffentliche Demo-Konten, die sich nur über `POST /api/v1/auth/demo`
anmelden; sie haben kein nutzbares Passwort. Eine Middleware lässt für Demo-Sitzungen nur Anmeldung,
Abmeldung und Assistenten-Sitzungen durch; alles andere endet mit `403 demo_read_only`, auch wenn jemand die
Oberfläche umgeht. Jede Nacht um 03:50 Uhr (Berlin) setzt der Job-Runner die Daten neu auf. Private Konten
mit Passwort sind davon getrennt und haben volle Rechte.

## Interne Schnittstelle

Der KI-Dienst spricht mit der API über `/internal/v1` mit einem gemeinsamen Token (mindestens 24 Zeichen,
Vergleich in konstanter Zeit). Diese Routen sind von außen über den Reverse-Proxy nicht erreichbar, und die
Antworten sind in der Größe begrenzt.

## Dateien

- Upload-Grenze (Standard 15 MB); der Dateityp wird aus dem Inhalt bestimmt, nicht aus der Endung.
- Ablage-Schlüssel werden geprüft: keine absoluten Pfade, kein `..`, kein Verlassen des Ablageordners.
- Auslieferung mit `Content-Disposition` und `X-Content-Type-Options: nosniff`.
- Prüfsumme je Datei; Exporte und Audit-Ereignisse sind per Datenbank-Trigger unveränderlich.

## Web

Strikte Sicherheitsheader: CSP mit `default-src 'self'`, `frame-ancestors 'none'`, `object-src 'none'`,
`X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`. Schriften liegen auf dem eigenen Server,
es gibt kein Tracking und keine Drittanbieter-Skripte.

## Grenzen der KI

- Die KI entscheidet nichts endgültig. Buchungen, Schreiben und Nachrichten brauchen eine menschliche
  Freigabe; das prüft das Backend und ein eigener Integrationstest.
- Gelernte Regeln gehen dem Modell vor; jeder Vorschlag zeigt seine Quelle (Regel, Klassifikator, Modell)
  und seinen Sicherheitswert.
- Antworten des Assistenten nennen ihre Quellen und tragen den Hinweis „keine Steuerberatung“.
- Kosten: jeder Aufruf wird protokolliert, ein Tagesbudget je Kanzlei und ein harter Deckel im KI-Dienst
  schalten auf den lokalen Fallback um. Ohne Schlüssel läuft alles lokal.
- Mandantendaten gehen nur an einen KI-Anbieter, wenn die Kanzlei das einschaltet; die Demo nutzt
  ausschließlich erfundene Daten.

## Lieferkette und Prüfungen

In der CI bei jedem Push: `golangci-lint` mit gosec und bodyclose (jede Ausnahme ist begründet in
`api/.golangci.yml`), `govulncheck`, `ruff`, `mypy`, `pip-audit`, `npm audit`, ESLint, TypeScript,
Playwright mit axe und `gitleaks` über die gesamte Git-Historie. Container laufen als Nicht-Root mit
schreibgeschütztem Dateisystem, ohne Linux-Capabilities und mit `no-new-privileges`.

## Bekannte Grenzen

- Kein Row-Level Security in PostgreSQL; die Trennung liegt in jeder Abfrage und ist durch Tests abgesichert.
- `script-src 'unsafe-inline'` ist für die Hydration von Next.js nötig; Nonces wären der nächste Schritt.
- Keine Zwei-Faktor-Anmeldung in dieser Version.
