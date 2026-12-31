# Story F-04 — APK-Update: direkter Download aus dem GitHub-Release

Status: Erledigt
Traceability: REQ-099, REQ-100 → Design §17

## Definition
Der bestehende Update-Check (F-03) öffnet nur die GitHub-Release-**Seite**.
F-04 macht daraus eine echte Update-Möglichkeit: Die app erkennt das APK-Asset
des neuesten Releases und bietet einen „APK laden"-Button, der den Download im
System-Browser (Android) bzw. neuen Tab (Web) startet — von dort landet die
neue APK beim Nutzer zum Installieren (Sideload).

## Entwicklungsziel
- Banner + Einstellungen zeigen bei verfügbarem Update „📥 APK laden" und
  öffnen dabei direkt das APK (nicht mehr nur die Release-Seite).
- Gibt es in der Release kein APK-Asset, greift der Fallback auf die
  Release-Seite (altes Verhalten).
- Reine Frontend-Änderung in `web/src/lib/update.js` + den beiden Views;
  keine neuen Dependencies, kein nativer Code.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `web/src/lib/update.js`: `pickApkAsset(assets)` (pure) — findet das
      `.apk`-Asset (Endung case-insensitiv, bevorzugt Name mit „PactVault"),
      liefert `{ name, url }` oder `null`
- [x] `web/src/lib/update.js`: `fetchLatestRelease()` hängt `apkName`/`apkUrl`
      an; `buildResult()` reicht sie durch
- [x] `web/src/lib/update.js`: `openExternal(url)` (Android → Browser-Plugin,
      Web → neuer Tab); `openRelease` bleibt Kompatibilitäts-Alias
- [x] `web/src/App.svelte`: Banner — „📥 APK laden" (→ `apkUrl`) +
      „Release-Notes" (→ Release-Seite), Fallback „Herunterladen"
- [x] `web/src/lib/views/Settings.svelte`: „verfügbar"-Zustand — „📥 APK
      herunterladen" (→ `apkUrl`) + „Release-Notes"
- [x] `web/package.json`: `npm test` → `node --test` (Node-Built-in-Runner)

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Bei Update + vorhandenem APK: Banner & Einstellungen zeigen „APK laden"
- [x] Button öffnet die APK-Download-URL (Android: System-Browser, Web: Tab)
- [x] Ohne APK-Asset in der Release: Fallback auf die Release-Seite
- [x] `npm test` grün (7/7), `npm run build` ohne Fehler

## Testkriterien (müssen VOR Implementierung existieren)
- [x] `web/src/lib/update.test.js` (Node-Built-in-Runner, keine externen Deps):
      - `pickApkAsset`: findet `.apk`, bevorzugt „PactVault", kein `.apk`→null,
        Asset ohne Download-URL→null
      - `fetchLatestRelease`: extrahiert `apkUrl`/`apkName` aus einem gestubbten
        GitHub-Release; Netzwerkfehler→null (wirft nie)
      - `compareVersions`: Regression
- [x] `go test ./...` bleibt grün (keine Go-Änderung in F-04)

## Umsetzungs-Notizen
- **Kein nativer Installer:** bewusst kein Kotlin-Plugin / „Unbekannte Apps
  installieren"-Recht — der Weg über den System-Browser ist der robuste,
  bekannte Sideload-Flow (Download → Antippen → Installer).
- **GitHub-API:** `/releases/latest` liefert `assets[]` mit
  `browser_download_url`; CORS wird von `api.github.com` mit `*` beantwortet,
  also auch aus der WebView (`https://localhost`) aufrufbar.
- **Web vs. Android:** derselbe Codepfad. Im Web ist „APK laden" harmlos
  (lädt die APK-Datei), unter Android öffnet der System-Browser den Download.