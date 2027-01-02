# Story N-02 — FileStore + HTTP-Endpoints

Status: Erledigt
Traceability: REQ-116, REQ-117, REQ-118 → Design §23 (FileStore, HTTP)

## Definition
Dateisystem-Store für Anhang-Dateien und die vier HTTP-Endpoints
(Upload/List/Download/Delete) inklusive Kaskade beim Vertrags-Löschen
und `attachment_count` in der Contract-Liste.

## Entwicklungsziel
Kompletter Anhang-Zyklus über die API testbar (mit FakeFileStore/
FakeAttachmentRepo); echte Dateien liegen unter `<DB-Dir>/attachments/`.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `internal/adapters/files/filestore.go` — `NewFileStore(dir)`, Save/Load/Delete (MkdirAll, temp+rename, `filepath.Base` defensiv)
- [ ] `internal/adapters/files/filestore_test.go` — echte tmpdir-Dateien (kein Fake nötig, IO ist der Adapter)
- [ ] `internal/adapters/httpapi/attachments.go` — 4 Handler + Multipart-Limits
- [ ] `internal/adapters/httpapi/attachments_test.go`
- [ ] `internal/adapters/httpapi/server.go` — Routen (requireAuth) + Deps (`Attachments`, `Files`, `MaxUploadMB`)
- [ ] `internal/adapters/httpapi/contracts.go` — Kaskade bei Delete; `attachment_count` in Listen-JSON
- [ ] `internal/adapters/sqlite/contract_repo.go` — Count-Query-Helfer (oder im Handler über ListByContract? → Repo liefert `CountsByContract`)
- [ ] `cmd/pactvault/main.go` — Wiring (FileStore-Dir aus DBPath, Deps)

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] 401 ohne Auth auf allen vier Endpoints
- [ ] Upload: 404 unbekannter Vertrag; 409 bei 20. Anhang; 413 bei > MaxUploadMB; 400 bei leerem Dateinamen; sonst 201 + JSON-Metadaten
- [ ] Liste: `{"attachments":[…]}` sortiert; unbekannter Vertrag → [] oder 404 (konsistent: [] bei existierendem Vertrag, 404 sonst)
- [ ] Download: Body identisch, `Content-Disposition: attachment` mit Originalnamen, Content-Type übernommen
- [ ] Delete: 204; Datei und DB-Eintrag weg; zweiter Delete → 404
- [ ] Kaskade: Vertrags-Delete entfernt Anhänge aus Repo UND FileStore
- [ ] `attachment_count` in `GET /api/contracts` (0 ohne Anhänge, n mit)
- [ ] FileStore: Save→Load→Delete mit echten Dateien; Load Unbekanntes → Fehler; kein Traversal via storedName
- [ ] `go test ./...` grün, `gofmt -l .` leer, `go vet ./...` sauber

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] httpapi: Auth-Tests (401) × 4
- [ ] httpapi: Upload-Zyklus mit FakeFileStore/FakeAttachmentRepo (201, Metadaten, Dateiname/Größe/Typ)
- [ ] httpapi: 404/409/413/400-Mapping
- [ ] httpapi: Download-Inhalt + Header
- [ ] httpapi: Delete → 204 + zweiter Call 404
- [ ] httpapi: Kaskade nach Vertrags-Delete (Fake-Repos prüfen)
- [ ] httpapi: attachment_count in Listen-JSON
- [ ] files: Save/Load/Delete/Delete-Unbekannt/Traversal-Defense mit tmpdir
- [ ] `go test ./...` grün