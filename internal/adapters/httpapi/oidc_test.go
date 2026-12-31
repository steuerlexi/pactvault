package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zitadel/oidc/v3/pkg/oidc"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// fakeOIDCProvider ist ein OIDCProvider für Tests.
type fakeOIDCProvider struct {
	loginCalled    bool
	callbackCalled bool
}

func (f *fakeOIDCProvider) LoginHandler(stateFn func() string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.loginCalled = true
		w.WriteHeader(http.StatusFound)
	}
}

func (f *fakeOIDCProvider) CallbackHandler(onSuccess func(w http.ResponseWriter, r *http.Request, claims *oidc.IDTokenClaims)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.callbackCalled = true
		// Simuliere erfolgreichen Exchange → Session wird erzeugt.
		onSuccess(w, r, &oidc.IDTokenClaims{Subject: "user-123"})
	}
}

func TestOIDC_Disabled(t *testing.T) {
	// Kein OIDC-Provider → Endpoints liefern 503.
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{})

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/auth/oidc/login", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("oidc login ohne provider: erwartet 503, bekam %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec2, httptest.NewRequest("GET", "/api/auth/oidc/config", nil))
	if rec2.Code != http.StatusOK {
		t.Errorf("oidc config: erwartet 200, bekam %d", rec2.Code)
	}
	if strings.TrimSpace(rec2.Body.String()) != `{"enabled":false}` {
		t.Errorf("oidc config body: %q", rec2.Body.String())
	}
}

func TestOIDC_Enabled(t *testing.T) {
	provider := &fakeOIDCProvider{}
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{}).
		WithOIDC(provider)

	// Login-Endpoint → 302 (Redirect zum Provider).
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/auth/oidc/login", nil))
	if rec.Code != http.StatusFound {
		t.Errorf("oidc login: erwartet 302, bekam %d", rec.Code)
	}
	if !provider.loginCalled {
		t.Error("login handler wurde nicht aufgerufen")
	}

	// Config-Endpoint → enabled:true.
	rec2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec2, httptest.NewRequest("GET", "/api/auth/oidc/config", nil))
	if strings.TrimSpace(rec2.Body.String()) != `{"enabled":true}` {
		t.Errorf("oidc config body: %q", rec2.Body.String())
	}
}

func TestOIDC_CallbackCreatesSession(t *testing.T) {
	provider := &fakeOIDCProvider{}
	store := fakes.NewFakeSessionStore()
	srv := New(config.Config{}, store, fakes.NewFakeClock(time.Now()), fakeVerifier{}).
		WithOIDC(provider)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/auth/oidc/callback?code=abc&state=xyz", nil)
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("callback: erwartet 302 (redirect auf /), bekam %d", rec.Code)
	}
	if !provider.callbackCalled {
		t.Error("callback handler wurde nicht aufgerufen")
	}
	// Session-Cookie sollte gesetzt sein.
	cookies := rec.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == SessionCookieName && c.Value != "" {
			found = true
		}
	}
	if !found {
		t.Error("session cookie wurde nicht gesetzt")
	}
}
