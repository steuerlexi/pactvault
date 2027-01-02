# PactVault

Self-hosted Web-App zur Verwaltung von **Verträgen & Abonnements** — Nachfolger der
Home-Assistant-Karte [`pactpilot-card`](https://github.com/steuerlexi/pactpilot-card),
als eigenständige Docker-Anwendung ohne HA-Abhängigkeit.

> **Status:** Lauffähig — Web-App, Docker-Deploy und Android-Debug-APK verfügbar.
> Aktive Weiterentwicklung.

## Features

- 📋 Grid-Ansicht mit Vertrags-Kacheln (Logo, Name, Anbieter, Kosten, Zyklus, Fälligkeit, Status)
- 🔍 Kategorie- & Status-Filter + Freitext-Suche
- 📄 Detail-Ansicht mit Markdown-gerenderten Vertragsdetails
- ✏️ Vollständiges CRUD direkt im Browser
- 💰 Summary-Leiste: aktive/gekündigte Zähler + **Monats-Gesamtkosten** (Zyklus-normiert)
- 🔔 Fälligkeitserinnerungen via Webhook / Telegram
- 📅 **Google Kalender Integration**: Zahlungen + Kündigungs-Deadlines als Kalender-Events (Service Account, auto + manuell)
- 📎 **Dateianhänge** an Verträgen (z. B. Vertrags-PDF): hochladen, herunterladen, löschen — Dateien liegen im Daten-Volume
- 📊 Statistiken: Monatskosten, pro Kategorie, Trend
- 📥 Import/Export als CSV & JSON
- 🔐 Einzelner Login (Passwort + Session) — optional zusätzlich **OIDC-Login**
- 🎨 **Iconify-Icons** für Kategorien & Logos (inkl. Markenlogos wie Netflix, Spotify)
- 🔌 **MCP-Endpoint** (`/mcp`) für KI-Clients (OpenCode, Claude, …)
- 🔄 **Update-Check** gegen GitHub-Releases (Banner + Settings)
- 📱 **Android-APK** (Capacitor/WebView) mit Safe-Area & Server-URL-Konfiguration
- 🌐 Deutsch + Englisch, Dark Mode

## Tech-Stack

Go (Single Binary) · Svelte + Vite (via `go:embed`) · SQLite · Docker.

Siehe [`AGENTS.md`](AGENTS.md) für Architektur & Entwicklung, [`docs/`](docs/) für
Requirements & Design, [`STORIES.md`](STORIES.md) für den Umsetzungsplan.

## Quickstart (Docker)

### Mit Docker Compose (empfohlen)

```bash
git clone https://github.com/steuerlexi/pactvault.git
cd pactvault
cp .env.example .env      # danach PACTVAULT_PASSWORD (oder _HASH) setzen

docker compose pull       # Image: ghcr.io/steuerlexi/pactvault:latest (öffentlich, ohne Login)
docker compose up -d
```

Die App ist danach unter **http://localhost:8080** erreichbar. Die SQLite-Daten
liegen im benannten Volume `pactvault-data` (überlebt Updates & Neustarts).

**Updates:** `docker compose pull && docker compose up -d` — das Image wird bei
jedem Release-Tag (`v*`) automatisch von GitHub Actions gebaut und zu
GHCR gepusht (`.github/workflows/docker.yml`). Für eine pinning auf eine
bestimmte Version `PACTVAULT_IMAGE=ghcr.io/steuerlexi/pactvault:v1.5.0` in
`.env` setzen.

**Entwicklung (lokaler Build):**

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
```

### Konfiguration via `.env`

Alle Einstellungen laufen über Umgebungsvariablen. Vorlage:
[`.env.example`](.env.example) — nach `.env` kopieren (bleibt dank `.gitignore`
lokal). Komplette Referenz:

| Variable | Zweck | Default |
|----------|-------|---------|
| `PACTVAULT_PASSWORD` | Login-Passwort (Klartext) | — |
| `PACTVAULT_PASSWORD_HASH` | bcrypt-Hash des Logins (bevorzugt) | — |
| `PORT` | HTTP-Port | `8080` |
| `PACTVAULT_DB` | SQLite-Pfad | `/data/pactvault.db` (Docker) |
| `PACTVAULT_IMAGE` | Image-Quelle in `docker-compose.yml` | `ghcr.io/steuerlexi/pactvault:latest` |
| `REMINDER_DAYS` | Vorlauf für Fälligkeitserinnerung | `3` |
| `REMINDER_CANCELLATION_DAYS` | Vorlauf für Kündigungs-Deadline-Erinnerung (Vertrag mit Frist) | `14` |
| `NOTIFY_WEBHOOK_URL` | Webhook-Notifier (optional) | — |
| `NOTIFY_TELEGRAM_BOT_TOKEN` | Telegram-Bot-Token (optional) | — |
| `NOTIFY_TELEGRAM_CHAT_ID` | Telegram-Chat-ID (optional) | — |
| `NOTIFY_SMTP_HOST` | SMTP-Server für E-Mail-Notifier (optional; leer = aus) | — |
| `NOTIFY_SMTP_PORT` | SMTP-Port | `587` |
| `NOTIFY_SMTP_USER` / `NOTIFY_SMTP_PASS` | SMTP-Login (optional) | — |
| `NOTIFY_SMTP_FROM` / `NOTIFY_SMTP_TO` | Absender / Empfänger(s, kommagetrennt) — Pflicht mit HOST | — |
| `NOTIFY_SMTP_MODE` | `starttls` \| `tls` \| `off` | `starttls` |
| `PACTVAULT_MCP_TOKEN` | Statischer Token für `/mcp` (KI-Zugriff) | — |
| `PACTVAULT_OIDC_ISSUER` | OIDC: Issuer-URL des Providers | — |
| `PACTVAULT_OIDC_CLIENT_ID` | OIDC: Client-ID | — |
| `PACTVAULT_OIDC_CLIENT_SECRET` | OIDC: Client-Secret | — |
| `PACTVAULT_OIDC_REDIRECT_URI` | OIDC: Callback-URL (`…/api/auth/oidc/callback`) | — |
| `PACTVAULT_OIDC_SCOPES` | OIDC: Scopes | `openid profile email` |
| `GOOGLE_SERVICE_ACCOUNT_FILE` / `GOOGLE_SERVICE_ACCOUNT_JSON` | Google Kalender: Service-Account-Schlüssel (leer = aus) | — |
| `GOOGLE_CALENDAR_ID` | Google Kalender: Zielkalender-ID | `primary` |
| `CALENDAR_REMINDER_DAYS` | Google Kalender: Erinnerungen in Minuten (kommagetrennt) | Kalender-Defaults |
| `PACTVAULT_MAX_UPLOAD_MB` | Dateianhänge: Größen-Limit pro Datei (MB) | `25` |

👉 Schritt-für-Schritt-Anleitung: [`docs/guide/google-calendar.md`](docs/guide/google-calendar.md)

### Ohne Compose (`docker run`)

```bash
docker pull ghcr.io/steuerlexi/pactvault:latest
docker run -d --name pactvault -p 8080:8080 \
  --env-file .env \
  -v pactvault-data:/data \
  ghcr.io/steuerlexi/pactvault:latest
```

> **Troubleshooting — Volume-Rechte:** Der Container läuft als uid 1000. Wenn
> beim Speichern 500er-Fehler („… fehlgeschlagen" / „interner Fehler") auftreten,
> fehlen wahrscheinlich Schreibrechte — typische Ursachen: ein Volume von einem
> älteren Image, oder manuelle DB-Kopien mit `docker cp` (läuft als root).
> Einmalig berechtigen:
> `docker run --rm -v pactvault-data:/data alpine chown -R 1000:1000 /data`

## Dateianhänge

Verträge haben einen Abschnitt **📎 Anhänge** (im Vertrag direkt beim
Bearbeiten): Dateien hochladen, herunterladen und löschen — ideal für
Vertrags-PDFs, Angebote oder Fotos.

- **Max. 20 Anhänge** pro Vertrag, **max. 25 MB** pro Datei (adjustierbar via
  `PACTVAULT_MAX_UPLOAD_MB`). Alle Dateitypen erlaubt.
- Dateien liegen **im Daten-Volume** unter `/data/attachments/` (neben der
  SQLite-DB) — ein Volume-Backup sichert damit DB *und* Anhänge. Der
  JSON/CSV-Export enthält die Dateien **nicht** (nur die Metadaten der
  Verträge bleiben erhalten).
- Beim **Löschen eines Vertrags** werden seine Anhänge automatisch mit
  entfernt. Auf der Kachel zeigt ein 📎-Badge, wie viele Anhänge vorhanden sind.

## Entwicklung

```bash
make test    # Tests (benötigt kein Docker/DB — alles über Fakes)
make run     # lokal starten
```

Details in [`AGENTS.md`](AGENTS.md).

## Lizenz

MIT