# PactVault — Design

Status: **Entwurf freigegeben** (Dialog 2026-12-31). Setzt `docs/requirements.md` um.
Architekturbildschirm: **Funktion (`core/`) vs. Konnektivität (`adapters/`)** mit
Fake-Interfaces für alle externen Abhängigkeiten.

## 1. Übersicht

PactVault ist eine eigenständige, Docker-lauffähige Web-App. Ein Go-Binary bedient
REST-API **und** die eingebettete Svelte-SPA. Daten liegen in SQLite (eine Datei im
Volume). Ein einzelner Login schützt die sensiblen Vertragsdaten.

```
┌──────────────────────────────────────────────────────────┐
│ Browser (Svelte-SPA, eingebettet via go:embed)           │
│   Grid · Detail · Formular · Stats · Import/Export       │
└───────────────┬──────────────────────────────────────────┘
                │ fetch /api/*  (Session-Cookie)
┌───────────────▼──────────────────────────────────────────┐
│ Go-Binary (cmd/pactvault)                                │
│  ┌────────────────────────────────────────────────────┐  │
│  │ internal/adapters                                  │  │
│  │  httpapi  · auth · sqlite · notify · config        │  │
│  └───────┬───────────────────────────┬────────────────┘  │
│          │ ruft Ports                │ implementiert Ports│
│  ┌───────▼───────────────────────────▼────────────────┐  │
│  │ internal/core  (PURE Logik, keine IO)              │  │
│  │  contract · category · cost · due · reminder ·     │  │
│  │  stats · validation · port.go (Interfaces)         │  │
│  └────────────────────────────────────────────────────┘  │
│  Reminder-Scheduler (Goroutine, nutzt Clock+Repo+Notifier)│
└──────────────────────────────────────────────────────────┘
                │ database/sql (modernc.org/sqlite, kein CGO)
        ┌───────▼───────┐
        │ SQLite-Datei  │  /data/pactvault.db (Volume)
        └───────────────┘
```

## 2. Paketstruktur

```
cmd/pactvault/main.go        # Wiring: Config → Repos → HTTP-Server + Scheduler
internal/
├── core/                    # PURE Domäne — KEINE IO-/Framework-Imports
│   ├── contract.go          # Contract, Cycle, Status, Validierung
│   ├── category.go          # Kategorie + Default-Set (Icon, Farbe)
│   ├── cost.go              # Monats-Normierung, Monatssumme
│   ├── due.go               # Fälligkeits-Logik (rein)
│   ├── reminder.go          # NeedsReminder (rein)
│   ├── stats.go             # Aggregation + Zahlungsprognose
│   ├── port.go              # Interfaces: ContractRepo, Notifier, Clock, SessionStore
│   └── fakes/               # FakeContractRepo, FakeNotifier, FakeClock, FakeSessionStore
├── adapters/
│   ├── config/config.go     # Env → Config-Struct
│   ├── sqlite/              # ContractRepo-Impl + Migration + SessionStore (optional)
│   ├── httpapi/             # ServeMux-Handler, JSON, Middleware (Auth)
│   ├── auth/                # bcrypt-Verify, Session-Cookie
│   └── notify/              # webhook.go, telegram.go, email.go
web/                         # Svelte + Vite Quelle → dist/ (go:embed, Phase C)
docs/                        # requirements.md, design.md, stories/
Dockerfile · Makefile · AGENTS.md · STORIES.md
```

**Regel:** `core/` importiert nur Standardbibliothek (`time`, `errors`, `fmt`,
`strings`, `context`). Kein `net/http`, keine DB, kein `os`. Adapter „entscheiden"
nichts — sie übersetzen und delegieren an `core/`.

## 3. Datenmodell & SQLite-Schema

```sql
CREATE TABLE IF NOT EXISTS contracts (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT    NOT NULL,
    category            TEXT    NOT NULL,
    provider            TEXT    NOT NULL DEFAULT '',
    cost                REAL    NOT NULL CHECK (cost > 0),
    cycle               TEXT    NOT NULL,          -- monatlich|vierteljaehrlich|halbjahrlich|jaehrlich
    next_payment         TEXT,                      -- ISO-Datum (YYYY-MM-DD) oder NULL
    logo                TEXT    NOT NULL DEFAULT '',
    url                 TEXT    NOT NULL DEFAULT '',
    details             TEXT    NOT NULL DEFAULT '',-- Markdown
    status              TEXT    NOT NULL,          -- active|cancelled|pending
    last_reminder_date  TEXT,                      -- ISO-Datum, intern (REQ-053)
    created_at          TEXT    NOT NULL,
    updated_at          TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (             -- benutzerdefiniert (REQ-011)
    name  TEXT PRIMARY KEY,
    icon  TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT ''
);
```

Go-Struct (JSON-Snake-Case für Parität zur Karte):

```go
type Contract struct {
    ID               int64      `json:"id"`
    Name             string     `json:"name"`
    Category         string     `json:"category"`
    Provider         string     `json:"provider"`
    Cost             float64    `json:"cost"`
    Cycle            Cycle      `json:"cycle"`
    NextPayment      *time.Time `json:"next_payment"`
    Logo             string     `json:"logo"`
    URL              string     `json:"url"`
    Details          string     `json:"details"`
    Status           Status     `json:"status"`
    LastReminderDate *time.Time `json:"-"`          // intern
    CreatedAt        time.Time  `json:"created_at"`
    UpdatedAt        time.Time  `json:"updated_at"`
}
```

## 4. Ports (Interfaces) — `internal/core/port.go`

```go
type Filter struct {
    Category string // leer = alle
    Status   string // leer = alle
    Query    string // Freitext über name/provider
}

type ContractRepo interface {
    List(ctx context.Context, f Filter) ([]Contract, error)
    Get(ctx context.Context, id int64) (Contract, error)
    Create(ctx context.Context, c Contract) (Contract, error) // ID wird gesetzt
    Update(ctx context.Context, c Contract) (Contract, error)
    Delete(ctx context.Context, id int64) error
    // Reminder-Idempotenz (REQ-053)
    MarkReminded(ctx context.Context, id int64, day time.Time) error
}

type CategoryRepo interface {
    List(ctx context.Context) ([]Category, error)
    Upsert(ctx context.Context, c Category) error
}

type Notifier interface {
    Notify(ctx context.Context, m Message) error
}

type Message struct {
    Contract Contract
    DueDate  time.Time
    Text     string
}

type Clock interface {
    Now() time.Time
}

type SessionStore interface {
    Create(token string, expiry time.Time) error
    Valid(token string, now time.Time) bool
    Delete(token string)
}
```

