package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/steuerlexi/pactpilot/internal/adapters/config"
	"github.com/steuerlexi/pactpilot/internal/core/fakes"
)

// fakeVerifier ist ein PasswordVerifier für Tests.
type fakeVerifier struct {
	configured bool
	password   string
}

func (v fakeVerifier) Configured() bool      { return v.configured }
func (v fakeVerifier) Verify(pw string) bool { return v.configured && pw == v.password }

func TestHealthz(t *testing.T) {
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{})
	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("erwartet 200, bekam %d", rec.Code)
	}
	if rec.Body.Len() == 0 {
		t.Error("erwartet Body")
	}
}

func TestAuthMiddlewareBlocks(t *testing.T) {
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{})

	protected := srv.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Ohne Cookie → 401
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, httptest.NewRequest("GET", "/protected", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("ohne Session: erwartet 401, bekam %d", rec.Code)
	}

	// Mit gültigem Cookie → 200
	_ = store.Create("valid-token", now.Add(time.Hour))
	req := httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "valid-token"})
	rec2 := httptest.NewRecorder()
	protected.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusOK {
		t.Errorf("mit Session: erwartet 200, bekam %d", rec2.Code)
	}
}

func TestAuthMiddlewareExpired(t *testing.T) {
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{})

	protected := srv.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	_ = store.Create("expired", now.Add(-time.Hour)) // bereits abgelaufen
	req := httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "expired"})
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("abgelaufen: erwartet 401, bekam %d", rec.Code)
	}
}
