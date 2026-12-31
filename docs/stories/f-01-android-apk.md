# Story F-01 — Android-APK (Capacitor)

Status: Erledigt
Traceability: Erweiterung der Original-Requirements (Mobile App war Nicht-Ziel v1,
auf Kundenwunsch nachgereicht) → Design §11 (API-Client)

## Definition
Die bestehende Web-App wird per Capacitor als Android-APK-wrapper bereitgestellt.
Da der WebView keinen eigenen Server hat, wird die API-Base-URL konfigurierbar
(Einstellungen + localStorage) und die Backend-Auth um Bearer-Token + CORS
ergänzt, damit der WebView cross-origin mit dem Server sprechen kann.

## Entwicklungsziel
`./gradlew assembleDebug`produziert eine installierbare Debug-APK
(`android/app/build/outputs/apk/debug/app-debug.apk`), die sich gegen einen
beliebigen PactVault-Server (z.B. Docker auf dem NAS) einloggen und alle
Funktionen (CRUD, Kategorien, Statistik, Import/Export) nutzen kann.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `capacitor.config.json` — appId `com.pactvault.app`, webDir `web/dist`
- [x] Root-`package.json` + `@capacitor/cli`, `@capacitor/core`, `@capacitor/android`
- [x] `android/` — generiertes Capacitor-Projekt (SDK android-34, Java 21)
- [x] `internal/adapters/httpapi/cors.go` — CORS-Middleware (Origin-Spiegelung, Credentials, Preflight)
- [x] `internal/adapters/httpapi/auth.go` — Login liefert Token im Body; Logout akzeptiert Bearer
- [x] `internal/adapters/httpapi/middleware.go` — requireAuth: Bearer ODER Cookie
- [x] `web/src/lib/api.js` — Base-URL aus localStorage + Authorization-Header
- [x] `web/src/lib/views/Login.svelte` / `App.svelte` — Token speichern/löschen
- [x] `web/src/lib/views/Settings.svelte` — Server-URL-Feld (Android)

## Akzeptanzkriterien (prüft QA-Manager)
- [x] APK baut (`assembleDebug` BUILD SUCCESSFUL, ~4 MB)
- [x] Login liefert Token; geschützte Endpoints mit `Authorization: Bearer` → 200
- [x] Ohne Token/Cookie → 401; nach Logout (auch per Bearer) → 401
- [x] OPTIONS-Preflight → 204 mit CORS-Headern; ohne Origin keine CORS-Header
- [x] Web-Version unverändert funktionsfähig (Cookie-Auth bleibt)
- [x] Server-URL in Einstellungen setzbar (localStorage `pactvault-api-base`)

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [x] `token_auth_test.go`: Bearer gültig/ungültig, Bearer-before-Cookie,
      Login-Body-Token, Logout-Bearer, CORS-Header, Preflight, ohne Origin
- [x] `go test ./...` grün