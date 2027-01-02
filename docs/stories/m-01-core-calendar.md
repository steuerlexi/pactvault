# Story M-01 — Core: Kalender-Events + Reconciliation

Status: Erledigt
Traceability: REQ-110, REQ-111 → Design §22 (Core)

## Definition
Pure Domänenlogik für die Google-Kalender-Integration: Soll-Events aus
Verträgen ableiten (Zahlung + Kündigungs-Deadline) und per Mapping mit dem
bestehenden Stand abgleichen (Create/Update/Delete-Plan).

## Entwicklungsziel
`core.CalendarEvent`, `DesiredCalendarEvents`, `ReconcileCalendar` existieren,
sind pure (keine IO), voll fake-basiert getestet; Ports + Fakes dafür definiert.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/core/calendar.go` — Event-Modell, `DesiredCalendarEvents`, `ReconcileCalendar`, Titel/Description-Builder, Mapping-Key-Helfer
- [ ] `internal/core/calendar_test.go` — Testkriterien unten
- [ ] `internal/core/port.go` — `CalendarSink`, `CalendarMappingRepo`
- [ ] `internal/core/fakes.go` — `FakeCalendarSink`, `FakeCalendarMappingRepo`

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] Pro aktivem Vertrag mit `next_payment` genau ein Zahlungs-Event; mit `notice_months` zusätzlich ein Kündigungs-Event an der Deadline
- [ ] Gekündigte Verträge und fehlende Daten werden übersprungen
- [ ] Reihenfolge deterministisch: Date → ContractID → Kind ("cancellation" vor "payment")
- [ ] Reconciliation: unbekannter Key → Create; anderes Datum/Titel → Update; Mapping-Eintrag ohne Soll-Event → Delete
- [ ] Titel-Format `PactVault: <Name> — fällig am TT.MM.JJJG` bzw. `— kündbar bis …`; Description enthält Anbieter/Kosten/Kategorie/URL
- [ ] `go test ./...` grün, `gofmt -l .` leer, `go vet ./...` sauber

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] aktiver Vertrag mit Datum → genau ein Zahlungs-Event am `next_payment`
- [ ] Vertrag mit `notice_months=3` → zusätzlich Kündigungs-Event am Deadline-Datum
- [ ] Vertrag ohne `notice_months` → nur Zahlungs-Event
- [ ] gekündigter Vertrag / fehlendes Datum → kein Event
- [ ] deterministische Reihenfolge (zwei Tests mit vertauschten Seeds gleiches Ergebnis)
- [ ] Reconciliation: leerer Input → alles Create; geänderter Titel → Update; entfernter Key → Delete; identisch → nichts
- [ ] Titel/Description-Format exakt geprüft
- [ ] `go test ./...` grün