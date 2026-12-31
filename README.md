# PactVault

Self-hosted Web-App zur Verwaltung von **Verträgen & Abonnements** — Nachfolger der
Home-Assistant-Karte [`pactpilot-card`](https://github.com/steuerlexi/pactpilot-card),
als eigenständige Docker-Anwendung ohne HA-Abhängigkeit.

> ⚠️ **Status:** In Entwicklung (Projekt-Setup & Planung). Features können sich ändern.

## Features

- 📋 Grid-Ansicht mit Vertrags-Kacheln (Logo, Name, Anbieter, Kosten, Zyklus, Fälligkeit, Status)
- 🔍 Kategorie- & Status-Filter + Freitext-Suche
- 📄 Detail-Ansicht mit Markdown-gerenderten Vertragsdetails
- ✏️ Vollständiges CRUD direkt im Browser
- 💰 Summary-Leiste: aktive/gekündigte Zähler + **Monats-Gesamtkosten** (Zyklus-normiert)
- 🔔 Fälligkeitserinnerungen via Webhook / Telegram
- 📊 Statistiken: Monatskosten, pro Kategorie, Trend
- 📥 Import/Export als CSV & JSON
- 🔐 Einzelner Login (Passwort + Session)
- 🌐 Deutsch + Englisch, Dark Mode

## Tech-Stack

Go (Single Binary) · Svelte + Vite (via `go:embed`) · SQLite · Docker.

Siehe [`AGENTS.md`](AGENTS.md) für Architektur & Entwicklung, [`docs/`](docs/) für
Requirements & Design, [`STORIES.md`](STORIES.md) für den Umsetzungsplan.

## Quickstart (Docker)

> Noch nicht funktionsfähig — wird mit Phase E (Deploy) fertig.

```bash
docker build -t pactvault .
docker run -d --name pactvault -p 8080:8080 \
  -e PACTVAULT_PASSWORD_HASH='<bcrypt-hash>' \
  -v pactvault-data:/data \
  pactvault
```

## Entwicklung

```bash
make test    # Tests (benötigt kein Docker/DB — alles über Fakes)
make run     # lokal starten
```

Details in [`AGENTS.md`](AGENTS.md).

## Lizenz

MIT