## 5. Pure Core-Funktionen (Beispiele)

```go
// cost.go
func MonthlyCost(c Contract) float64 {
    switch c.Cycle {
    case CycleQuarterly: return c.Cost / 3
    case CycleHalfYearly: return c.Cost / 6
    case CycleYearly:     return c.Cost / 12
    default:              return c.Cost // monatlich
    }
}
func MonthlyTotal(contracts []Contract) float64 { /* nur StatusActive summieren */ }

// due.go
func DueWithin(c Contract, now time.Time, days int) bool {
    if c.NextPayment == nil { return false }
    d := dateDiffDays(trunc(now), trunc(*c.NextPayment))
    return d >= 0 && d <= days
}

// reminder.go
func NeedsReminder(c Contract, now time.Time, days int) bool {
    return c.Status == StatusActive && DueWithin(c, now, days) && !remindedToday(c, now)
}

// stats.go
func CategoryBreakdown(contracts []Contract) map[string]float64 { /* normiert, aktiv */ }
func PaymentForecast(contracts []Contract, now time.Time, months int) []MonthBucket { /* REQ-062 */ }
```

Alle oben sind **deterministisch und ohne IO testbar** (Zeit kommt als Parameter).

## 6. API-Spezifikation (REST, JSON)

Base: `/api`. Auth excepted: `/healthz`, `POST /api/auth/login`.

| Methode | Pfad | Zweck |
|---------|------|-------|
| GET | `/healthz` | Health (ohne Auth) |
| POST | `/api/auth/login` | `{password}` → setzt Session-Cookie |
| POST | `/api/auth/logout` | Session entfernen |
| GET | `/api/contracts?category=&status=&q=` | Liste (gefiltert) |
| POST | `/api/contracts` | Anlegen → 201 + Contract |
| GET | `/api/contracts/{id}` | Einzel |
| PUT | `/api/contracts/{id}` | Aktualisieren |
| DELETE | `/api/contracts/{id}` | Löschen → 204 |
| GET | `/api/categories` | Kategorien (Default + custom) |
| POST | `/api/categories` | Custom-Kategorie anlegen |
| GET | `/api/stats` | `{monthly_total, by_category[], forecast[]}` |
| GET | `/api/export?format=json\|csv` | Export |
| POST | `/api/import?format=json\|csv` | Import → `{imported, errors[]}` |

**Fehlerformat:** `{ "error": "<meldung>" }` mit passendem HTTP-Status
(400 Validierung, 401 nicht auth, 404 nicht gefunden, 500_server).

**Go-Routing:** Standard-`http.ServeMux` (Go ≥1.22) mit Method-Patterns und
`{id}`-Wildcards — **keine** externe Router-Dependency.

## 7. Auth-Design

- Passwort liegt als **bcrypt-Hash** in Env `PACTVAULT_PASSWORD_HASH` (REQ-040).
  Kein Hash gesetzt → Server startet im „Setup-Modus": nur `/healthz` + ein
  Setup-Endpoint zum Setzen des ersten Passworts (schreibt in DB/Env-Hinweis).
- Login: `bcrypt.CompareHashAndPassword`. Bei Erfolg: zufälliges Token
  (32 Bytes), in `SessionStore` (In-Memory, Interface → fakebar) mit Expiry
  (z. B. 30 Tage) eingetragen, als Cookie `pactvault_session`
  (`httpOnly`, `Secure`, `SameSite=Lax`) gesetzt.
- Middleware prüft Cookie gegen `SessionStore.Valid` für alle geschützten Routen.
- Session ist flüchtig (In-Memory): Neustart → erneuter Login. Bewusst für v1.

## 8. Reminder-Design

- Ein Goroutine in `main` mit Ticker (z. B. stündlich) oder einmal täglich zur
  Konfigurationszeit. Nutzt `Clock` (fakebar), `ContractRepo.List`, `core.NeedsReminder`.
- Für jeden fälligen Contract: `Notifier.Notify` + `repo.MarkReminded(id, today)`.
- `Notifier` ist eine **Kette** aus konfigurierten Sendern (Webhook, Telegram,
  E-Mail). Nicht konfigurierte Sender werden weggelassen; ein Sender-Fehler
  blockiert die anderen nicht (Log, weiter).
- Webhook: POST JSON `{contract, due_date, text}` an `NOTIFY_WEBHOOK_URL`.
- Telegram: Bot-API `sendMessage` mit `NOTIFY_TELEGRAM_BOT_TOKEN` +
  `NOTIFY_TELEGRAM_CHAT_ID`.
- E-Mail (K-01): SMTP via `NOTIFY_SMTP_*` — siehe §19.

## 9. Statistik-Design

- `GET /api/stats` liefert:
  - `monthly_total`: `core.MonthlyTotal(aktive)`
  - `by_category`: `core.CategoryBreakdown` → `[{category, monthly, color, icon}]`
  - `forecast`: `core.PaymentForecast(aktive, now, 6)` → `[{month, total, items[]}]`
    (REQ-062: Zahlungsprognose statt echter Vergangenheits-Trend, da keine
    Preis-Historie gespeichert wird).

## 10. Import/Export-Design

- **Export JSON:** Array aller Contracts (ohne interne Felder).
- **Export CSV:** Spalten = öffentliche Felder; Header-Zeile.
- **Import:** Parst Zeile für Zeile, validiert über `core.Validate`. Gültige
  Zeilen werden angelegt, ungültige mit `{row, error}` gesammelt. Antwort
  `{imported: n, errors: [...]}`. Kein Rollback bei Einzelfehlern (REQ-071).

## 11. Frontend-Design (Phase C)

