package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"

	"github.com/zitadel/oidc/v3/pkg/oidc"
)

// OIDCProvider ist das Interface, das der OIDC-Adapter erfüllt. Wird für
// Tests gefaket (siehe oidc_test.go).
type OIDCProvider interface {
	// LoginHandler liefert den Handler, der zum Provider redirectet.
	LoginHandler(stateFn func() string) http.HandlerFunc
	// CallbackHandler liefert den Handler für den Code-Exchange.
	CallbackHandler(onSuccess func(w http.ResponseWriter, r *http.Request, claims *oidc.IDTokenClaims)) http.HandlerFunc
}

// handleOIDCLogin leitet zum OIDC-Provider weiter (Authorization Code Flow).
func (s *Server) handleOIDCLogin(w http.ResponseWriter, r *http.Request) {
	if s.oidc == nil {
		writeError(w, http.StatusServiceUnavailable, "oidc nicht konfiguriert")
		return
	}
	s.oidc.LoginHandler(newOIDCState)(w, r)
}

// handleOIDCCallback verarbeitet den Redirect vom Provider: Code-Exchange,
// ID-Token-Validierung, dann PactVault-Session erzeugen + Redirect auf die App.
func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	if s.oidc == nil {
		writeError(w, http.StatusServiceUnavailable, "oidc nicht konfiguriert")
		return
	}
	s.oidc.CallbackHandler(func(w http.ResponseWriter, r *http.Request, claims *oidc.IDTokenClaims) {
		// Bei erfolgreichem OIDC-Login: PactVault-Session erzeugen (wie beim
		// Passwort-Login) und Cookie setzen.
		token, err := newToken()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "session fehlgeschlagen")
			return
		}
		expiry := s.clock.Now().Add(sessionTTL)
		if err := s.sessions.Create(token, expiry); err != nil {
			writeError(w, http.StatusInternalServerError, "session fehlgeschlagen")
			return
		}
		setSessionCookie(w, r, token, expiry)
		// Redirect auf die App (SPA).
		http.Redirect(w, r, "/", http.StatusFound)
	})(w, r)
}

// handleOIDCConfig liefert der SPA Info, ob OIDC aktiv ist.
func (s *Server) handleOIDCConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"enabled": s.oidc != nil})
}

// newOIDCState erzeugt einen zufälligen State-Wert (CSRF-Schutz).
func newOIDCState() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "fallback-state"
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
