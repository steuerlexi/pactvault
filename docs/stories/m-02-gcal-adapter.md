# Story M-02 — Google-Adapter + Mapping-Repo

Status: Erledigt
Traceability: REQ-112 → Design §22 (Adapter)

## Definition
Dünner Adapter, der `CalendarSink` gegen die echte Google Calendar API
(Service Account, Ganztags-Events) umsetzt, plus SQLite-Repo für das
Event-ID-Mapping.

## Entwicklungsziel
`adapters/gcal.Client` erfüllt `core.CalendarSink` (Upsert/Create/Update/
Delete via REST + JWT-Token) und ist gegen einen `httptest`-Fake vollständig
getestet; `sqlite.CalendarMappingRepo` persistent.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/adapters/gcal/client.go` — Service-Account-Config, TokenSource, `Upsert`/`Delete`, Payload-Builder (Ganztags)
- [ ] `internal/adapters/gcal/client_test.go` — httptest-Fake (Token + events-Endpunkte)
- [ ] `internal/adapters/sqlite/calendar_mapping_repo.go` — `Set`/`List`/`Delete` auf `calendar_sync`
- [ ] `internal/adapters/sqlite/calendar_mapping_repo_test.go`
- [ ] `internal/adapters/sqlite/db.go` — `CREATE TABLE IF NOT EXISTS calendar_sync` (idempotent)
- [ ] `go.mod`/`go.sum` — `cloud.google.com/go/auth` (+ `golang.org/x/oauth2` auf direkt heben)

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] Upsert ohne Event-ID → `POST …/events` → neue ID zurück; mit Event-ID → `PATCH …/events/{id}`
- [ ] Payload ist Ganztags (`date: "YYYY-MM-DD"`, kein `dateTime`), Summary/Description aus `CalendarEvent`, Mapping-Key in `extendedProperties.private`
- [ ] Delete ruft `DELETE …/events/{id}`; 404 gilt als Erfolg (idempotent)
- [ ] Fehler (4xx/5xx) werden als error mit Status-Info gemappt
- [ ] HTTP-Client injizierbar (Test ohne echte Netzwerk-Calls)
- [ ] Mapping-Repo: Set überschreibt, List liefert Map, Delete entfernt; Persistenz über Repo-Neuerstellung hinweg
- [ ] `go test ./...` grün, `gofmt -l .` leer, `go vet ./...` sauber

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] httptest-Fake-Server simuliert Google: Token-Endpoint + events-CRUD; Create liefert ID, Update Patcht, Delete löscht
- [ ] Payload-Form exakt geprüft (Ganztags-Feld, extendedProperties)
- [ ] 404 bei Delete → kein error
- [ ] 500 bei Create → error non-nil
- [ ] Mapping-Repo: Set/List/Delete/Override + Persistenz nach Neu-Öffnen
- [ ] `go test ./...` grün