- **Svelte 5 + Vite**, Build nach `web/dist`, eingebettet via
  `//go:embed all:web/dist` + SPA-Fallback auf `index.html` für Non-API-Routen.
- Routing: einfacher Client-Router (Grid / Detail / Stats / Settings).
- **i18n:** zwei Text-Maps (`de`, `en`), Sprache in `localStorage`.
- **Dark Mode:** CSS-Variablen, `prefers-color-scheme` + manueller Toggle.
- **Markdown:** `details` wird im Frontend mit `marked` gerendert (Backend speichert
  nur den Rohtext — keine Backend-Markdown-Dependency).
- **Icons:** gebündeltes MDI-Set (z. B. `@mdi/js`) + freie Bild-URLs (REQ-Logo).
- **API-Client:** dünner `fetch`-Wrapper mit Cookie-Credentials + Fehler-Handling.

## 12. Deployment (Phase E)

Multi-Stage-`Dockerfile`:

```dockerfile
# Stage 1: Frontend
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build          # → /web/dist

# Stage 2: Go-Build (embedet /web/dist)
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist ./web/dist
ENV CGO_ENABLED=0
RUN go build -o /out/pactvault ./cmd/pactvault

# Stage 3: Final (statisch, kein CGO → scratch-tauglich)
FROM alpine:3.20
RUN adduser -D -u 10001 app
COPY --from=build /out/pactvault /usr/local/bin/pactvault
USER app
ENV PORT=8080 PACTVAULT_DB=/data/pactvault.db
EXPOSE 8080
VOLUME /data
ENTRYPOINT ["pactvault"]
```

`docker-compose.yml` (optional — **compose ist auf diesem Host nicht installiert**,
reiner `docker build/run`-Pfad wird dokumentiert):

```yaml
services:
  pactvault:
    build: .
    ports: ["8080:8080"]
    environment:
      PACTVAULT_PASSWORD_HASH: "${PACTVAULT_PASSWORD_HASH}"
      REMINDER_DAYS: "3"
    volumes: ["pactvault-data:/data"]
volumes:
  pactvault-data:
```

## 13. Testing-Strategie

- **Unit-Tests (Core):** pure Funktionen gegen Fakes/Parameter — `MonthlyCost`,
  `MonthlyTotal`, `DueWithin`, `NeedsReminder`, `CategoryBreakdown`,
  `PaymentForecast`, `Validate`. Keine DB, kein Netz, keine echte Uhr.
- **Adapter-Tests:** `sqlite`-Repo gegen **temporäre In-Memory/Temp-DB**
  (`modernc.org/sqlite` kann `:memory:`); `httpapi`-Handler gegen `httptest`
  mit `FakeContractRepo`/`FakeSessionStore`; `auth` gegen Fake-Store;
  `notify` gegen `httptest.Server` (Webhook) bzw. gemockte Telegram-Antwort;
  E-Mail-Notifier gegen `FakeMailer` (kein echter SMTP-Server, REQ-104).
- **Scheduler-Test:** mit `FakeClock` + `FakeContractRepo` + `FakeNotifier` —
  prüft, dass nur fällige Contracts benachrichtigt werden und Idempotenz greift.
- **Frontend:** Vite-Unit-Tests (Vitest) für Kern-Logik (i18n, Formatierung);
  E2E optional später (Playwright).

## 14. Abhängigkeiten (bewusst minimal)

| Dependency | Zweck | CGO |
|------------|-------|-----|
| `modernc.org/sqlite` | SQLite-Treiber (pure Go) | nein |
| `golang.org/x/crypto/bcrypt` | Passwort-Hash | nein |
| Standard-`net/http` (ServeMux) | Routing | — |
| Frontend: `svelte`, `vite`, `marked`, `@mdi/js` | UI | — |

Kein Web-Framework, kein ORM, kein externer Router — hält das Image klein und
die Codebasis überschaubar.

## 15. Bewusste Entscheidungen / Trade-offs

- **Integer-IDs** (AUTOINCREMENT) statt UUIDs — einfacher, für Single-User ok.
- **In-Memory-Sessions** — Neustart logged aus; bewusst für v1 (REQ-041).
- **Zahlungsprognose statt Vergangenheits-Trend** — keine Preis-Historie vorhanden.
- **Markdown im Frontend** — Backend bleibt dependency-frei.
- **`modernc.org/sqlite` (kein CGO)** — ermöglicht statisches Binary + scratch-Image.
## 16. Attribut-Design (Phase I, REQ-093…REQ-098)

### Datenmodell (core)

```go
type AttributeType string
const (
    AttrTypeText   AttributeType = "text"
    AttrTypeNumber AttributeType = "number"
    AttrTypeDate   AttributeType = "date"
)

type Attribute struct {
    Key   string        `json:"key"`
    Type  AttributeType `json:"type"`
    Value string        `json:"value"`
}

type Contract struct {
    // … bestehende Felder …
    Attributes []Attribute `json:"attributes"`
}
```

Geordnete Liste (`[]Attribute` statt Map) → stable Reihenfolge in UI/JSON.
Neue Validierungsfehler in `Validate()`: `ErrAttrTooMany`, `ErrAttrKeyRequired`,
`ErrAttrKeyTooLong`, `ErrAttrValueRequired`, `ErrAttrValueTooLong`,
`ErrAttrInvalidType`, `ErrAttrInvalidNumber`, `ErrAttrInvalidDate`,
`ErrAttrDuplicateKey`.

### Duplikat-Erkennung (pure, REQ-095)

```go
type AttributeMatch struct {
    Attribute Attribute  // das gemeinsame Attribut (aus dem Ziel-Vertrag)
    Contracts []Contract // andere aktive Verträge mit gleichem Attribut
}

func FindDuplicateAttributes(target Contract, all []Contract) []AttributeMatch
```

Regeln: nur `target.Status == active`; Kandidaten nur `active`; Schlüssel
case-insensitiv normalisiert (Trim + Lower); Wert-Vergleich typsensitiv:
text → Trim + Lower, number → `ParseFloat` + Gleichheit, date → exakt
(`YYYY-MM-DD`); Ziel-Vertrag selbst ausgeschlossen; ein Treffer-Contract
erscheint nur einmal pro Match-Eintrag.

