package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// ---- Bearer-Token (Android-App, cross-origin ohne Cookies) ----

func doBearer(t *testing.T, srv *Server, token, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)
	return rec
}

func TestAuthBearerToken(t *testing.T) {
	srv, _, _ := testServer(t)
	rec := doBearer(t, srv, "tok", "GET", "/api/contracts", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAuthBearerInvalidToken(t *testing.T) {
	srv, _, _ := testServer(t)
	rec := doBearer(t, srv, "falsch", "GET", "/api/contracts", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("erwartet 401, bekam %d", rec.Code)
	}
}

func TestAuthBearerPreferredOverCookie(t *testing.T) {
	// Gültiges Bearer-Token + ungültiges Cookie → muss trotzdem funktionieren.
	srv, _, _ := testServer(t)
	r := httptest.NewRequest("GET", "/api/contracts", nil)
	r.Header.Set("Authorization", "Bearer tok")
	r.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "muell"})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Errorf("erwartet 200, bekam %d", rec.Code)
	}
}

func TestLoginReturnsToken(t *testing.T) {
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{configured: true, password: "geheim"})

	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"password":"geheim"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ungültiges JSON: %v", err)
	}
	token, _ := body["token"].(string)
	if token == "" {
		t.Fatal("erwartet token im Login-Body")
	}
	if !store.Valid(token, now) {
		t.Error("erwartet gültige Session im Store")
	}
}

func TestLogoutBearerToken(t *testing.T) {
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{})
	_ = store.Create("tok", now.Add(time.Hour))

	rec := doBearer(t, srv, "tok", "POST", "/api/auth/logout", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	if store.Valid("tok", now) {
		t.Error("erwartet Session nach Logout ungültig")
	}
}

// ---- CORS (Android-App läuft auf capacitor://localhost) ----

func TestCORSHeadersOnAPIResponse(t *testing.T) {
	srv, _, _ := testServer(t)
	r := httptest.NewRequest("GET", "/healthz", nil)
	r.Header.Set("Origin", "capacitor://localhost")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)

	h := rec.Header()
	if h.Get("Access-Control-Allow-Origin") != "capacitor://localhost" {
		t.Errorf("erwartet ACAO, bekam %q", h.Get("Access-Control-Allow-Origin"))
	}
	if h.Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("erwartet Allow-Credentials=true, bekam %q", h.Get("Access-Control-Allow-Credentials"))
	}
	if h.Get("Vary") != "Origin" {
		t.Errorf("erwartet Vary: Origin, bekam %q", h.Get("Vary"))
	}
}

func TestCORSPreflight(t *testing.T) {
	srv, _, _ := testServer(t)
	r := httptest.NewRequest("OPTIONS", "/api/contracts", nil)
	r.Header.Set("Origin", "capacitor://localhost")
	r.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)

	if rec.Code != http.StatusNoContent {
		t.Errorf("erwartet 204, bekam %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("erwartet Allow-Methods-Header")
	}
}

// Regression: Die Android-App sendet das Session-Token als Authorization-Header.
// Fehlt der Header in Access-Control-Allow-Headers, scheitert der CORS-Preflight
// und jeder Request nach dem Login mit "Failed to fetch".
func TestCORSPreflightAllowsAuthorizationHeader(t *testing.T) {
	srv, _, _ := testServer(t)
	r := httptest.NewRequest("OPTIONS", "/api/contracts", nil)
	r.Header.Set("Origin", "capacitor://localhost")
	r.Header.Set("Access-Control-Request-Method", "GET")
	r.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)

	if rec.Code != http.StatusNoContent {
		t.Errorf("erwartet 204, bekam %d", rec.Code)
	}
	allow := rec.Header().Get("Access-Control-Allow-Headers")
	if !strings.Contains(strings.ToLower(allow), "authorization") {
		t.Errorf("Allow-Headers enthält kein Authorization, bekam %q", allow)
	}
}

func TestCORSWithoutOriginNoHeaders(t *testing.T) {
	srv, _, _ := testServer(t)
	r := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)

	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("ohne Origin keine ACAO erwartet")
	}
}
