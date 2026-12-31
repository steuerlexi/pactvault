# Story A-01 — Projekt-Scaffold & Tooling

Status: Geplant
Traceability: REQ-080, REQ-081, REQ-090 → Design §2, §12, §14

## Definition
Go-Modul mit gepinnten Dependencies, Makefile und Tooling einrichten, damit alle
weiteren Stories bauen und testen können.

## Entwicklungsziel
`make build` erzeugt ein Binary, `make test` läuft, `go vet` ist clean.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `go.mod`/`go.sum` mit `modernc.org/sqlite` + `golang.org/x/crypto/bcrypt`
- [ ] `Makefile` mit Targets `build`, `test`, `lint`, `fmt`, `vet`, `run`
- [ ] `cmd/pactpilot/main.go` — minimaler Start (liest PORT, loggt "listening")
- [ ] `.gitignore` (bereits vorhanden, prüfen)

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] `go build ./...` ohne Fehler
- [ ] `go vet ./...` ohne Findings
- [ ] `make test` ausführbar (noch ohne Tests = ok, Exit 0)
- [ ] Dependencies in `go.mod` vorhanden und versioniert

## Testkriterien (müssen VOR Implementierung existieren)
- [ ] Scaffold-Check: `go build ./cmd/pactpilot` erfolgreich
- [ ] `go test ./...` läuft durch (0 Tests akzeptabel für reine Scaffold-Story)