### Persistenz (SQLite)

Neue Spalte `attributes TEXT NOT NULL DEFAULT '[]'` (JSON-Array). Migration
idempotent über `PRAGMA table_info(contracts)`-Check + `ALTER TABLE … ADD
COLUMN` (REQ-098). Repo serialisiert/deserialisiert JSON in Create/Update/Scan.

### API

- `POST/PUT /api/contracts[/{id}]`: Payload-Feld `attributes` (optional, default `[]`).
- `GET /api/contracts/{id}`: enthält `attributes`.
- Neu: `GET /api/contracts/{id}/duplicates` → `{"matches":[{"attribute":…,"contracts":[…]}]}`.
  Dünner Handler: lädt Contract + alle Verträge, delegiert an
  `core.FindDuplicateAttributes` (REQ-090).
- Import/Export: JSON roundtrippt `attributes` automatisch (Struktur-Tag);
  CSV unverändert (REQ-097).

### Frontend (I-02)

- **Formular:** Attribut-Zeilen `[Typ] [Schlüssel (datalist)] [Wert (typ-gerecht)] [×]`
  + „Attribut hinzufügen". Datalist = bereits bekannte Schlüssel aus
  `api.listContracts()` (case-insensitiv dedupliziert).
- **Detail:** Attribut-Tabelle unter den Metadaten + Sektion „Möglicher
  doppelter Schutz" mit Links auf Treffer-Verträge (Daten vom
  `/duplicates`-Endpoint).

### Fakes & Tests

`FakeContractRepo` unverändert (Struktur-Throughput). Core-Tests pur ohne IO;
SQLite-Tests auf `t.TempDir` (wie bestehend); httpapi-Tests wie bestehend.

## 17. APK-Update-Download (Phase F-04, REQ-099…REQ-100)

Erweiterung des Update-Checks (F-03, Story F-01…F-03): statt nur die
Release-**Seite** zu öffnen, kann die App jetzt direkt das **APK** aus dem
neuesten GitHub-Release herunter laden.

### Asset-Erkennung (pure)

`web/src/lib/update.js` → `pickApkAsset(assets)`: filtert die GitHub-Asset-Liste
auf Einträge mit `name`-Endung `.apk` (case-insensitiv) und
`browser_download_url`; bei mehreren wird ein Name mit „PactVault" bevorzugt,
sonst das erste. Liefert `{ name, url }` oder `null`.

### Datenfluss

`fetchLatestRelease()` liest `data.assets` und hängt `apkName`/`apkUrl` an das
Ergebnis; `buildResult()` reicht sie durch. `checkForUpdate()` (Cache +
`hasUpdate`) bleibt unverändert.

### Öffnen

`openExternal(url)` (vorher `openRelease`): Android → `@capacitor/browser`
(System-Browser lädt das APK herunter), Web → neuer Tab. `openRelease` bleibt
als Kompatibilitäts-Alias bestehen.

### UI

- **Banner (`App.svelte`):** bei `apkUrl` zusätzlich „📥 APK laden" (→ `apkUrl`)
  + „Release-Notes" (→ Release-Seite); sonst wie bisher „Herunterladen".
- **Einstellungen (`Settings.svelte`):** im „verfügbar"-Zustand „📥 APK
  herunterladen" (→ `apkUrl`) + „Release-Notes".

### Tests

`web/src/lib/update.test.js` (Node-Built-in-Runner, `npm test`): `pickApkAsset`
(Auswahl/Präferenz/Fallback/keine-URL), `fetchLatestRelease` (Asset-Extraktion
+ Fehler→null, `fetch` gestubbt), `compareVersions` (Regression). Keine neuen
Deps, kein externer Netzwerkservice.

## 18. Vertrag-UX (Phase J-01, REQ-101…REQ-102)

### Direkt editierbar öffnen

