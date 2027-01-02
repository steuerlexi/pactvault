# Story N-01 — Core: Attachment-Modell + SQLite-Repo

Status: Erledigt
Traceability: REQ-115, REQ-116, REQ-118 → Design §23 (Core, SQLite)

## Definition
Pure Domänenlogik für Dateianhänge (Modell, Validierung, Storage-Namen)
plus SQLite-Persistenz (Tabelle + Repo) und Fakes.

## Entwicklungsziel
`core.Attachment`, `ValidateAttachment`, `StoredNameFor`, Ports
`AttachmentRepo`/`FileStore` + Fakes existieren; SQLite-Repo ist
migrationssicher und voll fake-/db-basiert getestet.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/core/attachment.go` — Modell, Konstanten, Validierung, StoredNameFor, Fehler
- [ ] `internal/core/attachment_test.go`
- [ ] `internal/core/port.go` — `AttachmentRepo`, `FileStore`
- [ ] `internal/core/fakes/fakes.go` — `FakeAttachmentRepo`, `FakeFileStore`
- [ ] `internal/adapters/sqlite/attachment_repo.go` + Test
- [ ] `internal/adapters/sqlite/db.go` — Tabelle `attachments` + Index (idempotent)
- [ ] `internal/adapters/config/config.go` — `MaxUploadMB` (Default 25, validiert) + Test

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] `ValidateAttachment`: leerer Name → Fehler; Größe > maxMB·1024·1024 → ErrAttachTooLarge; existing ≥ 20 → ErrAttachTooMany; Grenzfall exakt maxByte → ok
- [ ] `StoredNameFor`: behält sichere Extension, ersetzt alles andere durch `.bin`, enthält nie `/` oder `..`
- [ ] Repo: Create/Get/ListByContract (sortiert nach created_at/id)/Delete/DeleteByContract (liefert gelöschte Metadaten); stored_name UNIQUE
- [ ] Migration idempotent (Mehrfach-Open ohne Fehler)
- [ ] Config: Default 25; `PACTVAULT_MAX_UPLOAD_MB=0`/`abc`/`-1` → Startfehler
- [ ] `go test ./...` grün, `gofmt -l .` leer, `go vet ./...` sauber

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] core: Validierungs-Grenzen (0/1/maxBytes/maxBytes+1, 19/20 Anhänge), StoredNameFor-Fälle (`.pdf`, `.PNG`→?.bin-Regel laut Implementierung, `..`/`/`-Attacken, leer)
- [ ] sqlite: CRUD-Zyklus + ListByContract-Reihenfolge + DeleteByContract-Rückgabe + Unique-Constraint-Fehler
- [ ] config: Default + Fehlerfälle
- [ ] `go test ./...` grün