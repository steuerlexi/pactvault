# Story M-03 — CalendarSyncer + Trigger + Config

Status: Erledigt
Traceability: REQ-113 → Design §22 (Syncer, Config)

## Definition
Orchestrierung: Contracts lesen → Soll-Events → Reconcile → an Sink +
Mapping anwenden. Trigger: Scheduler-Hook, On-Change, manuell. Config
entscheidet ob die Integration aktiv ist.

## Entwicklungsziel
`adapters/calendar.Syncer.Sync(ctx)` ist fake-basiert vollständig getestet;
Config parst die Google-Env-Variablen (leer = deaktiviert); Scheduler und
HTTP-Handler sind angeschlossen (ohne echten Google-Call im Test).

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/adapters/calendar/syncer.go` — `Syncer`, `SyncResult`, Sync-Logik (Best Effort pro Event)
- [ ] `internal/adapters/calendar/syncer_test.go`
- [ ] `internal/adapters/config/config.go` — `GoogleServiceAccountFile`, `GoogleServiceAccountJSON`, `GoogleCalendarID` (Default `primary`), `CalendarReminderDays` (optional, validiert)
- [ ] `internal/adapters/config/config_test.go` — Env-Defaults + Validierungsfehler
- [ ] `internal/adapters/reminder/scheduler.go` — optionaler Syncer-Hook in `checkAndNotify` (nil = no-op, Fehler nur Log)
- [ ] Wiring in `cmd/pactvault/main.go` — gcal-Client nur wenn konfiguriert, sonst nil

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] Sync mit Fakes: neu → Create + Mapping; geändert → Update; raus → Delete + Mapping-Weg
- [ ] Teilfehler: ein Event scheitert → Rest wird trotzdem angewendet, Ergebnis zählt nur erfolgreiche
- [ ] Leeres Soll + leeres Mapping → keine Operationen
- [ ] Config: ohne Env → deaktiviert (zero-Value); `GOOGLE_CALENDAR_ID` leer → `primary`; ungültige Reminder-Tage → Fehler
- [ ] Scheduler läuft mit nil-Syncer unverändert (Bestands-Tests grün)
- [ ] `go test ./...` grün, `gofmt -l .` leer, `go vet ./...` sauber

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] Syncer-Test: Seed (2 aktive Verträge) + leeres Mapping → 2 Creates, Mapping-Entries gesetzt
- [ ] Syncer-Test: Mapping veraltet (Datum geändert) → 1 Update, Mapping unverändert
- [ ] Syncer-Test: Mapping-Eintrag ohne passenden Vertrag → Delete + Mapping entfernt
- [ ] Syncer-Test: Sink-Fehler bei einem Event → Counter nur für erfolgreiche, kein Panic
- [ ] Config-Tests: Default-Werte, `primary`-Fallback, Fehler bei `CALENDAR_REMINDER_DAYS=abc`
- [ ] `go test ./...` grün