`/contract/{id}` rendert `ContractForm` (nicht mehr die frühere read-only
`Detail.svelte`, die gelöscht wurde). Die Kachel navigiert unverändert auf
`/contract/{id}` — nur das Ziel ändert sich. Alt-Link `/contract/{id}/edit`
bleibt als Alias erhalten. Nach dem Speichern bleibt der Nutzer im View
(„✓ Gespeichert"-Feedback) statt zu navigieren.

`ContractForm` lädt seine Daten als **`$effect`** (statt `onMount`): Svelte 5
reused die Component-Instanz bei ID-Wechsel ohne Remount (Duplikat-Link von
Vertrag A → B, Speichern → neuer Vertrag); nur `onMount` ließe alte Daten
hängen. Duplikat-Hinweis (I-02) und Attribut-Editor zieht der Form mit.

### Markdown-Editor

- `web/src/lib/markdown-tools.js` — **pure** Transformationen
  (`wrapSelection`, `prefixLines`, `insertLink`), keine DOM-Abhängigkeit →
  `node --test`-unit-testbar (9 Tests).
- `web/src/lib/components/MarkdownEditor.svelte` — Textarea + Toolbar +
  Live-Vorschau via `marked` (bereits vorhandene Dependency, keine neuen
  Deps). Value als `$bindable()`-Prop. Auf ≥700px Side-by-Side, sonst
  gestapelt (Android).
- Toolbar-Transformationen setzen die Selection nach dem Svelte-Update via
  `requestAnimationFrame` zurück.

### Duplikat-Links

Hash-Links (`#/contract/{id}`) — der Hash-Router (design §11) löst sie auf;
beim Hash-Wechsel läuft der `$effect`-Reload von `ContractForm` erneut.

## 19. E-Mail-Notifier (Phase K-01, REQ-054, REQ-103…REQ-104)

Dritter Notifier-Kanal neben Webhook und Telegram — gleiche Message, neues
Transport-Backend. **Core bleibt unverändert** (`Notifier`-Port und `Message`
passen schon); der Scheduler hängt den E-Mail-Notifier einfach an die Kette.

### Schichten (Funktion vs. Konnektivität)

- **`notify.Mailer`** (Port im Adapter, REQ-104): `SendMail(from, to, subject,
  body) error` — externe Abhängigkeit SMTP ist hinter einem Interface gekapselt.
- **`notify.FakeMailer`** (`fakes.go`): recordt alle Aufrufe in-memory
  (`Calls []SentMail`), optionale `Err`-Injection — Tests ohne echten Server.
- **`notify.EmailNotifier`** implements `core.Notifier`: dünner Adapter —
  baut Betreff/Body (pure Funktion `buildEmailMessage`) und delegiert an den
  injizierten `Mailer`.
- **`notify.SMTPMailer`** implements `Mailer`: echter Transport via Stdlib
  `net/smtp` + `crypto/tls` (keine neuen Deps). Modi: `off` (Klartext-Dial,
  z. B. lokaler Relay), `starttls` (Upgrade auf 587, Default), `tls`
  (implizites TLS via `tls.Dial`, 465). Auth via `smtp.PlainAuth`, wenn
  `NOTIFY_SMTP_USER` gesetzt. MIME-Header werden per `mime.BEncoding` codiert
  (RFC 2047 — Umlaute sicher); Body `text/plain; charset=utf-8`.

### Betreff/Body (pure, unit-testbar)

`buildEmailMessage(m core.Message) (subject, body string)`:

- Betreff: `PactVault: <Contract.Name> - fällig am <TT.MM.JJJJ>` — nur
  ASCII bleibt uncodiert, Umlaute/Bindestriche werden MIME-codiert.
- Body: `m.Text` — identisch zum Telegram-/Webhook-Text (buildMessage im
  Scheduler), keine Doppel-Wahrheit.

### Config (REQ-103)

Sieben neue Felder in `config.Config` (`NotifySMTPHost/Port/User/Pass/From/To/Mode`).
`Load()` validiert: Port ∈ [1, 65535] (Default 587), Mode ∈ {off, starttls,
tls} (Default starttls) — ungültige Werte sind Startfehler (Muster:
`REMINDER_DAYS`). Bei gesetzttem HOST sind FROM und TO Pflicht.
`Config.SMTPRecipients()` zerlegt `NOTIFY_SMTP_TO` (kommagetrennt, Trim,
leere Einträge raus).

### Wiring

`cmd/pactvault/main.go`: `if cfg.NotifySMTPHost != ""` →
`notify.NewEmailNotifier(notify.NewSMTPMailer(...), cfg.NotifySMTPFrom,
cfg.SMTPRecipients())` an die Notifier-Kette — gleiches Muster wie
Telegram/Webhook. Ohne HOST: Notifier existiert nicht (kein Fehler,
REQ-051-Muster).

### Tests (REQ-104, Fake-basiert)

- `buildEmailMessage`: Betreff-Format (ASCII uncodiert, Umlaut codiert +
  Decodiert-Gegenprobe), Body = `m.Text`.
- `EmailNotifier.Notify` gegen `FakeMailer`: from/to/subject/body recordiert;
  `Err`-Propagation.
- `buildMIME`: Header + Body + Date aus Parameter (pure).
- `config`: Defaults (587/starttls), ungültiger Port/Mode → Fehler, HOST ohne
  FROM/TO → Fehler, `SMTPRecipients`-Parsing.
- **Kein echter SMTP-Server** in Tests; der Live-Pfad wird bei der
  Inbetriebnahme mit dem eigenen Server verifiziert.

## 20. Kündigungsfrist (Phase L-01, REQ-105…REQ-107)

**Ziel:** Verträge mit automatischer Verlängerung sollen an die Kündigungs-
Deadline erinnert werden — nicht nur an die Zahlung.

### Modell (REQ-105)

`Contract.NoticeMonths int` (JSON `notice_months`): `0` = nicht gesetzt,
sonst `1–24` (`core.Validate` → `ErrNoticeMonthsRange`). Annahme:
`next_payment` ist der nächste Verlängerungstermin; die Deadline wird aus
ihm abgeleitet und ist damit automatisch neu berechnet, wenn sich
`next_payment` ändert.

### Pure Core-Logik (`core/cancellation.go`, REQ-106/107)

- `CancellationDeadline(c Contract) (time.Time, bool)` —
  `next_payment.AddDate(0, -NoticeMonths, 0)`; `ok=false` wenn
  `NextPayment == nil` oder `NoticeMonths <= 0`. Monats-Subtraktion mit
  Overflow-Normalisierung (wie Go's `AddDate`: 31.03. − 1 Monat → 28./29.02.
  + Übertrag, kein Clamping) — das Frontend repliziert dieselbe Regel.
- `CancellationDueWithin(c, now, days)` — wie `DueWithin`:
  `0 ≤ deadline − now ≤ days` (heute inklusive).
- `NeedsCancellationReminder(c, now, days)` — aktiv + Due + heute für die
  **Kündigung** noch nicht erinnert. Eigene Idempotenz über
  `LastCancellationReminderDate` (unabhängig von `LastReminderDate`): ein
  Vertrag kann am selben Tag Zahlungs- und Kündigungs-Erinnerung bekommen.

### Scheduler + Meldung

`NewScheduler(repo, notifiers, clock, days, cancelDays)` — pro Vertrag zwei
unabhängige Checks: Zahlung (`MarkReminded`) und Kündigung
(`MarkCancellationReminded`). Meldungstext:

> PactVault: \<Name\> (\<Kategorie\>) — Kündigungsfrist endet am
> \<TT.MM.JJJJ\> (\<Kosten\>/\<Zyklus\>) — noch \<n\> Tage

`Message.DueDate` = Deadline (der E-Mail-Betreff „fällig am \<deadline\>"
liest sich für eine Deadline sinngemäß; keine Notifier-Änderung nötig).

### Config + Persistenz + API

- `REMINDER_CANCELLATION_DAYS` (Default `14`; Parse-/Wertefehler → Startfehler,
  Muster `REMINDER_DAYS`).
- Migration (idempotent, PRAGMA/ALTER-Muster wie `attributes`):
  `notice_months INTEGER NOT NULL DEFAULT 0`,
  `last_cancellation_reminder_date TEXT`.
- Port: `MarkCancellationReminded(ctx, id, day)` (+ `FakeContractRepo`).
- `contractRequest` bekommt `notice_months`; `isValidationError` kennt
  `ErrNoticeMonthsRange` → 400.
- JSON-Export/-Import enthalten `notice_months` automatisch (serialisieren
  `core.Contract` direkt); CSV bleibt unverändert (wie bei Attributen).
- MCP unverändert (serialisiert `Contract`).

### Frontend (REQ-106)

- Formular: Zahlenfeld „Kündigungsfrist (Monate)" (leer/0 = keine, 1–24) mit
  Live-Vorschau „kündbar bis: TT.MM.JJJJ" (pure JS-Funktion, gleiche
  Overflow-Regel wie Go).
