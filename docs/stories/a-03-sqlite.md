# Story A-03 — SQLite-Adapter (Repos + Migration)

Status: Geplant
Traceability: REQ-004, REQ-005, REQ-006, REQ-007, REQ-011, REQ-012, REQ-053, REQ-083, REQ-091 → Design §3, §4

## Definition
`internal/adapters/sqlite/` implementiert `ContractRepo` und `CategoryRepo` aus
`core/port.go` inklusive Schema-Migration. Getestet gegen temporäre DB.

## Entwicklungsziel
CRUD + Filter + `MarkReminded` funktionieren gegen eine echte (temporäre) SQLite.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/adapters/sqlite/db.go` — `Open(path)`, `Migrate(db)` (Schema aus Design §3)
- [ ] `internal/adapters/sqlite/contract_repo.go` — `List`, `Get`, `Create`, `Update`, `Delete`, `MarkReminded`
- [ ] `internal/adapters/sqlite/category_repo.go` — `List`, `Upsert`
- [ ] Treiber-Import `_ "modernc.org/sqlite"` (Driver-Name `sqlite`, kein CGO)

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] Repos erfüllen `core.ContractRepo` / `core.CategoryRepo` (Compile-Check via `var _ core.ContractRepo = (*Repo)(nil)`)
- [ ] Migration ist idempotent (`CREATE TABLE IF NOT EXISTS`)
- [ ] `List` filtert korrekt nach Kategorie/Status/Freitext (REQ-012..014)
- [ ] `Create` setzt `id`, `created_at`, `updated_at`; `Update` setzt `updated_at`
- [ ] Kein CGO (`CGO_ENABLED=0 go build` funktioniert)

## Testkriterien (müssen VOR Implementierung existieren)
- [ ] `TestContractRepoCRUD` — Create→Get→Update→Delete-Roundtrip gegen Temp-DB (REQ-004..007)
- [ ] `TestContractRepoFilter` — Kategorie/Status/Suche (REQ-012..014)
- [ ] `TestMarkReminded` — Idempotenz-Feld wird gesetzt (REQ-053)
- [ ] `TestCategoryRepo` — Upsert + List (REQ-011)
- [ ] `go test ./internal/adapters/sqlite/...` grün