package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

func TestLoginSuccess(t *testing.T) {
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{configured: true, password: "geheim"})

	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"password":"geheim"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == SessionCookieName {
			session = c
		}
	}
	if session == nil || session.Value == "" {
		t.Fatal("erwartet Session-Cookie")
	}
	if !session.HttpOnly {
		t.Error("erwartet HttpOnly")
	}
	if session.SameSite != http.SameSiteLaxMode {
		t.Error("erwartet SameSite=Lax")
	}
	if !store.Valid(session.Value, now) {
		t.Error("erwartet gültige Session im Store")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{configured: true, password: "geheim"})
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"password":"falsch"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("erwartet 401, bekam %d", rec.Code)
	}
}

func TestLoginNotConfigured(t *testing.T) {
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{configured: false})
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"password":"x"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("erwartet 503, bekam %d", rec.Code)
	}
}

func TestLoginInvalidJSON(t *testing.T) {
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{configured: true, password: "x"})
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`kein json`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("erwartet 400, bekam %d", rec.Code)
	}
}

func TestLogout(t *testing.T) {
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{})

	_ = store.Create("tok", now.Add(time.Hour))
	req := httptest.NewRequest("POST", "/api/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "tok"})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("erwartet 200, bekam %d", rec.Code)
	}
	if store.Valid("tok", now) {
		t.Error("erwartet Session nach Logout ungültig")
	}
}
