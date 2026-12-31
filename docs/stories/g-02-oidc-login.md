# Story G-02 — OIDC-Login (generisch, via Docker-Env)

Status: Erledigt
Traceability: Auth-Erweiterung → bestehender Login-Flow (auth.go) +
Session-Store. Nutzer-Entscheidung: generisch, beide Logins, PKCE.

## Definition
PactVault soll zusätzlich zum bisherigen Passwort-Login auch über **OpenID
Connect** authentifizieren können. Der OIDC-Client ist **generisch**
(Issuer URL + Client ID + Secret via Docker-Env) und funktioniert mit jedem
Provider (Keycloak, Authentik, Google, Azure AD, …). Der Fluss ist
**Authorization Code + PKCE**. Der bisherige **Passwort-Login bleibt** als
Fallback erhalten.

## Entwicklungsziel
- OIDC-Konfiguration via Env: `PACTVAULT_OIDC_ISSUER`,
  `PACTVAULT_OIDC_CLIENT_ID`, `PACTVAULT_OIDC_CLIENT_SECRET`,
  `PACTVAULT_OIDC_REDIRECT_URI`, `PACTVAULT_OIDC_SCOPES`.
- Zwei neue Endpoints:
  - `GET /api/auth/oidc/login` → Redirect zum Provider (AuthURLHandler)
  - `GET /api/auth/oidc/callback` → Code-Exchange + Session-Erzeugung
- Nach erfolgreichem OIDC-Login wird eine **PactVault-Session** erzeugt
  (wie beim Passwort-Login) — die App bleibt unverändert.
- SPA: "Mit OIDC anmelden"-Button auf dem Login-Screen (nur wenn OIDC
  konfiguriert ist).

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `internal/adapters/config/config.go` — OIDC-Felder + Env-Lesung
- [x] `internal/adapters/oidc/` — RelyingParty-Setup (zitadel/oidc, PKCE,
      Cookie-Handler) + Login/Callback-Handler
- [x] `internal/adapters/httpapi/oidc.go` — Endpoints + Session-Erzeugung
- [x] `internal/adapters/httpapi/oidc_test.go` — Handler-Tests (Fakes)
- [x] `internal/adapters/config/oidc_test.go` — Config-Tests
- [x] `web/src/lib/views/Login.svelte` — OIDC-Button
- [x] `web/src/lib/api.js` — oidcConfig + apiBase
- [x] `cmd/pactvault/main.go` — OIDC-Provider bauen + injizieren
- [x] `docker-compose.yml` — OIDC-Envvariablen

## Akzeptanzkriterien (prüft QA-Manager)
- [x] `go test ./...` grün (inkl. neuer OIDC-Tests)
- [x] gofmt/vet sauber
- [x] Ohne OIDC-Env: keine OIDC-Endpoints (503), Passwort-Login unverändert
- [x] Mit OIDC-Env: Login-Endpoint redirectet, Callback erzeugt Session

## Testkriterien
- [x] Unit-Tests für Config (OIDC-Felder)
- [x] Handler-Tests: OIDC deaktiviert → 503; aktiviert → Handler da
- [x] Callback-Test: Session-Cookie wird gesetzt

## Hinweise / Bekannte Grenzen
- OIDC-Provider ist **generisch** (Issuer + Client-ID + Secret via Env).
- **Authorization Code Flow mit PKCE** (zitadel/oidc/v3).
- Cookie-Handler-Key wird zufällig generiert → bei Neustart laufen laufende
  OIDC-Logins nicht mehr zu Ende (unkritisch, Nutzer loggt einfach neu).
- Der normale **Passwort-Login bleibt** als Fallback erhalten.
- E2E gegen echten Provider: vom Nutzer zu testen (Keycloak/Authentik/…).