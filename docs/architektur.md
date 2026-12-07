# Architektur

## Überblick

```
 Browser ──HTTPS──▶ Caddy ──▶ web (Next.js, :3000) ──/api/*──▶ api (Go, :8080) ──▶ PostgreSQL 16 + pgvector
                                                                  ▲   │
                                              /internal/v1 (Token) │   │ /v1/embed, /v1/answer, /v1/draft
                                                                  │   ▼
                                                               ai (FastAPI, :8090) ──▶ OpenAI (optional)
```

- **web** rendert die Oberfläche und leitet `/api/*` an die API weiter. Dadurch laufen Cookies auf einer
  einzigen Origin, und der Browser spricht nie direkt mit der API oder dem KI-Dienst.
- **api** ist die einzige Komponente mit Datenbankzugriff. Sie besitzt alle Geschäftsregeln, das
  Rollenmodell, das Audit-Protokoll und die Jobs.
- **ai** ist zustandslos. Er holt Verarbeitungsaufträge über die interne API, liest Belege aus, schlägt
  Konten vor, rechnet Einbettungen und formuliert Antworten und Entwürfe. Er sieht die Datenbank nicht.

## Go-API

| Paket | Aufgabe |
| --- | --- |
| `cmd/api` | Server mit Graceful Shutdown, Job-Runner im selben Prozess |
| `cmd/kpctl` | `migrate`, `seed --yes`, `openapi` |
| `internal/httpapi` | Routen (huma v2 auf chi), Middleware: Request-ID, Origin-Prüfung, Rate-Limit, Sitzung, Demo-Schutz |
| `internal/service` | Anwendungsfälle; jede Methode bekommt einen `access.Principal` und prüft zuerst die Fähigkeit |
| `internal/access` | Rollen und Fähigkeitsmatrix, Mandantenzugriff für Sachbearbeitung |
| `internal/domain` | reine Logik ohne I/O: DATEV-Format, Steuerschlüssel, Bescheidabgleich, Hash-Einbettung |
| `internal/db` | eingebettete Migrationen, sqlc-Abfragen, Transaktionshilfe |
| `internal/jobs` | Minutentakt: hängende Aufträge zurückstellen, Fristen markieren und erinnern, Demo-Reset |
| `internal/seed` | deterministische Beispielkanzlei, die durch die echte Verarbeitung läuft |
| `internal/storage` | Dateiablage mit Schlüsselprüfung gegen Pfad-Ausbrüche |

**Warum huma:** Die OpenAPI-Beschreibung entsteht aus den Go-Typen. Validierung (Grenzen, Enums,
Pflichtfelder) steht einmal am Typ, und das Frontend erzeugt seine Typen aus genau dieser Datei.
**Warum sqlc:** SQL bleibt lesbares SQL, die Go-Typen sind generiert und typsicher; kein ORM zwischen
Abfrage und Index.

## Verarbeitung eines Belegs

1. Upload: Prüfsumme (SHA-256) gegen Duplikate je Mandant, Datei in die Ablage, Auftrag `process` in `jobs`.
2. Der KI-Dienst holt den Auftrag mit `FOR UPDATE SKIP LOCKED` (mehrere Worker sind möglich), lädt die Datei
   und liest sie aus: XRechnung und ZUGFeRD direkt aus dem XML, sonst PDF-Text mit Mustern für Datum,
   Beträge, Steuersätze und Lieferant.
3. Kontierung: erst die gelernten Regeln der Kanzlei (Lieferant oder Stichwort → Konto), dann der
   Klassifikator, dann optional das Sprachmodell. Ergebnis ist ein Vorschlag mit Sicherheitswert und Begründung.
4. Ergebnis zurück an die API, die es in einer Transaktion speichert, die Kosten bucht und die
   Prüfwarteschlange füllt.
5. Prüfung durch einen Menschen. Eine Korrektur speichert die Buchung und legt eine Regel an.
6. Export: nur freigegebene, noch nicht exportierte Buchungen eines Zeitraums. Die Datei bekommt eine
   Prüfsumme; ein Datenbank-Trigger verhindert spätere Änderungen. Korrekturen gehen über Storno und
   einen neuen Export, der den alten ersetzt (`supersedes`).

Ein Auftrag ist nur für eine begrenzte Zeit gesperrt. Stirbt ein Worker, stellt der Job-Runner den Auftrag
zurück; nach drei Versuchen steht er auf `failed`, und der Beleg erscheint mit Hinweis in der Oberfläche.

## Wissens-Assistent

Die Suche ist hybrid:

- **Volltext:** `websearch`-ähnliche ODER-Abfrage über `to_tsvector('german', content)` mit GIN-Index.
  Deutsche Stammformen („Rechnungen“ findet „Rechnung“) tragen die meisten Treffer.
- **Vektor:** pgvector mit Kosinusabstand. Ohne OpenAI nutzt das System eine lokale Hash-Einbettung
  (`hashing-v1`), die Go und Python identisch berechnen.
- **Fusion:** gewichtete Reciprocal Rank Fusion (Volltext 1,0, Vektor 0,5, k = 60) über je einen
  vierfach größeren Kandidatenpool.

Beide Suchen filtern in SQL auf Kanzlei und gewählten Mandanten (oder Kanzleiwissen ohne Mandant).
Die Antwort kommt per Server-Sent Events, zitiert ihre Quellen mit Nummern und trägt den Hinweis, dass sie
keine Steuerberatung ist. Ohne passende Quellen sagt der Assistent das, statt zu raten.

## KI-Anbieter und Kosten

Der KI-Dienst hat eine kleine Anbieter-Schnittstelle mit zwei Umsetzungen: `MockProvider` (deterministisch,
kostenlos, für Tests, CI und als Fallback) und `OpenAIProvider`. OpenAI wird nur genutzt, wenn
`LLM_PROVIDER=openai`, ein Schlüssel gesetzt ist, die API für diese Kanzlei noch Tagesbudget meldet und der
lokale harte Deckel des Dienstes Luft hat. Jeder Aufruf landet mit Tokens, Kosten (Mikrocent) und Latenz im
KI-Protokoll.

## Frontend

- App Router mit drei Bereichen: `(public)` für Login und Pflichtseiten, `(staff)` für die Kanzlei,
  `portal/` für Mandanten. Ein `SessionGate` leitet ohne Anmeldung zum Login und bei falscher Rolle in den
  eigenen Bereich.
- Server-Zustand nur über TanStack Query; Listen halten Filter und Seite in der URL, damit Links teilbar sind.
- Typen werden aus `docs/openapi.json` erzeugt (`npm run gen:api`). Die Oberfläche blendet Aktionen nach
  Fähigkeit aus, die API prüft trotzdem jede Anfrage.
- Barrierefreiheit: semantische Struktur, sichtbarer Fokus, Kontraste nach AA, Beschriftungen an allen
  Eingaben; axe läuft in den E2E-Tests über 29 Seiten.

## Wichtige Abwägungen

- **Ein Prozess für API und Jobs** statt eigener Queue: Postgres mit `SKIP LOCKED` reicht für diese Last,
  ein Dienst weniger im Betrieb.
- **Hash-Einbettung als Standard:** schwächer als ein Modell, aber offline, kostenlos und reproduzierbar.
  Die Volltextsuche gleicht die Schwäche bei deutschen Fachbegriffen aus.
- **Kein Row-Level Security**, sondern Filter in jeder sqlc-Abfrage plus Integrationstests zur Trennung.
  Es gibt pro Installation eine Kanzlei; der Mandantenfilter ist die eigentliche Grenze und ist getestet.
