# Story I-01 — Vertrag-Attribute: Backend (Core + Persistenz + API)

Status: Erledigt
Traceability: REQ-093, REQ-094, REQ-095, REQ-097, REQ-098 → Design §16

## Definition
Verträge bekommen freie, typisierte Attribute (Text/Zahl/Datum). Die
Geschäftsregeln (Validierung, Duplikat-Erkennung) liegen pure in `core/`,
die Persistenz in SQLite (JSON-Spalte + idempotente Migration), die API
dokumentiert Attribute in Create/Update/Get plus neuen `/duplicates`-Endpoint.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `internal/core/contract.go`: `Attribute`/`AttributeType` + `Contract.Attributes`,
      neue Fehler, `Validate()`-Erweiterung (REQ-094-Limits),
      `FindDuplicateAttributes` (REQ-095)
- [x] `internal/adapters/sqlite/db.go`: Migration `attributes`-Spalte (idempotent, REQ-098)
- [x] `internal/adapters/sqlite/contract_repo.go`: JSON-Roundtrip in Create/Update/Scan
- [x] `internal/adapters/httpapi/contracts.go`: `attributes` im Payload + Response
- [x] `internal/adapters/httpapi/duplicates.go` (neu): `GET /api/contracts/{id}/duplicates`
- [x] Tests: `internal/core/contract_attr_test.go` (neu), SQLite-Roundtrip-Test,
      httpapi-Tests (201/400/duplicates)

## Akzeptanzkriterien (prüft QA-Manager)
- [x] `go test ./...` grün, gofmt/vet sauber
- [x] Validierung: alle Fehlerfälle aus REQ-094 abgedeckt
- [x] Duplikat-Matching: Normalisierung (case, Zahl, Datum) + active-only +
      kein Selbst-Treffer
- [x] Migration: altes Schema (ohne Spalte) → neue Spalte, idempotent
- [x] JSON-Export enthält `attributes` (REQ-097); CSV unverändert

## Testkriterien (müssen VOR Implementierung existieren — mit Fakes, ohne externe Systeme)
- [x] Core: Validierung (Grenzen 20/40/200, Typen, Zahl/Datum-Parse, Doppel-Schlüssel)
- [x] Core: `FindDuplicateAttributes` — text case-insensitiv, number float,
      date exakt, cancelled/pending ausgeschlossen, Selbst excluded,
      mehrere Attribute → mehrere Matches
- [x] SQLite: Create mit Attributen → Get → Roundtrip identisch;
      Legacy-DB (Spalte fehlt) → Migration → Write/Read ok
- [x] httpapi: POST mit Attributen → 201 + Response; POST ungültig → 400;
      GET /duplicates → gruppierte Matches

## Umsetzungs-Notizen
- **Attribut-Typen müssen übereinstimmen**, damit ein Duplikat zählt (gleiches
  Key + gleicher typnormalisierter Wert). Cross-Typ-Vergleich wurde bewusst
  als „nicht dasselbe Attribut" gewertet (REQ-095 „dasselbe Attribut").
- **Längenlimits** zählen Runen (`utf8.RuneCountInString`), nicht Bytes —
  Umlaute in Keys/Werten korrekt.
- **JSON-Default `[]`**: `toCore()` normalisiert `nil`-Attribute auf leere
  Liste, damit API-Responses/Export `[]` (nicht `null`) liefern.
- **MCP** war nicht Teil der Story: Output-Tools serialisieren `attributes`
  automatisch mit (core-JSON-Tags); Input-Structs bleiben unverändert.
- **Neue Dateien:** `internal/core/contract_attr_test.go`,
  `internal/adapters/sqlite/attributes_test.go`,
  `internal/adapters/httpapi/attributes_test.go`,
  `internal/adapters/httpapi/duplicates.go`.