# Story F-03 — Update-Check in der App

Status: Erledigt
Traceability: Erweiterung zu F-01/F-02 → Design §11 (API-Client)

## Definition
Die App erkennt neuere Versionen selbst: Sie fragt die GitHub-Releases des
öffentlichen Repo ab (`steuerlexi/pactvault` ist public → keine Token nötig),
zeigt bei neuerer Version einen Banner bzw. eine Settings-Sektion und öffnet
die Release-Seite zum Download. Reiner „Check + Hinweis" — die App installiert
nichts selbst.

## Entwicklungsziel
- Automatischer (gedrosselter) Check beim Login/Start + manueller Button in
  den Einstellungen („App & Update")
- Banner „🎉 vX.Y.Z verfügbar" mit „Herunterladen" (nativ: Browser-Plugin,
  Web: neuer Tab) und „Später" (pro Version wegklickbar, persistiert)
- Aktuelle Version sichtbar: Login-Footer + Einstellungen, Quelle
  `VERSION`-Datei (einzige Wahrheit, injiziert via Vite-Define)

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `VERSION` (Repo-Root) — einzige Quelle der Wahrheit (aktuell 1.0.2)
- [x] `web/vite.config.js` — `define: __APP_VERSION__` aus VERSION-Datei
- [x] `web/src/lib/version.js` — APP_VERSION-Export (Fallback 'dev')
- [x] `web/src/lib/update.js` — compareVersions (numerisch, v-Prefix, fehlende
      Segmente), fetchLatestRelease (wirft nie), checkForUpdate (6h-Cache,
      force-Modus), dismissUpdate, openRelease (Browser-Plugin nativ)
- [x] `web/src/App.svelte` — Banner + $effect-Check (beide Login-Pfade!)
- [x] `web/src/lib/views/Settings.svelte` — Sektion „App & Update"
- [x] `web/src/lib/views/Login.svelte` — Versions-Footer
- [x] `@capacitor/browser` in Root- UND web/package.json (cap sync registriert
      Plugin; Web-Build bündelt den Dynamic-Import chunk-geteilt)
- [x] `Dockerfile` — COPY VERSION in den Frontend-Stage (vite liest ../VERSION)
- [x] `android/app/build.gradle` — versionName aus VERSION-Datei, versionCode 2

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Playwright (gemockte GitHub-API), 12/12 Tests:
      Banner bei neuerem Release, Text korrekt, „Später" persistiert
      (Reload übersteht), Settings-Check zeigt verfügbar/neuester Stand/Fehler,
      kein Banner bei gleichem Release oder GitHub-Fehler (403)
- [x] compareVersions: 8/8 Node-Tests (v-Prefix, 1.10>1.9, fehlende Segmente)
- [x] APK: versionCode 2 / versionName 1.0.2 (aapt verifiziert)
- [x] Docker-Image baut und läuft mit Update-Funktion im Bundle

## Testkriterien
- [x] Node-Unitchecks compareVersions (kein JS-Test-Runner im Repo —
      konsistent zu F-01/F-02: Playwright + Skript-Checks)
- [x] `go test ./...` unverändert grün (Backend unberührt)

## Hinweise / Bekannte Grenzen
- GitHub-Rate-Limit ohne Token: 60 Requests/h pro IP — Auto-Check ist auf
  6 h gedrosselt; bei 403 zeigt die App eine neutrale Fehlermeldung.
- Repo wurde auf **public** gestellt (Entscheidung des Nutzers) — Voraussetzung
  für den tokenfreien API-Zugriff.
- Web-Version profitiert automatisch (gleicher Bundle); Docker-Update bleibt
  manueller Vorgang (Image neu bauen).