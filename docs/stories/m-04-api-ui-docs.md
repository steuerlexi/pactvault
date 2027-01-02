# Story M-04 — API, Settings-UI, Deployment-Doku

Status: Erledigt
Traceability: REQ-113, REQ-114 → Design §22 (Frontend, API)

## Definition
HTTP-Oberfläche (`GET /api/calendar/status`, `POST /api/calendar/sync`,
On-Change-Hook) plus Einstellungen-Abschnitt „Google Kalender" mit
Einrichtungs-Anleitung und Deployment-Doku (Compose/README/.env.example).

## Entwicklungsziel
Bedienung der Integration vollständig über UI + API; dokumentiert in
README/Compose; Regressionssuiten laufen grün.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/adapters/httpapi/calendar.go` — Status + Sync-Handler (401 ohne Auth, 503 wenn nicht konfiguriert); On-Change-Hook in Contract-Handlern (async, Best Effort)
- [ ] `internal/adapters/httpapi/calendar_test.go` — auth + 503 + Ergebnis-JSON + On-Change (mit Fake-Syncer)
- [ ] `web/src/lib/api.js` — `calendarStatus()`, `calendarSync()`
- [ ] `web/src/lib/views/Settings.svelte` — Abschnitt „Google Kalender" (Status, Button, Anleitung)
- [ ] `docker-compose.yml` + `.env.example` + `README.md` — Env-Doku + Key-Mount; `docs/guide/google-calendar.md` (Schritt-für-Schritt GCP-Setup)

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] `GET /api/calendar/status` ohne Session → 401; mit Session → `{"configured":…,"last_sync":…,"last_result":…}`
- [ ] `POST /api/calendar/sync` ohne Konfiguration → 503; konfiguriert → `{"created":…,"updated":…,"deleted":…}`
- [ ] Vertrags-Änderung löst keinen sichtbaren Fehler aus, wenn Sync fehlschlägt (Request bleibt 2xx)
- [ ] UI: Abschnitt erscheint in Settings, Button zeigt Ladezustand + Ergebnis; Anleitung vorhanden
- [ ] Doku: README + Compose-Kommentare + `.env.example` nennen alle 4 Env-Variablen
- [ ] `npm test` grün, `npm run build` grün, `web/dist` committet
- [ ] `go test ./...` grün, `gofmt -l .` leer, `go vet ./...` sauber

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] httpapi: 401-Tests für beide Endpunkte
- [ ] httpapi: 503 wenn Config leer
- [ ] httpapi: Sync-Ergebnis-JSON mit Fake-Syncer (created/updated/deleted-Zahlen)
- [ ] httpapi: Contract-Update mit fehlschlagendem Fake-Syncer → Contract-Update bleibt 2xx
- [ ] `go test ./...` grün