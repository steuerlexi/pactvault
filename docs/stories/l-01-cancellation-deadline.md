# Story L-01 — Kündigungsfrist-Tracking

Status: Erledigt
Traceability: REQ-105, REQ-106, REQ-107 → Design §20

## Definition
Verträge mit automatischer Verlängerung bekommen eine optionale
**Kündigungsfrist** (`notice_months`, Monate). Die Kündigungs-Deadline wird
als `next_payment − Frist` berechnet (Annahme: `next_payment` ist der
nächste Verlängerungstermin) und ist damit automatisch neu berechnet, wenn
sich `next_payment` ändert. Der Scheduler erinnert unabhängig von der
Zahlungserinnerung an die Deadline (eigene Env-Frist, eigene Idempotenz).

## Entwicklungsziel
- `core/cancellation.go`: pure Funktionen `CancellationDeadline`,
  `CancellationDueWithin`, `NeedsCancellationReminder` + `NoticeMonths` am
  Contract mit Validierung (`0` = aus, sonst 1–24).
- Eigene Reminder-Idempotenz über `last_cancellation_reminder_date` — ein
  Vertrag kann am selben Tag Zahlungs- und Kündigungs-Erinnerung bekommen.
- Env `REMINDER_CANCELLATION_DAYS` (Default 14, ungültig → Startfehler).
- Scheduler: zweiter unabhängiger Check pro Vertrag, gleicher Notifier-Kette.
- Frontend: Formularfeld mit Live-Vorschau „kündbar bis", Kachel-Zeile.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `internal/core/contract.go`: `NoticeMonths int` (JSON `notice_months`)
      + `LastCancellationReminderDate *time.Time` (intern, `json:"-"`),
      `ErrNoticeMonthsRange`, Validierung in `Validate`
- [x] `internal/core/cancellation.go` (neu): `CancellationDeadline`,
      `CancellationDueWithin`, `NeedsCancellationReminder`
- [x] `internal/core/port.go`: `MarkCancellationReminded(ctx, id, day)` am
      `ContractRepo`; `internal/core/fakes/fakes.go`: Implementierung
- [x] `internal/adapters/config/config.go`: `ReminderCancellationDays`
      (Default 14, Parse-/Wertefehler → Startfehler)
- [x] `internal/adapters/reminder/scheduler.go`: `cancelDays` in
      `NewScheduler`; zweiter Check-Pfad mit eigenem Meldungstext und
      `MarkCancellationReminded`
- [x] `internal/adapters/sqlite/db.go`: idempotente Migration
      (`notice_months INTEGER NOT NULL DEFAULT 0`,
      `last_cancellation_reminder_date TEXT`) im PRAGMA/ALTER-Muster
- [x] `internal/adapters/sqlite/contract_repo.go`: Spalten in
      `contractCols`/INSERT/UPDATE/Scan; `MarkCancellationReminded`
- [x] `internal/adapters/httpapi/contracts.go`: `notice_months` in
      `contractRequest`/`toCore`; `isValidationError` kennt
      `ErrNoticeMonthsRange`
- [x] `cmd/pactvault/main.go`: `cfg.ReminderCancellationDays` an Scheduler
- [x] Frontend: `ContractForm.svelte` (Zahlenfeld + Pure-Vorschau-Funktion
      „kündbar bis", Overflow-Regel wie Go's `AddDate`),
      `ContractTile.svelte` (Zeile „kündbar bis" bei gesetzter Deadline),
      `api.js` unverändert (JSON trägt `notice_months` automatisch)
- [x] Doku: `.env.example`, `docker-compose.yml`, `README.md`, `AGENTS.md`
      (Env-Tabelle: `REMINDER_CANCELLATION_DAYS`)

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Vertrag ohne Frist verhält sich exakt wie bisher (Default 0, keine
      Deadline, keine Kündigungs-Erinnerung).
- [x] Deadline = `next_payment − notice_months`; nur wenn beide gesetzt.
- [x] `REMINDER_CANCELLATION_DAYS` ungültig (nicht Zahl, < 0) → Startfehler.
- [x] Zahlungs- und Kündigungs-Erinnerung sind unabhängig (getrennte
      Idempotenz-Felder; selben Tag möglich).
- [x] Kündigungs-Erinnerung nutzt dieselbe Notifier-Kette
      (Webhook/Telegram/E-Mail), `DueDate` = Deadline.
- [x] `notice_months` 25 oder −1 via API → 400; gültig → gespeichert und
      in JSON-Export/-Import enthalten (CSV unverändert).
- [x] Migration ist idempotent; Bestands-DBs (Spalten fehlen) bekommen
      beide Spalten mit Defaults.
- [x] Alle Tests grün ohne externe Dienste; QA-Gate vollgrün.

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- `TestCancellationDeadline` — unset (keine Frist / kein Datum) → ok=false;
  gesetzt → korrektes Datum; Monatsgrenzen/Overflow (31.03. − 1 Monat)
- `TestCancellationDueWithin` — Fenster [0, days] inkl. heute; außerhalb → false
- `TestNeedsCancellationReminder` — inaktiv → false; heute schon erinnert
  (Kündigungs-Feld) → false; **Unabhängigkeit**: Zahlung heute erinnert,
  Kündigung nicht → true
- `TestConfigCancellationDaysDefault` / `TestConfigCancellationDaysFromEnv` /
  `TestConfigCancellationDaysInvalid`
- `TestMarkCancellationReminded` (sqlite + fake) — Feld gesetzt, unabhängig
  von `LastReminderDate`
- `TestMigrateAddsCancellationColumns` — Legacy-DB (Spalten fehlen) →
  Migration zweimal → Roundtrip behält Werte
- httpapi: `notice_months: 25` / `-1` → 400; `3` → 201, im Response
  enthalten; Update setzt Frist auf 0 zurück
- Frontend (pure Funktion): `format.test.js` — `cancellationDeadline`:
  unset/ungültig → null; einfacher Fall; Monats-Overflow (31.03. − 1 Monat
  → 03.03.); Schaltjahr; Jahres-Übertrag — gleiche Semantik wie Go's
  `AddDate` (npm-Tests 16 → 22)