package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"
)

// PasswordVerifier prüft das Login-Passwort (implementiert von auth.Verifier).
type PasswordVerifier interface {
	Verify(password string) bool
	Configured() bool
}

// sessionTTL ist die Gültigkeit einer Session (REQ-041).
const sessionTTL = 30 * 24 * time.Hour

// handleLogin prüft das Passwort und legt eine Session an (REQ-040, REQ-041).
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if s.verifier == nil || !s.verifier.Configured() {
		writeError(w, http.StatusServiceUnavailable,
			"kein Passwort konfiguriert — PACTVAULT_PASSWORD oder PACTVAULT_PASSWORD_HASH setzen")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Anfrage")
		return
	}
	if !s.verifier.Verify(body.Password) {
		writeError(w, http.StatusUnauthorized, "falsches Passwort")
		return
	}
	token, err := newToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Token konnte nicht erzeugt werden")
		return
	}
	expiry := s.clock.Now().Add(sessionTTL)
	if err := s.sessions.Create(token, expiry); err != nil {
		writeError(w, http.StatusInternalServerError, "Session konnte nicht angelegt werden")
		return
	}
	setSessionCookie(w, r, token, expiry)
	// Token zusätzlich im Body zurückgeben — die Android-App (WebView) kann
	// Cross-Origin-Cookies (SameSite=Lax) nicht senden und nutzt stattdessen
	// den Authorization-Header (siehe requireAuth).
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "token": token})
}

// handleLogout beendet die Session (REQ-041).
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	// Token aus Header ODER Cookie entfernen.
	if token := bearerToken(r); token != "" {
		s.sessions.Delete(token)
	} else if cookie, err := r.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		s.sessions.Delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
		Secure:   requestIsSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// setSessionCookie setzt das Session-Cookie (httpOnly, SameSite=Lax, Secure
// je nach Request).
func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, expiry time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Expires:  expiry,
		Path:     "/",
		HttpOnly: true,
		Secure:   requestIsSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// requestIsSecure meldet, ob der Request über TLS oder X-Forwarded-Proto:https
// (Reverse-Proxy) Came.
func requestIsSecure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return r.Header.Get("X-Forwarded-Proto") == "https"
}

// newToken erzeugt ein kryptografisch sicheres Zufalls-Token.
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// bearerToken extrahiert das Token aus dem Authorization-Header
// (Format: "Bearer <token>"). Liefert "" wenn keiner gesetzt ist.
func bearerToken(r *http.Request) string {
	const prefix = "Bearer "
	h := r.Header.Get("Authorization")
	if len(h) > len(prefix) && h[:len(prefix)] == prefix {
		return h[len(prefix):]
	}
	return ""
}
