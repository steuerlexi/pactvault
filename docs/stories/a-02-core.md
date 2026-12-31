# Story A-02 — Core-Domänenmodell + Ports + Fakes

Status: Geplant
Traceability: REQ-001, REQ-002, REQ-003, REQ-008, REQ-010, REQ-030, REQ-031, REQ-050, REQ-052, REQ-060, REQ-061, REQ-062, REQ-090, REQ-091, REQ-092 → Design §2, §3, §4, §5

## Definition
Die pure Domänenschicht: Contract-Typen, Validierung, Kosten-/Fälligkeits-/
Reminder-/Statistik-Funktionen, Port-Interfaces und Fake-Implementierungen.
Keine IO-Imports in `core/`.

## Entwicklungsziel
`internal/core/` compiliert, ist vollständig unit-testbar und enthält alle
Pure-Funktionen + Fakes aus Design §4/§5.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/core/contract.go` — `Contract`, `Cycle`, `Status`, `Validate(Contract) error`
- [ ] `internal/core/category.go` — `Category`, Default-Set (8 Kategorien, Icon, Farbe)
- [ ] `internal/core/cost.go` — `MonthlyCost`, `MonthlyTotal`
- [ ] `internal/core/due.go` — `DueWithin`
- [ ] `internal/core/reminder.go` — `NeedsReminder`
- [ ] `internal/core/stats.go` — `CategoryBreakdown`, `PaymentForecast`
- [ ] `internal/core/port.go` — `Filter`, `ContractRepo`, `CategoryRepo`, `Notifier`, `Message`, `Clock`, `SessionStore`
- [ ] `internal/core/fakes/` — `FakeContractRepo`, `FakeCategoryRepo`, `FakeNotifier`, `FakeClock`, `FakeSessionStore`

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] `internal/core/` importiert nur Standardbibliothek (kein `net/http`, keine DB, kein `os`)
- [ ] Alle Funktionen aus Design §5 existieren mit passender Signatur
- [ ] `Validate` deckt Pflichtfelder, `cost > 0`, gültige Enums, Datumsformat ab (REQ-008)
- [ ] Fakes implementieren die Ports und sind in Tests nutzbar

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] `TestMonthlyCost` — alle 4 Zyklen (REQ-030)
- [ ] `TestMonthlyTotal` — summiert nur aktive (REQ-031)
- [ ] `TestDueWithin` — Randfälle: genau heute, genau Grenze, vorbei, kein Datum (REQ-050)
- [ ] `TestNeedsReminder` — inaktiv/kein Datum/bereits erinnert (REQ-052, REQ-053)
- [ ] `TestCategoryBreakdown` + `TestPaymentForecast` (REQ-060..062)
- [ ] `TestValidate` — gültig + jede Verletzung einzeln (REQ-008)
- [ ] `go test ./internal/core/...` grün