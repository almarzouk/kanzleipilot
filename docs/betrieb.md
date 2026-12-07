# Betrieb

## Zielumgebung

Ein Linux-Server mit Docker, auf dem bereits ein gemeinsamer Reverse-Proxy (Caddy) und ein PostgreSQL 16
mit pgvector im Docker-Netz `edge` laufen. KanzleiPilot bringt drei eigene Container mit und nutzt eine
eigene Datenbank-Rolle; an Proxy und Datenbank-Server ändert es nichts außer einer Site-Datei.

| Container | Image | Speicher | Aufgabe |
| --- | --- | --- | --- |
| `kanzleipilot-api` | distroless, non-root | 512 MB | API, Jobs, Demo-Reset, Dateiablage im Volume `storage` |
| `kanzleipilot-ai` | python slim, non-root | 512 MB | Extraktion, Vorschläge, Einbettungen, Antworten |
| `kanzleipilot-web` | node slim, non-root | 384 MB | Next.js (standalone) |

Alle drei laufen mit schreibgeschütztem Dateisystem, `cap_drop: ALL` und `no-new-privileges`.

## Erstinstallation

1. Datenbank und Rolle anlegen (als Superuser, siehe `deploy/init-db.sql.example`). Die Erweiterung
   `vector` wird dabei angelegt, damit die App-Rolle keine Superuser-Rechte braucht.
2. Repository nach `/opt/kanzleipilot` holen und `deploy/.env` aus `.env.example` erstellen:
   - `DATABASE_URL` auf die neue Rolle, Host ist der Postgres-Container im Netz `edge`
   - `JWT_SECRET` (`openssl rand -base64 48`), `INTERNAL_TOKEN` (`openssl rand -hex 24`)
   - `PUBLIC_ORIGIN=https://<host>`, `DEMO_MODE=true`, `DEMO_RESET_AT=03:50`
   - `SEED_PASSWORD` für die privaten Konten, `LLM_PROVIDER` und Budget
   - Datei mit `chmod 600`, nie ins Repository
3. Bauen und starten:

   ```bash
   cd /opt/kanzleipilot/deploy
   docker compose up -d --build
   docker compose exec api /usr/local/bin/kpctl seed --yes
   ```

4. `deploy/caddy-site.example` als Site-Datei des Proxys ablegen, Hostnamen eintragen, Caddy neu laden.
   `/internal/*` ist von außen gesperrt; `/api/*` geht direkt an die API (Server-Sent Events ohne Umweg),
   alles andere an das Frontend.

## Aktualisieren

```bash
cd /opt/kanzleipilot && git pull
cd deploy && docker compose up -d --build
```

Migrationen laufen beim Start der API automatisch (eingebettet, in einer Transaktion je Datei). `docker image prune` räumt alte Images auf.

## Nächtliches Zurücksetzen

Im Demo-Modus setzt der Job-Runner der API die Beispielkanzlei jeden Tag um `DEMO_RESET_AT`
(Zeitzone Europe/Berlin) neu auf. Der Lauf dauert unter einer Minute; dabei werden alle Daten der
Datenbank ersetzt. Ohne `DEMO_MODE` findet kein Zurücksetzen statt.

## Backup

Ein tägliches `pg_dump` aller Anwendungsdatenbanken des gemeinsamen Postgres, sieben Tage aufbewahrt,
Dateirechte 600. Die hochgeladenen Belege liegen im Docker-Volume `kanzleipilot_storage`; im Demo-Betrieb
entstehen sie beim Zurücksetzen neu. Für echten Betrieb gehört das Volume mit in die Sicherung.

## Überwachung

- `GET /health` der API (nur im Container-Netz) meldet den Zustand der Datenbank; der KI-Dienst hat `/health` ebenso.
- Logs: `docker compose logs -f api ai web` (strukturiert, mit Request-ID).
- Das KI-Protokoll in der Anwendung zeigt Aufrufe, Kosten und Fehlerquote.

## OpenAI im Betrieb

`LLM_PROVIDER=openai` und `OPENAI_API_KEY` nur in `deploy/.env` setzen. Zwei Deckel greifen: das
Tagesbudget der Kanzlei in der API und `LLM_DAILY_BUDGET_CENTS` im KI-Dienst. Zusätzlich gehört ein
Monatslimit in das Konto beim Anbieter. Ist ein Deckel erreicht, arbeitet der Dienst lokal weiter.
