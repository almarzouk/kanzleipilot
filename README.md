# KanzleiPilot

**KI-Assistenz für Steuerberatungskanzleien in Deutschland.**
Mandanten laden Belege hoch, die KI liest sie aus und schlägt eine Kontierung mit Sicherheitswert vor,
ein Mensch bestätigt oder korrigiert (jede Korrektur wird zur Regel), und freigegebene Buchungen gehen als
DATEV-Buchungsstapel in die Finanzbuchhaltung. Dazu Fristen, Unterlagen-Anforderungen, Bescheidprüfung,
Mandantenkommunikation mit Freigabe, ein Wissens-Assistent mit Quellen und Honorarabrechnung.

> Portfolio-Projekt. Die Kanzlei, alle Personen, Mandanten und Belege sind frei erfunden.
> Die KI-Ausgaben sind Vorschläge zur Prüfung und keine Steuerberatung.

**Live-Demo:** https://kanzleipilot.152-239-127-121.sslip.io — Ein-Klick-Anmeldung für jede Rolle,
im Backend schreibgeschützt, jede Nacht um 03:50 Uhr (Berlin) zurückgesetzt. Zugänge: [DEMO_USERS.md](DEMO_USERS.md).

*English summary at the end.*

## Der Kernablauf

```
Beleg hochladen ─▶ Auslesen (PDF-Text, XRechnung/ZUGFeRD) ─▶ Kontierungsvorschlag mit Sicherheit
      ▲                                                              │
      │                     gelernte Regel ◀── Korrektur ◀── Prüfung durch einen Menschen
      │                                                              │
 Mandantenportal                                           Freigabe ─▶ DATEV-Export (unveränderlich, SHA-256)
```

Feste Regeln, die das Backend durchsetzt (nicht nur die Oberfläche):

- Nichts wird exportiert, was kein Mensch freigegeben hat. Ein Export ist danach unveränderlich; Korrekturen laufen über Storno und einen neuen Export.
- Sachbearbeitung sieht nur die zugeordneten Mandanten. Der Wissens-Assistent sucht nur in Dokumenten des gewählten Mandanten und in Kanzleiwissen.
- Gelernte Kontierungsregeln haben Vorrang vor dem Modell.
- Keine Nachricht und kein Schreiben erreicht einen Mandanten ohne menschliche Freigabe.
- Jeder Modellaufruf wird mit Tokens und Kosten protokolliert; ein Tagesbudget schaltet auf den lokalen Fallback um.

## Funktionen

| Modul | Was es kann |
| --- | --- |
| Belege | Upload per Portal, Kamera oder Kanzlei; Duplikaterkennung per SHA-256; Auslesen von Lieferant, Datum, Beträgen und Steuersatz; XRechnung/ZUGFeRD direkt aus dem XML |
| Prüfung | Warteschlange nach Alter oder Unsicherheit, Bestätigen, Korrigieren (SKR03/SKR04, Steuerschlüssel), Regel aus Korrektur, Ablehnen mit Grund |
| DATEV-Export | Vorschau, EXTF-Buchungsstapel als CSV im ZIP, Prüfsumme, Storno-Kette, Download-Protokoll |
| Fristen und Aufgaben | Fristvorlagen (USt-VA, ESt, Jahresabschluss, Lohn), Fälligkeiten je Mandant, Aufgaben mit Zuständigkeit |
| Anforderungen | Unterlagenlisten an Mandanten, Upload je Position im Portal, Erinnerungen |
| Bescheide | Erfassung, Abgleich mit der Erklärung Feld für Feld, Abweichungen nach Schwere, Einspruchsentwurf |
| Kommunikation | Schreiben aus Vorlagen mit KI-Entwurf, Freigabe vor Versand, Nachrichten mit Mandanten, Mandanten-Freigaben |
| Wissens-Assistent | Antworten mit Quellenangaben aus Kanzleiwissen und Mandantendokumenten, Streaming (SSE) |
| Zeiten und Honorar | Zeiterfassung je Mandant, Honorarrechnungen nach Pauschalen |
| KI-Protokoll | Jeder Modellaufruf mit Anbieter, Modell, Tokens, Kosten und Latenz; Kennzahlen zur Trefferquote |
| Datenschutz | Datenauskunft (Art. 15) als JSON, Löschung (Art. 17) mit Bestätigung, Audit-Protokoll |

**Rollen:** Berater · Sachbearbeitung · Sekretariat · Mandant (eigenes Portal). Die Rechte stehen als
Fähigkeitsmatrix in `api/internal/access` und werden bei jeder Anfrage geprüft.

## Technik