- Kachel: Zeile „kündbar bis: \<datum\>" nur wenn Deadline und
  `next_payment` gesetzt.

### Tests (Fake-basiert, REQ-092)

- `core`: Deadline-Berechnung (unset/gesetzt, Monatsgrenzen/Overflow),
  `CancellationDueWithin`, `NeedsCancellationReminder`-Unabhängigkeit von
  `LastReminderDate`.
- `config`: Default 14, Env, ungültig → Fehler.
- `sqlite`: Roundtrip, Legacy-Migration (Spalten fehlen → ALTER),
  `MarkCancellationReminded`.
- `httpapi`: `notice_months` 25/−1 → 400; gültig → 201/200.

## 21. Globaler Duplikat-Report (Phase L-02, REQ-108…REQ-109)

**Ziel:** Der bisherige Duplikat-Hinweis gilt pro Vertrag (REQ-095, im
Editier-View). Der globale Report zeigt überschaubar: *welche Attribute
werden von welchen aktiven Verträgen geteilt* — z. B. „Versicherungsschutz:
Haftpflicht" bei drei Verträgen.

### Pure Core-Logik (`core/duplicate_report.go`, REQ-108)

`FindDuplicateGroups(all []Contract) []AttributeMatch` — gruppiert nach
normalisiertem Attribut:

- **Nur aktive Contracts** (wie REQ-095).
- **Normalisierung:** Schlüssel case-insensitiv (getrimmt); Wert
  typsensitiv — text case-insensitiv (getrimmt), number als Zahl
  (`FormatFloat`, also „10" = „10.0"), datum exakt (getrimmt). Typ muss
  übereinstimmen. Ungültige Attribute (leer/ungeparst) werden übersprungen.
- **Gruppenschlüssel:** (normalisierter Key, Typ, normalisierter Wert).
  Ein Contract zählt pro Gruppe nur einmal; erscheint in mehreren Gruppen,
  wenn er mehrere geteilte Attribute hat.
- **Gruppen mit < 2 Contracts entfallen.**
- **Deterministische Reihenfolge:** Gruppen nach Key (case-insensitiv) →
  Typ → normalisiertem Wert; Contracts innerhalb einer Gruppe nach ID.
- **Repräsentation:** `AttributeMatch.Attribute` = Attribut der ersten
  Begegnung (Original-Wert für die Anzeige), `Contracts` = Mitglieder.

### API

`GET /api/duplicates` (Auth wie alle `/api/*`): Handler ist dünn —
`List(Filter{})` → `FindDuplicateGroups` → `{"groups": [...]}` (Muster:
`{"matches": [...]}` des Pro-Vertrag-Endpoints).

### Frontend (REQ-109)

- `api.duplicateGroups()` in `api.js`.
- View `Duplicates.svelte` (Muster `Stats.svelte`): pro Gruppe Attribut-
  Header (Schlüssel: Wert, Typ-Badge) + Contract-Liste (Name, Anbieter,
  Kosten) mit Link `#/contract/{id}`; leerer Zustand „Keine Duplikate
  gefunden 🎉".
- Nav-Punkt „Duplikate" in `App.svelte` + Route `/duplicates`.

### Tests (Fake-basiert, REQ-092)

- `core`: Gruppierung (2er-Gruppe), <2-Ausschluss, Key-Case-Insensitivität,
  Number-Normalisierung („10" = „10.0"), Datum exakt (verschiedene Tage →
  getrennt), Typ-Mismatch, nur aktive, determinierte Sortierung,
  Contract in mehreren Gruppen, leerer Input.
- `httpapi`: 401 ohne Session; leer → `{"groups": []}`; zwei Seeds mit
  gleichem Attribut → eine Gruppe mit zwei Contracts.

---

## 22. Google Kalender Integration (Phase M, REQ-110…REQ-114)

Anbindung via **Service Account** (nur ausgehende HTTPS-Calls → funktioniert
mit LAN-HTTP, kein Redirect/Consent-Screen-Theater, keine Token-Expiry).
Terminarten: Zahlungs-Event (`next_payment`) + Kündigungs-Event (Deadline
aus L-01). Ganztägige Events (keine Zeitzonen-Fricke); Erinnerungen laufen
über die Kalender-Defaults bzw. optionale `event_reminders`.

### Core (REQ-110/REQ-111, `core/calendar.go`)

```go
type CalendarEventKind string // "payment" | "cancellation"

type CalendarEvent struct {
    ContractID int64
    Kind       CalendarEventKind
    Date       string // YYYY-MM-DD (Ganztags)
    Title      string
    Description string
}

// DesiredCalendarEvents: pro aktivem Vertrag mit next_payment ein
// Zahlungs-Event; falls notice_months gesetzt, zusätzlich ein
// Kündigungs-Event an der Deadline (core.CancellationDeadline, REQ-105).
// Überspringt: gekündigte Verträge, fehlende Daten. Determinierte
// Reihenfolge: Date → ContractID → Kind ("cancellation" vor "payment").
func DesiredCalendarEvents(contracts []Contract, now time.Time) []CalendarEvent

// Reconciliation: bestehendes Mapping (Key = ContractID+Kind →
// {EventID, Signature}) vs. Soll-Events → {Create, Update, Delete}-
// Operationen. Mapping-Einträge ohne Soll-Event → Delete (z. B. Vertrag
// gelöscht/gekündigt, Datum entfernt). Signature = EventSignature (Titel +
// Description) für Change-Erkennung ohne Remote-Read.
func ReconcileCalendar(desired []CalendarEvent, existing map[string]MappedEvent) CalendarPlan
```

