# Story I-02 — Vertrag-Attribute: Frontend (Editor + Detail + Duplikat-Hinweis)

Status: Erledigt
Traceability: REQ-093, REQ-095, REQ-096 → Design §16

## Definition
Das Frontend macht die neuen Vertrag-Attribute bedienbar: Im Contract-Formular
lässt sich pro Attribut Typ (Text/Zahl/Datum), Schlüssel und Wert erfassen
(bekannte Schlüssel als Auto-Vervollständigung). Im Detail-View werden die
Attribute angezeigt und — falls vorhanden — ein Duplikat-Hinweis auf andere
aktive Verträge mit mindestens gleichem Attribut (z. B. doppelter
Versicherungsschutz) inklusive klickbarer Links.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `web/src/lib/api.js`: `contractDuplicates(id)` → `GET /contracts/{id}/duplicates`
- [x] `web/src/lib/format.js`: `formatAttrValue(a)` (Zahl → de-DE, Datum → formatDate, Text roh)
- [x] `web/src/lib/views/ContractForm.svelte`: Attribut-Editor (Zeilen mit Typ-Select,
      Schlüssel-Input mit `datalist` bekannter Schlüssel, typgerechter Wert-Input,
      Hinzufügen/Entfernen); leere Zeilen werden beim Speichern verworfen
- [x] `web/src/lib/views/Detail.svelte`: Attribut-Liste + Duplikat-Sektion
      (gemergte Matches mit Link auf den Treffer-Vertrag)
- [x] `web/src/lib/views/Detail.svelte`: Laden als `$effect` (statt `onMount`), damit
      der Inhalt bei ID-Wechsel ohne Component-Remount neu geladen wird
- [x] Wire-Format-Fix (im Scope der Tests): `core.AttributeMatch` braucht JSON-Tags
      `attribute`/`contracts` (klein); httpapi-Test prüft das Wire-Format explizit

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Formular: Attribute anlegen/ändern/löschen, Typ wechselt den Wert-Input
- [x] Detail: Attribute sichtbar, typgerecht formatiert
- [x] Detail: Duplikat-Hinweis nur bei echten Treffern, Link navigiert zum Treffer
- [x] Navigation zwischen zwei Verträgen (Duplikat-Link) lädt korrekte Daten (kein Stale-Content)
- [x] `go test ./...` grün, gofmt/vet sauber; `npm run build` ohne Fehler

## Testkriterien
- [x] Go: httpapi-Test prüft Wire-Keys `attribute`/`contracts` (klein) — Regressionsschutz
      für den JSON-Tag-Fix
- [x] Playwright-Smoke (`/tmp/opencode/pw-i02.mjs`): Login → Vertrag A mit Attribut →
      Detail zeigt Attribut → Vertrag B gleiches (case-insensitives) Attribut →
      Duplikat-Hinweis zeigt B → Duplikat-Link navigiert zu B. **7/7 PASS**
- [x] Playwright-Regression H-01 (Icons) bleibt grün: **11/11 PASS**

## Umsetzungs-Notizen
- **Stale-Content-Bug gefunden & behoben:** Svelte 5 reused die `Detail`-Instanz beim
  Wechsel innerhalb desselben Router-Zweigs (`/contract/9` → `/contract/10`); `onMount`
  läuft nur einmal, daher blieben alte Daten hängen. Ein `key={contractId}` auf der
  Component erzwang keinen Remount → Lösung: Laden in `$effect` mit `cancelled`-Flag
  (Race-Schutz bei schnellem Wechsel). `App.svelte` bleibt unverändert.
- **Wire-Format:** `AttributeMatch` wurde initially ohne JSON-Tags serialisiert
  (Großbuchstaben `Attribute`/`Contracts`); Frontend erwartet aber klein. Fix +
  expliziter Test, damit das nicht erneut passiert.
- **Datalist:** bekannte Schlüssel werden aus allen Verträgen gesammelt
  (`localeCompare`-sortiert) als Auto-Vervollständigungs-Vorschlag angezeigt.