- **API:** Go 1.27, chi + huma v2 (OpenAPI 3.1 aus dem Code), pgx + sqlc, PostgreSQL 16 mit pgvector, Fehler nach RFC 9457
- **KI-Dienst:** Python 3.12, FastAPI, uv; Anbieter-Schnittstelle mit OpenAI und einem deterministischen Mock (Tests und CI laufen ohne Schlüssel)
- **Suche:** hybride Suche aus deutscher Volltextsuche (`to_tsvector('german')`) und Vektorsuche, verbunden per gewichteter Reciprocal Rank Fusion
- **Web:** Next.js 15 (App Router), React 19, TypeScript, Tailwind CSS 4, TanStack Query, Radix UI, Typen aus der OpenAPI-Datei
- **Sicherheit:** Argon2id, httpOnly-Cookies (Access + Refresh mit Rotation), Origin-Prüfung, Rate-Limits, Demo-Schreibschutz im Backend
- **Qualität:** Go-Unit- und Integrationstests gegen echtes PostgreSQL, pytest, Playwright mit axe (WCAG 2.1 AA), golangci-lint mit gosec, govulncheck, ruff, mypy, pip-audit, gitleaks
- **Betrieb:** drei Container (Distroless bzw. slim, non-root, read-only), Caddy mit HTTPS, tägliches Backup

Zahlen: 53 Tabellen, 123 Endpunkte, 46 Seiten, 4 Rollen, 140 Benutzer, 120 Mandanten, rund 1.500 Belege.

```
api/        Go-API: cmd/ (api, kpctl), internal/ (httpapi, service, domain, access, db, seed, jobs, storage)
ai/         FastAPI-Dienst: Extraktion, Klassifikation, Einbettungen, Antworten, Entwürfe, Worker
frontend/   Next.js: (staff) Kanzlei, portal/ Mandantenportal, (public) Login und Pflichtseiten; e2e/ Playwright
deploy/     Compose-Datei und Beispiel für Caddy und Backup
docs/       Architektur, Sicherheit, Datenschutz, Betrieb, OpenAPI
```

## Lokal starten

Voraussetzungen: Go 1.27, Python 3.12 mit [uv](https://docs.astral.sh/uv/), Node 24 und ein PostgreSQL 16 mit der
Erweiterung `vector`. Eine eigene Datenbank und Rolle anlegen, dann:

```bash
cp .env.example .env        # Werte eintragen, .env bleibt lokal
scripts/dev.sh all          # baut und startet API und KI-Dienst (Logs in var/log/)
```

```bash
cd api && go run ./cmd/kpctl seed --yes    # Datenbank leeren und Beispielkanzlei anlegen
```

```bash
cd frontend && npm ci && npm run dev       # http://localhost:3010
```

Ohne `OPENAI_API_KEY` (oder mit `LLM_PROVIDER=mock`) arbeitet der KI-Dienst vollständig lokal.

## Tests

```bash
cd api && go test ./...                 # mit TEST_DATABASE_URL auch die Integrationstests (Datenbank wird geleert)
cd api && golangci-lint run ./...
cd ai && uv run pytest && uv run mypy . && uv run ruff check .
cd frontend && npm run lint && npm run typecheck && npx playwright test
```

Die Integrationstests prüfen den ganzen Ablauf vom Upload bis zum Export, die Rechte jeder Rolle,
die Mandantentrennung der Suche, den Demo-Schreibschutz und die Unveränderlichkeit von Exporten.
Die Playwright-Tests melden sich in jeder Rolle an, prüfen verweigerte Bereiche, gehen den Kernablauf
im Browser durch und lassen axe über 29 Seiten laufen. Die CI ([.github/workflows/ci.yml](.github/workflows/ci.yml))
führt alles bei jedem Push aus.

## Dokumentation

- [docs/architektur.md](docs/architektur.md): Aufbau, Datenfluss, Entscheidungen
- [docs/sicherheit.md](docs/sicherheit.md): Rollenmodell, Anmeldung, Härtung, KI-Grenzen
- [docs/datenschutz.md](docs/datenschutz.md): DSGVO, GoBD, Umgang mit KI-Anbietern
- [docs/betrieb.md](docs/betrieb.md): Deployment, Backup, nächtliches Zurücksetzen
- [docs/openapi.json](docs/openapi.json): API-Beschreibung

---

## English summary

KanzleiPilot is an AI assistant for German tax advisory firms. Clients upload receipts in a portal; the AI service
extracts the data (PDF text, XRechnung/ZUGFeRD XML) and proposes a booking account with a confidence score; a human
confirms or corrects it, and every correction becomes a rule that beats the model next time. Approved bookings are
exported as an immutable DATEV batch. It also covers deadlines, document requests, tax assessment checks, client
messaging with mandatory human approval, a cited knowledge assistant with hybrid (full-text + vector) retrieval,
time tracking and fee invoices, and an audit log of every model call with cost and a daily budget.

Go (chi, huma, pgx, sqlc) + PostgreSQL/pgvector, a FastAPI service with OpenAI and a deterministic mock provider,
and a Next.js 15 / React 19 frontend. Four roles enforced by a capability matrix in the backend, German first,
WCAG 2.1 AA tested with axe, DSGVO export and erasure. The public demo is read-only and resets nightly.
All data is fictional, and nothing here is tax advice.