Mapping-Key: `"<contractID>:<kind>"`. Event-Titel/Description werden im
Core gebaut (pure, testbar): Titel `PactVault: <Name> — fällig am
TT.MM.JJJJ` bzw. `… — kündbar bis TT.MM.JJJJ`; Description mit Anbieter,
monatlichen Kosten, Kategorie, URL (Markdown-freie Klartextzeilen).

### Ports + Fakes (`core/port.go`, `core/fakes.go`)

```go
type CalendarSink interface {
    Upsert(ctx context.Context, ev CalendarEvent, eventID string) (string, error) // leer eventID = create, sonst update
    Delete(ctx context.Context, eventID string) error
}
type CalendarMappingRepo interface {
    List(ctx context.Context) (map[string]MappedEvent, error)
    Set(ctx context.Context, key string, mapped MappedEvent) error
    Delete(ctx context.Context, key string) error
}
```

`FakeCalendarSink` (Events in-Slice, ruft `Calls`-Counter auf),
`FakeCalendarMappingRepo` (Map).

### Adapter: `adapters/gcal` (REQ-112)

Handgeschriebene REST-Calls + `oauth2/google`-JWT-Config (steht als
indirekte Dep in `go.mod`; `cloud.google.com/go/auth` via JWT — bewusst
KEIN großes `google.golang.org/api/calendar/v3`, nur 2 Endpunkte nötig).
Kalender-Basis: `https://www.googleapis.com/calendar/v3/calendars/{calendarID}/events`.
Token-Endpoint `oauth2.TokenSource` mit `google.JWTConfig` (Scope
`calendar.googleapis.com/auth/calendar`). Service-Account-JSON: Datei-Pfad
oder inline (Env `GOOGLE_SERVICE_ACCOUNT_FILE` / `GOOGLE_SERVICE_ACCOUNT_JSON`).
Payload: Ganztags (`date`, kein `dateTime`), `extendedProperties.private`
mit Mapping-Key (Defense in Depth). HTTP-Client injizierbar → `httptest`-Fake.

### Adapter: `adapters/sqlite/calendar_mapping_repo.go`

Tabelle `calendar_sync (key TEXT PRIMARY KEY, event_id TEXT NOT NULL,
signature TEXT NOT NULL)` + idempotente `CREATE TABLE IF NOT EXISTS` in
`db.go` (Muster: Migrationen).

### Syncer: `adapters/calendar` (REQ-113)

`CalendarSyncer{repo, mapping, sink, log}`: `Sync(ctx)` = List Contracts →
`DesiredCalendarEvents` → `ReconcileCalendar` → anwenden (Create/Update →
`Upsert`, danach Mapping `Set`/`Delete`; Delete → `Sink.Delete` + Mapping
`Delete`). Gibtes `SyncResult{Created, Updated, Deleted int, Err error}`.
Fehler am einzelnen Event → loggen + weitersynchronisieren (Best Effort).

Trigger:
- **Scheduler**: `Scheduler` bekommt optionalen `syncer` (nil = aus); in
  `checkAndNotify` zusätzlich `syncer.Sync(ctx)` (Fehler nur Log).
- **On-Change**: HTTP-Handler für Create/Update/Delete rufen nach erfolgreichem
  Response asynchron `syncer.Sync` (goroutine, Fehler nur Log; nie den Request).
- **Manuell**: `POST /api/calendar/sync` → synchron `Sync` → JSON
  `{"created":n,"updated":n,"deleted":n}`; 503 wenn nicht konfiguriert.

### Config (REQ-112)

`GOOGLE_SERVICE_ACCOUNT_FILE`/`GOOGLE_SERVICE_ACCOUNT_JSON` (leer =
deaktiviert), `GOOGLE_CALENDAR_ID` (Default `primary`),
`CALENDAR_REMINDER_DAYS` (optional, kommagetrennt, z. B. `0,1440` — Minuten
vor Termin; ungültig → Startfehler, Muster `REMINDER_DAYS`).

### Frontend (REQ-114)

`api.calendarSync()` in `api.js`; Abschnitt „Google Kalender" in
`Settings.svelte`: Status-Zeile (konfiguriert? — Server liefert
`GET /api/calendar/status` → `{"configured":bool,"last_sync":string|null,"last_result":string|null}`),
Button „Jetzt synchronisieren" (Ladezustand + Ergebnis-Meldung),
eingeklappte Anleitung (GCP-Projekt → Calendar API → Service Account →
JSON-Key → Kalender mit Service-Account-E-Mail teilen → Env in Compose).

### Tests (Fake-basiert, REQ-092)

- `core`: Soll-Events (aktiv+Datum, gekündigt übersprungen, ohne notice →
  kein Kündigungs-Event, Deadline-Berechnung), Determinismus,
  Reconciliation (Neu→Create, geändert→Update, raus→Delete, leer),
  Titel/Description-Format.
- `sqlite`: Mapping-Repo Set/List/Delete/Override, Restart-Persistenz.
- `gcal`: `httptest`-Fake-Google (Token + Events-List/Insert/Patch/Delete),
  Payload-Form (Ganztags-Datum), Fehler-Mapping.
- `calendar`: Syncer mit Fakes (Plan-Anwendung, Teilfehler, leeres Soll).
- `httpapi`: 401 ohne Auth; 503 wenn nicht konfiguriert; Sync-Ergebnis-JSON.

---

## 23. Dateianhänge (Phase N, REQ-115…REQ-119)

Anhänge (z. B. Vertrags-PDF) liegen **außerhalb** der DB: Datei beim
Adapter unter `<DB-Verzeichnis>/attachments/<uuid><ext>`, Metadaten in
SQLite. Der Originalname ist nur Anzeigename — kein Pfadbestandteil.

### Core (REQ-115/116, `core/attachment.go`)

