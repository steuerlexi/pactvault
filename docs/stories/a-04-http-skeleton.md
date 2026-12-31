# Story A-04 — HTTP-Skeleton + Config + Health

Status: Geplant
Traceability: REQ-042, REQ-081, REQ-082, REQ-090 → Design §2, §6, §12

## Definition
HTTP-Server-Gerüst mit Standard-`ServeMux`, Env-Config und `/healthz`.
Auth-Middleware wird verdrahtet, aber noch mit pass-through/No-op belegt
(echte Auth kommt in B-01).

## Entwicklungsziel
Server startet, `/healthz` liefert 200, Config wird aus Env geladen,
JSON-Fehlerformat steht.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/adapters/config/config.go` — `Load() (Config, error)` aus Env (PORT, PACTPILOT_DB, PACTPILOT_PASSWORD_HASH, REMINDER_DAYS, NOTIFY_*)
- [ ] `internal/adapters/httpapi/server.go` — `New(...)` baut `http.ServeMux` mit Method-Patterns + `{id}`-Wildcards
- [ ] `internal/adapters/httpapi/respond.go` — JSON-Helfer (`writeJSON`, `writeError`) + Fehlerformat `{ "error": "..." }`
- [ ] `internal/adapters/httpapi/middleware.go` — Auth-Middleware-Platzhalter (prüft SessionStore, No-op bis B-01)
- [ ] `cmd/pactpilot/main.go` — Wiring: Config → (später Repos) → Server, Graceful-Shutdown

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] `GET /healthz` → 200 ohne Auth (REQ-082)
- [ ] Config-Defaults greifen (PORT=8080, REMINDER_DAYS=3) wenn Env leer (REQ-081)
- [ ] Geschützte Route ohne Session → 401 (REQ-042, Vorstufe für B-01)
- [ ] Routing ohne externe Dependency (nur `net/http`)

## Testkriterien (müssen VOR Implementierung existieren)
- [ ] `TestHealthz` — httptest: 200 + Body (REQ-082)
- [ ] `TestConfigDefaults` + `TestConfigFromEnv` (REQ-081)
- [ ] `TestAuthMiddlewareBlocks` — ohne Session 401, mit FakeSessionStore-Gültigkeit 200 (REQ-042)
- [ ] `go test ./...` grün