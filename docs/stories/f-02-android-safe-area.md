# Story F-02 — Android Safe Area + Nav-Overflow

Status: Erledigt
Traceability: Bugfix zu F-01 (Android-APK) → Design §11

## Definition
Ab Android 15 (targetSdk 35) erzwingt das System Edge-to-Edge: Inhalte
zeichnen unter die Statusleiste. Die App zeigte den Header ohne Offset
(Status-Icons überlagerten „PactVault"/Tabs), und auf schmalen Displays
wurde die rechte Nav („Einstellungen"/„Abmelden") abgeschnitten.

## Entwicklungsziel
Header respektiert die Safe-Area-Insets (Statusleiste oben, Geste
Navigationsleiste unten); die Topbar bricht auf schmalen Displays in zwei
Zeilen um, alle Tabs bleiben erreichbar.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `web/index.html` + `web/dist/index.html` — `viewport-fit=cover` im Viewport-Meta
      (Voraussetzung damit `env(safe-area-inset-*)` im WebView Werte liefert)
- [x] `web/src/App.svelte` — `.topbar` padding-top inkl. `env(safe-area-inset-top)`
- [x] `web/src/App.svelte` — `main` padding-bottom inkl. `env(safe-area-inset-bottom)`
- [x] `web/src/App.svelte` — Media-Query ≤ 640px: Nav in zweite Zeile
      (`flex-wrap`, `overflow-x: auto`), „Abmelden" rechts

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Playwright 360×740: alle Nav-Buttons + Logout innerhalb der Viewport-Breite,
      Topbar 87px (zweizeilig)
- [x] Web-Version unverändert auf Desktop (Media-Query greift nur ≤ 640px)
- [x] APK neu gebaut (`assembleDebug` BUILD SUCCESSFUL)

## Testkriterien
- [x] Manuell: Playwright-Screenshot + `getBoundingClientRect`-Check
- [x] `env()`-Insets selbst nicht headless testbar (Braucht Gerät mit Notch/Statusleiste);
      Standard-Verhalten dokumentiert (Chromium ≥ 140 liefert korrekte Werte bei
      `viewport-fit=cover`, Capacitor-Doku SystemBars/Android-Note)