```go
type Attachment struct {
    ID         int64     `json:"id"`
    ContractID int64     `json:"contract_id"`
    Filename   string    `json:"filename"`    // Originalname (Anzeige)
    StoredName string    `json:"-"`           // UUID-Dateiname (intern)
    ContentType string    `json:"content_type"`
    Size       int64     `json:"size"`
    CreatedAt  time.Time `json:"created_at"`
}

const MaxAttachmentsPerContract = 20
const DefaultMaxUploadMB = 25

// ValidateAttachment prüft Name/Größe/Anzahl (reine Fehler, keine IO).
// Fehler: ErrAttachNameRequired, ErrAttachTooLarge, ErrAttachTooMany.
func ValidateAttachment(filename string, size int64, maxMB int, existing int) error

// StoredNameFor baut den Storage-Namen: <randID>.<safe-ext>.
// Die Extension wird geprüft (nur a-zA-Z0-9, maximal 5 Zeichen),
// sonst ".bin". Kein Pfadseparator geht durch.
func StoredNameFor(originalFilename string, randID string) string
```

`randID` kommt als Parameter rein (pure, testbar); Adapter liefern
`uuid` aus `crypto/rand` (hex, 32 Zeichen).

### Ports + Fakes (`core/port.go`, `core/fakes/fakes.go`)

```go
type AttachmentRepo interface {
    ListByContract(ctx context.Context, contractID int64) ([]Attachment, error)
    Get(ctx context.Context, id int64) (Attachment, error)
    Create(ctx context.Context, a Attachment) (Attachment, error)
    Delete(ctx context.Context, id int64) error
    DeleteByContract(ctx context.Context, contractID int64) ([]Attachment, error) // Kaskade, liefert gelöschte (für FileStore)
}

type FileStore interface {
    Save(ctx context.Context, storedName string, data io.Reader) (int64, error)
    Load(ctx context.Context, storedName string) (io.ReadCloser, error)
    Delete(ctx context.Context, storedName string) error
}
```

`FakeAttachmentRepo` (Map + Zähler), `FakeFileStore` (Map[string][]byte).

### Adapter: SQLite (`adapters/sqlite/attachment_repo.go`)

Tabelle `attachments (id INTEGER PK AUTOINCREMENT, contract_id INTEGER NOT NULL,
filename TEXT NOT NULL, stored_name TEXT NOT NULL UNIQUE, content_type TEXT NOT
NULL DEFAULT '', size INTEGER NOT NULL, created_at TEXT NOT NULL)` +
Index auf `contract_id`; idempotent in `db.go` (Muster Phase M).

### Adapter: FileStore (`adapters/files/filestore.go`)

`NewFileStore(dir string)` — `dir` wird bei Bedarf angelegt
(`MkdirAll 0o750`). `Save` schreibt atomar-ish (temp + rename), liefert
Byte-Zahl. Pfade: `dir/<storedName>` — storedName enthält nie `/` oder `..`
(core-garantiert), trotzdem defensiv `filepath.Base`.

### Config (REQ-115)

`PACTVAULT_MAX_UPLOAD_MB` (Default `25`; <1 oder ungültig → Startfehler,
Muster `REMINDER_DAYS`). Feld `MaxUploadMB int`.

### HTTP (`adapters/httpapi/attachments.go`, REQ-117/118)

- `POST /api/contracts/{id}/attachments`: `r.ParseMultipartForm(maxMB<<20)`;
  Vertrag existieren? (404) → Anzahl prüfen via `ListByContract` (409) →
  `ValidateAttachment` (400/413) → `FileStore.Save` → `AttachmentRepo.Create`
  → 201 + JSON.
- `GET /api/contracts/{id}/attachments` → `{"attachments": [...]}`.
- `GET /api/attachments/{id}` → `FileStore.Load` + `Content-Disposition:
  attachment; filename="<Originalname>"` (RFC-escapiert) + Content-Type.
- `DELETE /api/attachments/{id}` → `Get` → `FileStore.Delete` (Fehler nur
  Log) → `Repo.Delete` → 204.
- Vertrags-Delete (`handleDeleteContract`): nach erfolgreichem
  `Contracts.Delete` → `DeleteByContract` + je Datei `FileStore.Delete`.
- Routen in `server.go` hinter `requireAuth`; Deps erweitern:
  `Attachments core.AttachmentRepo`, `Files core.FileStore`,
  `MaxUploadMB int` (aus Config gespiegelt).

### Frontend (REQ-119)

- `api.js`: `listAttachments(id)`, `uploadAttachment(id, file)`
  (FormData → `request`-Variante ohne JSON-Content-Type), `deleteAttachment(id)`,
  `attachmentDownloadURL(id)` (für Download-Link mit Token/Cookie).
- `ContractForm.svelte`: Abschnitt „Anhänge" — Liste (📎 Name, Größe als
  „x,x MB", Download-Link, Löschen mit `confirm()`), Datei-Input +
  „Hochladen"-Button. Bei `id == null` (neuer Vertrag): Abschnitt
  Hinweis „Erst speichern, dann Anhänge anhängen" + deaktiviert; nach
  erfolgreichem `createContract` wird die ID übernommen und ein
  ausstehender Upload automatisch ausgelöst.
- `ContractTile.svelte`: 📎-Badge mit Anhang-Zahl. Damit keine n+1-Abfragen
  entstehen, liefert `handleListContracts` die Zähler direkt mit (neues Feld
  `attachment_count` im Listen-JSON, ein `GROUP BY`-Query im Repo). Das Tile
  zeigt das Badge, wenn der Wert > 0 ist.

### Tests (Fake-basiert, REQ-092)

- `core`: ValidateAttachment (Grenzen: maxMB*1024*1024, existing=20 →
  ErrAttachTooMany, leerer Name), StoredNameFor (Extension-Whitelist,
  kein `/`/`..`, Fallback `.bin`).
- `sqlite`: Create/Get/ListByContract/Delete/DeleteByContract, Unique auf
  stored_name, Migration idempotent (Mehrfach-Migrate).
- `httpapi`: 401 ohne Auth; 404 unbekannter Vertrag; 409 bei 20. Anhang;
  413 bei > maxMB; Upload→List→Download (Body + Disposition + Type)→
  Delete-Zyklus mit FakeFileStore/FakeAttachmentRepo; Kaskade bei
  Vertrags-Delete (Repo + Store geräumt).
