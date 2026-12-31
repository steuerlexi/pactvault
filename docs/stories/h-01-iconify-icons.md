# Story H-01 — Iconify-Icons (Picker + Rendering)

Status: Erledigt

## Definition
Kategorien und Verträge sollen statt nur Emoji-Icons/URL-Logos auch
**Iconify-Icons** (`prefix:name`, z.B. `mdi:netflix`) nutzen können —
inkl. Markenlogos (Netflix, Spotify, …). Quelle: **Iconify**
(api.iconify.design, kostenlos, CORS-offen, ohne Key). Rendering über die
Web-Component `iconify-icon` (lädt SVGs on-demand vom CDN).

## Entwicklung
- `web/src/lib/icons.js` — `searchIcons(query, limit)` (Iconify-Such-API,
  10-Min-Cache, wirft nie) + `isIconName(value)` (`prefix:name`-Check).
- `web/src/lib/components/Icon.svelte` — rendert `iconify-icon` für
  Icon-Namen, Emoji/Text-Fallback für Bestandsdaten.
- `web/src/lib/components/IconPicker.svelte` — Such-UI (debounced,
  Icon-Grid, Auswahl, Entfernen).
- Settings: Kategorie-Icon-Feld → Textfeld + Preview + Picker-Toggle.
- ContractForm: Logo-Feld akzeptiert jetzt URL **oder** Icon-Name;
  Picker + **Auto-Vorschläge** beim Tippen des Anbieters.
- ContractTile/Detail: `isIconName`-Dispatch — Icon-Name → `<Icon>`,
  URL → `<img>` (Bestandslogos bleiben kompatibel).

## Akzeptanzkriterien
- [x] Ohne Iconify (offline): Suche liefert leere Liste, UI bricht nicht.
- [x] Bestandsdaten (Emoji-Kategorien, URL-Logos) werden unverändert gerendert.
- [x] Picker-Suchergebnisse sind klickbar und werden übernommen.
- [x] Anbieter-Tipp erzeugt Icon-Vorschläge (debounced, nur wenn kein
      Icon-Name gesetzt ist).
- [x] `npm run build` grün, kein Backend-Change (Strings werden schon
      gespeichert).

## Testkriterien
- [x] Build + Bundle enthält `iconify-icon`.
- [x] Playwright-Smoke: Picker-Suche „netflix" → `mdi:netflix` auswählbar,
      Icon rendert SVG; Kategorie mit Emoji-Icon rendert Text.

## Hinweise / Grenzen
- Icons werden **on-demand vom CDN** geladen (api.iconify.design /
  cdn.jsdelivr.net) — ohne Internet keine SVGs (Emoji-Fallback bleibt).
- Kategorien-Icons sind Freitext: Emojis und Icon-Namen gemischt möglich.