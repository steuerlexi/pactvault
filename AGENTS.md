# PactVault — Repo-Leitplanken

Eigenständige, Docker-lauffähige Web-App zur Verwaltung von Verträgen & Abonnements.
Nachfolger der HA-Lovelace-Karte `pactpilot-card` (gleiche Domäne, ohne HA-Abhängigkeit).

## Stack

| Ebene | Technologie |
|-------|-------------|
| Backend | Go (in `go.mod` gepinnt, aktuell 1.27.x) |
| Frontend | Svelte + Vite, eingebettet via `go:embed` |
| DB | SQLite (pure-Go-Treiber `modernc.org/sqlite`, kein CGO) |
| Auth | Einzelnes Passwort + Session-Cookie |
| Deploy | Docker (Multi-Stage), Images auf GHCR (`ghcr.io/steuerlexi/pactvault`), Daten im Volume |

## Architektur — Funktion vs. Konnektivität (Pflicht)

Strikt getrennt wie in `intesis_modbus`:

- **`internal/core/`** — PURE Domänenlogik. **Keine** Imports von Framework, IO, DB,
  Netzwerk oder Zeit-Paketen mit Seiteneffekten. Bekommt alles als Parameter, gibt
  Primitive/Strukturen zurück. Vollständig unit-testbar.
  - `contract.go`, `category.go`, `cost.go`, `due.go`, `reminder.go`, `stats.go`
  - `port.go` — Interfaces (Ports): `ContractRepo`, `Notifier`, `Clock`, `IDGen`
- **`internal/adapters/`** — dünne Wrapper (3–10 Zeilen pro Methode), delegieren
  Entscheidungen an `core/`:
  - `sqlite/` — Repo-Implementierung + Migration
  - `httpapi/` — Handler, Router, JSON
  - `auth/` — Passwort-Hash, Session
  - `notify/` — E-Mail/Telegram/Webhook-Sender
- **`internal/core/fakes/`** bzw. `adapters/*/fakes` — **Fake-Interfaces sind Pflicht**
  für jede externe Abhängigkeit (`FakeContractRepo`, `FakeNotifier`, `FakeClock`, `FakeIDGen`).
  Tests laufen **ohne** echte DB/Netzwerk/Uhr.

Regel: Eine Entscheidung oder Regel gehört in `core/`. Ein Adapter „entscheidet" nichts,
er übersetzt nur.

## Entwicklung (Tests-first, Story-Workflow)

- **Tests zuerst:** Vor jeder Implementierung existieren Tests (mit Fakes). `go test ./...`
  muss grün sein, bevor ein Commit passiert.
- **Eine Story = ein Branch:** `feature/<story-id>-<slug>`. Kein direkter Push auf `main`.
- **Commit-Body** enthält `symbols: … | breaks: … | affects: … | tests: …`.
- **QA-Gate** vor Merge auf `main`.
- Story-Dateien: `STORIES.md` (Index) + `docs/stories/<phase>-<id>-<slug>.md`.
- Requirements: `docs/requirements.md` (REQ-IDs). Design: `docs/design.md`.

## Befehle

```bash
make build     # Web bauen + Go-Binary (go:embed)
make test      # go test ./... (mit Fakes, keine externen Dienste)
make lint      # go vet + golangci-lint (Versionen in .tools gepinnt)
make run       # lokal starten (Dev)
make docker    # Docker-Image bauen
```

## Konfiguration (Env)

| Variable | Zweck | Default |
|----------|-------|---------|
| `PORT` | HTTP-Port | `8080` |
| `PACTVAULT_DB` | SQLite-Pfad | `./data/pactvault.db` |
| `PACTVAULT_PASSWORD` | Login-Passwort (Klartext, wird in-memory gehasht) | — |
| `PACTVAULT_PASSWORD_HASH` | bcrypt-Hash des Logins (bevorzugt) | — |
| `REMINDER_DAYS` | Vorlauf für Fälligkeitserinnerung | `3` |
| `REMINDER_CANCELLATION_DAYS` | Vorlauf für Kündigungs-Deadline-Erinnerung | `14` |
| `NOTIFY_WEBHOOK_URL` | Webhook-Notifier (optional) | — |
| `NOTIFY_TELEGRAM_*` | Telegram-Notifier (optional) | — |
| `NOTIFY_SMTP_*` | E-Mail-Notifier via SMTP (optional; HOST leer = aus) | `587`/`starttls` |

## Datenmodell (Kurzform — Details in `docs/design.md`)

Contract: `name`, `category`, `provider`, `cost`, `cycle` (monatlich/vierteljährlich/
halbjährlich/jährlich), `next_payment`, `notice_months` (Kündigungsfrist, 0 = aus),
`logo`, `url`, `details` (Markdown), `status`
(active/cancelled/pending). Kategorien sind erweiterbar.

## Nicht-Ziele (v1)

- Multi-User / Rollen
- Wiedererkennende Preis-Historie über Monate hinaus (nur Trend-Aggregation)
- Mobile Native-App (responsive Web genügt)