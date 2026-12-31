// Package httpapi baut den HTTP-Server (Routing, JSON, Middleware).
// Routing nutzt nur net/http (Go ≥1.22 ServeMux mit Method-Patterns).
package httpapi

import (
	"net/http"

	"github.com/steuerlexi/pactpilot/internal/adapters/config"
	"github.com/steuerlexi/pactpilot/internal/core"
)

// SessionCookieName ist der Name des Session-Cookies (REQ-041).
const SessionCookieName = "pactpilot_session"

// Server bündelt Abhängigkeiten und baut den Route-Handler.
type Server struct {
	cfg      config.Config
	sessions core.SessionStore
	clock    core.Clock
	verifier PasswordVerifier
}

// New erzeugt einen Server. Repos und Notifier folgen in B-02/D-03.
func New(cfg config.Config, sessions core.SessionStore, clock core.Clock, verifier PasswordVerifier) *Server {
	return &Server{cfg: cfg, sessions: sessions, clock: clock, verifier: verifier}
}

// Handler liefert den vollständigen HTTP-Handler (Routen + Middleware).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Öffentlich (ohne Auth)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

	// Geschützte Routen folgen in B-02+ (CRUD, Stats, Import/Export),
	// gewrappt mit s.requireAuth(...).

	return mux
}

// handleHealth antwortet mit 200 (REQ-082).
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
