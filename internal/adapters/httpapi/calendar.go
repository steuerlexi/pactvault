package httpapi

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/calendar"
)

// CalendarSyncer synct Verträge in einen externen Kalender (REQ-113).
// Implementiert von adapters/calendar.Syncer; in Tests ein Fake.
type CalendarSyncer interface {
	Sync(ctx context.Context) (calendar.SyncResult, error)
}

// handleCalendarStatus liefert Konfigurations- und Sync-Status (REQ-114).
func (s *Server) handleCalendarStatus(w http.ResponseWriter, r *http.Request) {
	s.calMu.Lock()
	lastSync, lastResult := s.calLastSync, s.calLastResult
	s.calMu.Unlock()

	out := map[string]any{"configured": s.calendarEnabled()}
	if !lastSync.IsZero() {
		out["last_sync"] = lastSync.Format(time.RFC3339)
		out["last_result"] = lastResult
	}
	writeJSON(w, http.StatusOK, out)
}

// handleCalendarSync löst einen manuellen Sync aus (REQ-113/114).
func (s *Server) handleCalendarSync(w http.ResponseWriter, r *http.Request) {
	if !s.calendarEnabled() {
		writeError(w, http.StatusServiceUnavailable, "google kalender ist nicht konfiguriert")
		return
	}
	res, err := s.runCalendarSync(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, "kalender-sync fehlgeschlagen: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{
		"created": res.Created,
		"updated": res.Updated,
		"deleted": res.Deleted,
	})
}

// calendarEnabled meldet, ob die Kalender-Integration aktiv ist.
func (s *Server) calendarEnabled() bool {
	return s.deps.CalendarSync != nil && s.cfg.GoogleCalendarConfigured()
}

// runCalendarSync führt den Sync aus und vermerkt den Stand für
// /calendar/status.
func (s *Server) runCalendarSync(ctx context.Context) (calendar.SyncResult, error) {
	res, err := s.deps.CalendarSync.Sync(ctx)
	s.calMu.Lock()
	s.calLastSync = time.Now()
	if err != nil {
		s.calLastResult = "Fehler: " + err.Error()
	} else {
		s.calLastResult = fmt.Sprintf("%d erstellt, %d aktualisiert, %d gelöscht",
			res.Created, res.Updated, res.Deleted)
	}
	s.calMu.Unlock()
	return res, err
}

// triggerCalendarSync stößt nach Vertrags-Änderungen einen asynchronen
// Best-Effort-Sync an (REQ-113). Fehler werden nur geloggt; der API-Request
// ist davon nie betroffen.
func (s *Server) triggerCalendarSync() {
	if !s.calendarEnabled() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := s.runCalendarSync(ctx); err != nil {
			log.Printf("calendar: onchange sync failed: %v", err)
		}
	}()
}
