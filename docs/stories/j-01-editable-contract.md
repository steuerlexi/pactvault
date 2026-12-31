# Story J-01 — Vertrag direkt editierbar öffnen + Markdown-Editor

Status: Erledigt
Traceability: REQ-101, REQ-102 → Design §18

## Definition
Bisher öffnete ein Klick auf eine Vertrags-Kachel die **read-only**
Detail-Ansicht mit großen „Bearbeiten"/„Löschen"-Buttons; Bearbeiten war ein
separates Formular. Der Nutzer will: **Klick → Vertrag direkt editierbar
öffnen** (kein separater Bearbeiten-Schritt), und das Details-Feld soll ein
**guter Editor** sein (Markdown mit Live-Vorschau).

## Entwicklungsziel
- `/contract/{id}` rendert das Editier-Formular (statt der Detail-Ansicht);
  die read-only Detail-Ansicht entfällt.
- Details werden mit einem Markdown-Editor mit **Live-Vorschau** erfasst
  (Textarea links, gerenderte Vorschau rechts; auf schmalen Screens gestapelt).
- „Löschen" wird eine dezente Icon-Ikone im Header (kein prominenter Button).
- Alt-Link `/contract/{id}/edit` bleibt als Kompatibilität erhalten.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `web/src/lib/markdown-tools.js`: pure Toolbar-Transformationen
      (`wrapSelection`, `prefixLines`, `insertLink`) — keine DOM-Abhängigkeit
- [x] `web/src/lib/markdown-tools.test.js`: 9 Unit-Tests (`node --test`)
- [x] `web/src/lib/components/MarkdownEditor.svelte`: Textarea + Toolbar +
      Live-Vorschau via `marked` (bestehende Dependency), `$bindable()`-Value
- [x] `web/src/lib/views/ContractForm.svelte`: wird die Vertrag-Ansicht —
      `$effect`-Loading (statt `onMount`, sonst Stale-Content bei ID-Wechsel),
      MarkdownEditor statt Textarea, Duplikat-Hinweis (aus I-02) mit herein,
      dezentles Löschen, Header = Vertragsname, Speichern bleibt im View
      („✓ Gespeichert"-Feedback statt Navigation)
- [x] `web/src/App.svelte`: `/contract/{id}` → `ContractForm` (statt `Detail`);
      `Detail.svelte` gelöscht; `/contract/{id}/edit` → alias
- [x] Duplikat-Links als Hash-Links (`#/contract/{id}`)

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Klick auf Kachel öffnet den Vertrag direkt editierbar (kein
      „Bearbeiten"-Button mehr in der Ansicht)
- [x] Details-Editor: Tippen → Vorschau rendert live (H2, Liste, Fett)
- [x] Toolbar-Buttons (Fett/Kursiv/Code/H2/Liste/Zitat/Link) transformationieren
      die Auswahl korrekt (Unit-Tests 9/9)
- [x] Speichern bleibt im Editier-View und zeigt Feedback
- [x] Löschen nur über dezente Ikone im Header (mit Confirm)
- [x] `npm test` grün (16/16), `npm run build` ohne Fehler
- [x] Playwright-Smoke (12/12): Login → anlegen → Editor → Toolbar → speichern
      → Klick auf Kachel → direkt editierbar → Details persistiert