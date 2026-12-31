# Story L-02 — Globaler Duplikat-Report

Status: Erledigt
Traceability: REQ-108, REQ-109 → Design §21

## Definition
Der Duplikat-Hinweis (REQ-095) gilt bisher pro Vertrag im Editier-View.
Der globale Report zeigt überschaubar, **welche Attribute von welchen
aktiven Verträgen geteilt werden** (z. B. „Versicherungsschutz:
Haftpflicht" bei drei Verträgen) — gleicher Matching-Algorithmus, neue
Gruppierungs-Sicht als eigener Nav-Punkt.

## Entwicklungsziel
- `core.FindDuplicateGroups(all)` — pure Gruppierung nach normalisiertem
  Attribut (gleiche Regeln wie `FindDuplicateAttributes`), Gruppen mit
  < 2 Contracts entfallen, determinierte Sortierung.
- `GET /api/duplicates` → `{"groups": [...]}` — dünner Handler.
- Frontend: Nav-Punkt „Duplikate" + View mit Gruppen und Contract-Links.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `internal/core/duplicate_report.go` (neu): `FindDuplicateGroups`
      (Normalisierung: Key case-insensitiv getrimmt; Wert typsensitiv —
      text case-insensitiv, number als Zahl, datum exakt; Typ muss
      stimmen; ungültige Attribute übersprungen; Contract pro Gruppe
      einmalig; Sortierung Key → Typ → Wert, Contracts nach ID)
- [x] `internal/adapters/httpapi/duplicates.go`: `handleDuplicateGroups`
      (`List(Filter{})` → `FindDuplicateGroups` → `{"groups": [...]}`)
- [x] `internal/adapters/httpapi/server.go`: Route
      `GET /api/duplicates` (requireAuth)
- [x] `web/src/lib/api.js`: `duplicateGroups()`
- [x] `web/src/lib/views/Duplicates.svelte` (neu, Muster `Stats.svelte`):
      Gruppen (Attribut-Header + Contract-Liste mit Link), leerer Zustand
- [x] `web/src/App.svelte`: Nav-Punkt „Duplikate" + Route `/duplicates`

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Nur **aktive** Verträge berücksichtigen; gekündigt/ausstehend ignorieren.
- [x] Matching identisch zu REQ-095: Key case-insensitiv, Wert
      typsensitiv normalisiert, Typ-Match nötig („10" text ≠ „10" number).
- [x] Gruppen mit < 2 Contracts existieren nicht.
- [x] Response deterministisch sortiert (Tests reproduzierbar).
- [x] Ohne Session → 401; leerer Bestand → `{"groups": []}`.
- [x] UI: Nav-Punkt sichtbar, Gruppen rendern, Klick öffnet den Vertrag;
      leerer Zustand ohne Fehler.
- [x] Alle Tests grün ohne externe Dienste; QA-Gate vollgrün.

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- `TestFindDuplicateGroupsBasic` — zwei aktive mit gleichem Text-Attribut
  → eine Gruppe, zwei Contracts (Reihenfolge nach ID)
- `TestFindDuplicateGroupsSingleExcluded` — eindeutiges Attribut → keine
  Gruppe; leerer Input → leer
- `TestFindDuplicateGroupsNormalization` — Key-Case („Schutz" = „schutz"),
  Number („10" = „10.0"), Datum exakt (1 vs. 2. Januar → getrennt),
  Typ-Mismatch (text „10" ≠ number „10")
- `TestFindDuplicateGroupsOnlyActive` — cancelled/pending ausgeschlossen
- `TestFindDuplicateGroupsDeterministic` — gleiche Eingaben → gleiche
  Gruppen-Reihenfolge (Key → Typ → Wert); Contract in mehreren Attributen
  → in mehreren Gruppen
- `TestDuplicateGroupsEndpoint` (httpapi) — 401 ohne Session; leer →
  `{"groups": []}`; zwei Seeds mit gleichem Attribut → eine Gruppe mit
  zwei Contracts