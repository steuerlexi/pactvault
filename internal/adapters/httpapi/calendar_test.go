package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/calendar"
	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// fakeCalendarSync ist ein testbarer Kalender-Syncer mit Aufrufzählung.
type fakeCalendarSync struct {
	mu     sync.Mutex
	calls  int
	result calendar.SyncResult
	err    error
}

func (f *fakeCalendarSync) Sync(_ context.Context) (calendar.SyncResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.result, f.err
}

func (f *fakeCalendarSync) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// calendarServer baut einen Server mit optional konfigurierter Kalender-
// Integration + gültiger Session.
func calendarServer(t *testing.T, configured bool, sync CalendarSyncer) (*Server, *http.Cookie) {
	t.Helper()
	repo := fakes.NewFakeContractRepo()
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cfg := config.Config{}
	if configured {
		cfg.GoogleServiceAccountJSON = `{"type":"service_account"}`
	}
	srv := New(cfg, store, fakes.NewFakeClock(now), fakeVerifier{}).
		WithDeps(Deps{Contracts: repo, CalendarSync: sync})
	_ = store.Create("tok", now.Add(time.Hour))
	cookie := &http.Cookie{Name: SessionCookieName, Value: "tok"}
	return srv, cookie
}

func TestCalendarStatusUnauthenticated(t *testing.T) {
	srv, _ := calendarServer(t, true, nil)
	rec := do(t, srv, nil, "GET", "/api/calendar/status", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("ohne Session: erwartet 401, bekam %d", rec.Code)
	}
}

func TestCalendarStatusUnconfigured(t *testing.T) {
	srv, cookie := calendarServer(t, false, nil)
	rec := do(t, srv, cookie, "GET", "/api/calendar/status", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	var out struct {
		Configured bool    `json:"configured"`
		LastSync   *string `json:"last_sync"`
	}
	mustDecode(t, rec, &out)
	if out.Configured {
		t.Error("configured = true ohne Config")
	}
	if out.LastSync != nil {
		t.Errorf("last_sync sollte null sein: %v", *out.LastSync)
	}
}

func TestCalendarSyncUnconfigured(t *testing.T) {
	srv, cookie := calendarServer(t, false, &fakeCalendarSync{})
	rec := do(t, srv, cookie, "POST", "/api/calendar/sync", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("ohne Konfiguration: erwartet 503, bekam %d", rec.Code)
	}
}

func TestCalendarSyncUnauthenticated(t *testing.T) {
	srv, _ := calendarServer(t, true, &fakeCalendarSync{})
	rec := do(t, srv, nil, "POST", "/api/calendar/sync", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("ohne Session: erwartet 401, bekam %d", rec.Code)
	}
}

func TestCalendarSyncSuccess(t *testing.T) {
	f := &fakeCalendarSync{result: calendar.SyncResult{Created: 2, Updated: 1, Deleted: 0}}
	srv, cookie := calendarServer(t, true, f)
	rec := do(t, srv, cookie, "POST", "/api/calendar/sync", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var out map[string]int
	mustDecode(t, rec, &out)
	if out["created"] != 2 || out["updated"] != 1 || out["deleted"] != 0 {
		t.Errorf("ergebnis falsch: %v", out)
	}
	if f.callCount() != 1 {
		t.Errorf("erwartet 1 Sync-Aufruf, bekam %d", f.callCount())
	}

	// Status spiegelt den Sync wider
	rec2 := do(t, srv, cookie, "GET", "/api/calendar/status", "")
	var status struct {
		Configured bool    `json:"configured"`
		LastSync   *string `json:"last_sync"`
		LastResult *string `json:"last_result"`
	}
	mustDecode(t, rec2, &status)
	if !status.Configured || status.LastSync == nil || status.LastResult == nil {
		t.Errorf("status nach sync falsch: %+v", status)
	}
}

func TestCalendarSyncError(t *testing.T) {
	f := &fakeCalendarSync{err: context.DeadlineExceeded}
	srv, cookie := calendarServer(t, true, f)
	rec := do(t, srv, cookie, "POST", "/api/calendar/sync", "")
	if rec.Code != http.StatusBadGateway {
		t.Errorf("erwartet 502 bei Sync-Fehler, bekam %d", rec.Code)
	}
}

func TestContractChangeTriggersCalendarSync(t *testing.T) {
	// Bewusst fehlschlagender Syncer: der Vertrags-Update-Request darf
	// davon nicht betroffen sein (Best Effort, async).
	f := &fakeCalendarSync{err: context.DeadlineExceeded}
	srv, cookie := calendarServer(t, true, f)
	repo := fakes.NewFakeContractRepo()
	srv.deps.Contracts = repo
	created := repo.Seed(core.Contract{
		Name: "A", Category: "C", Cost: 1, Cycle: core.CycleMonthly,
		NextPayment: func() *time.Time { d := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC); return &d }(),
		Status:      core.StatusActive,
	})

	body, _ := json.Marshal(map[string]any{
		"name": "A neu", "category": "C", "cost": 1, "cycle": "monatlich",
		"next_payment": "2026-02-01", "status": "active",
	})
	rec := do(t, srv, cookie, "PUT", "/api/contracts/"+strconv.FormatInt(created.ID, 10), string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("update sollte trotz Sync-Fehler 200 sein, bekam %d", rec.Code)
	}

	// On-Change-Sync läuft asynchron — kurz auf den Aufruf warten.
	deadline := time.Now().Add(2 * time.Second)
	for f.callCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if f.callCount() == 0 {
		t.Error("erwartet asynchronen Sync nach Vertrags-Änderung")
	}
}
