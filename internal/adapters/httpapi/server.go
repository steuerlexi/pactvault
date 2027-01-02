// Package httpapi baut den HTTP-Server (Routing, JSON, Middleware).
// Routing nutzt nur net/http (Go ≥1.22 ServeMux mit Method-Patterns).
package httpapi

import (
	"io/fs"
	"net/http"
	"sync"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core"
)

// SessionCookieName ist der Name des Session-Cookies (REQ-041).
const SessionCookieName = "pactvault_session"

// Deps bündelt die fachlichen Abhängigkeiten (Repos, Notifier).
// Nicht gesetzte Felder deaktivieren die zugehörigen Routen.
type Deps struct {
	Contracts  core.ContractRepo
	Categories core.CategoryRepo
	Notifier   core.Notifier
	// CalendarSync ist der optionale Kalender-Sync (Phase M, REQ-113).
	// Nil oder nicht konfiguriert → Kalender-Routen liefern 503.
	CalendarSync CalendarSyncer
	// Dateianhänge (Phase N, REQ-117). Nil → Anhang-Routen liefern 503.
	Attachments core.AttachmentRepo
	Files       core.FileStore
	MaxUploadMB int
}

// Server bündelt Abhängigkeiten und baut den Route-Handler.
type Server struct {
	cfg      config.Config
	sessions core.SessionStore
	clock    core.Clock
	verifier PasswordVerifier
	deps     Deps
	oidc     OIDCProvider // nil → OIDC deaktiviert (Story G-02)
	staticFS fs.FS        // eingebettetes Frontend (nil → keine SPA-Routen)

	// Kalender-Sync-Status (REQ-114), in-memory.
	calMu         sync.Mutex
	calLastSync   time.Time
	calLastResult string
}

// New erzeugt einen Server.
func New(cfg config.Config, sessions core.SessionStore, clock core.Clock, verifier PasswordVerifier) *Server {
	return &Server{cfg: cfg, sessions: sessions, clock: clock, verifier: verifier}
}

// WithDeps setzt die fachlichen Abhängigkeiten und gibt den Server zurück
// (fluent, damit Tests/New unverändert bleiben).
func (s *Server) WithDeps(d Deps) *Server {
	s.deps = d
	return s
}

// WithStatic setzt das eingebettete Frontend-Dateisystem (fluent).
func (s *Server) WithStatic(f fs.FS) *Server {
	s.staticFS = f
	return s
}

// WithOIDC setzt den OIDC-Provider (fluent). nil → OIDC deaktiviert.
func (s *Server) WithOIDC(p OIDCProvider) *Server {
	s.oidc = p
	return s
}

// Handler liefert den vollständigen HTTP-Handler (Routen + Middleware).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Öffentlich (ohne Auth)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

	// OIDC (Story G-02) — öffentlich (Login-Flow), Config für die SPA.
	mux.HandleFunc("GET /api/auth/oidc/login", s.handleOIDCLogin)
	mux.HandleFunc("GET /api/auth/oidc/callback", s.handleOIDCCallback)
	mux.HandleFunc("GET /api/auth/oidc/config", s.handleOIDCConfig)

	// Geschützt (Session nötig, REQ-042)
	mux.Handle("GET /api/contracts", s.requireAuth(http.HandlerFunc(s.handleListContracts)))
	mux.Handle("POST /api/contracts", s.requireAuth(http.HandlerFunc(s.handleCreateContract)))
	mux.Handle("GET /api/contracts/{id}", s.requireAuth(http.HandlerFunc(s.handleGetContract)))
	mux.Handle("PUT /api/contracts/{id}", s.requireAuth(http.HandlerFunc(s.handleUpdateContract)))
	mux.Handle("DELETE /api/contracts/{id}", s.requireAuth(http.HandlerFunc(s.handleDeleteContract)))
	mux.Handle("GET /api/contracts/{id}/duplicates", s.requireAuth(http.HandlerFunc(s.handleContractDuplicates)))
	mux.Handle("GET /api/duplicates", s.requireAuth(http.HandlerFunc(s.handleDuplicateGroups)))

	// Dateianhänge (Phase N, REQ-117)
	mux.Handle("GET /api/contracts/{id}/attachments", s.requireAuth(http.HandlerFunc(s.handleListAttachments)))
	mux.Handle("POST /api/contracts/{id}/attachments", s.requireAuth(http.HandlerFunc(s.handleUploadAttachment)))
	mux.Handle("GET /api/attachments/{id}", s.requireAuth(http.HandlerFunc(s.handleDownloadAttachment)))
	mux.Handle("DELETE /api/attachments/{id}", s.requireAuth(http.HandlerFunc(s.handleDeleteAttachment)))

	// Import/Export
	mux.Handle("GET /api/contracts/export.csv", s.requireAuth(http.HandlerFunc(s.handleExportCSV)))
	mux.Handle("GET /api/contracts/export.json", s.requireAuth(http.HandlerFunc(s.handleExportJSON)))
	mux.Handle("POST /api/contracts/import", s.requireAuth(http.HandlerFunc(s.handleImport)))

	mux.Handle("GET /api/categories", s.requireAuth(http.HandlerFunc(s.handleListCategories)))
	mux.Handle("POST /api/categories", s.requireAuth(http.HandlerFunc(s.handleCreateCategory)))

	mux.Handle("GET /api/stats", s.requireAuth(http.HandlerFunc(s.handleStats)))

	// Google Kalender (Phase M, REQ-113/114)
	mux.Handle("GET /api/calendar/status", s.requireAuth(http.HandlerFunc(s.handleCalendarStatus)))
	mux.Handle("POST /api/calendar/sync", s.requireAuth(http.HandlerFunc(s.handleCalendarSync)))

	// MCP-Zugriff für KI-Clients (Story G-01) — Streamable-HTTP-Transport,
	// Auth via statischer MCP-Token oder Session (siehe requireMCPAuth).
	mux.Handle("/mcp", s.mcpHandler())

	// SPA-Fallback (Catch-all) — nur wenn ein Frontend eingebettet ist.
	if s.staticFS != nil {
		mux.Handle("/", http.HandlerFunc(s.handleSPA))
	}

	// CORS für die Android-App (anderer Origin, Cookies nötig).
	return s.corsMiddleware(mux)
}

// handleHealth antwortet mit 200 (REQ-082).
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
