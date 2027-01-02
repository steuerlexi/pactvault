package gcal

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/steuerlexi/pactvault/internal/core"
	"golang.org/x/oauth2"
)

// fakeGoogle simuliert die Google Calendar API (Token wird hier nicht
// abgefragt, da der Test einen StaticTokenSource injiziert).
type fakeGoogle struct {
	t        *testing.T
	srv      *httptest.Server
	creates  int
	updates  int
	deletes  int
	lastBody map[string]any
	status   int // erzwungener Status für alle Mutationen
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	f := &fakeGoogle{t: t, status: http.StatusOK}
	mux := http.NewServeMux()
	mux.HandleFunc("/calendars/primary/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("erwartet POST, bekommen %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization fehlt/falsch: %q", got)
		}
		f.creates++
		f.readBody(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "evt-new"})
	})
	mux.HandleFunc("/calendars/primary/events/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			f.updates++
			f.readBody(r)
		case http.MethodDelete:
			f.deletes++
			if f.status == http.StatusNotFound {
				w.WriteHeader(http.StatusNotFound)
				return
			}
		default:
			t.Errorf("unerwartete Methode %s auf /events/", r.Method)
		}
		w.WriteHeader(f.status)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeGoogle) readBody(r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.lastBody = map[string]any{}
	_ = json.Unmarshal(body, &f.lastBody)
}

func newTestClient(f *fakeGoogle) *Client {
	return &Client{
		http:       f.srv.Client(),
		tokens:     oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
		calendarID: "primary",
		apiBase:    f.srv.URL,
	}
}

func sampleEvent() core.CalendarEvent {
	return core.CalendarEvent{
		ContractID:  1,
		Kind:        core.KindPayment,
		Date:        "2026-02-01",
		Title:       "PactVault: Spotify — fällig am 01.02.2026",
		Description: "Anbieter: Spotify\nMonatskosten: 9.99 €",
	}
}

func TestClientUpsertCreate(t *testing.T) {
	f := newFakeGoogle(t)
	c := newTestClient(f)
	id, err := c.Upsert(context.Background(), sampleEvent(), "")
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if id != "evt-new" {
		t.Errorf("erwartet evt-new, bekommen %q", id)
	}
	if f.creates != 1 {
		t.Errorf("erwartet 1 Create, bekommen %d", f.creates)
	}
	// Payload-Form: Ganztags + extendedProperties
	if f.lastBody["summary"] != sampleEvent().Title {
		t.Errorf("summary falsch: %v", f.lastBody["summary"])
	}
	start, _ := f.lastBody["start"].(map[string]any)
	if start == nil || start["date"] != "2026-02-01" {
		t.Errorf("start.date falsch: %v", f.lastBody["start"])
	}
	if _, hasDateTime := start["dateTime"]; hasDateTime {
		t.Error("start.dateTime vorhanden — Event muss ganztägig sein")
	}
	end, _ := f.lastBody["end"].(map[string]any)
	if end == nil || end["date"] != "2026-02-02" {
		t.Errorf("end.date (exklusiv, +1 Tag) falsch: %v", f.lastBody["end"])
	}
	props, _ := f.lastBody["extendedProperties"].(map[string]any)
	priv, _ := props["private"].(map[string]any)
	if priv == nil || priv["pactvault-key"] != "1:payment" {
		t.Errorf("extendedProperties.private.falsch: %v", props)
	}
}

func TestClientUpsertUpdate(t *testing.T) {
	f := newFakeGoogle(t)
	c := newTestClient(f)
	id, err := c.Upsert(context.Background(), sampleEvent(), "evt-9")
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if id != "evt-9" || f.updates != 1 || f.creates != 0 {
		t.Errorf("erwartet PATCH auf evt-9, bekommen id=%q creates=%d updates=%d", id, f.creates, f.updates)
	}
}

func TestClientDelete(t *testing.T) {
	f := newFakeGoogle(t)
	c := newTestClient(f)
	if err := c.Delete(context.Background(), "evt-9"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if f.deletes != 1 {
		t.Errorf("erwartet 1 Delete, bekommen %d", f.deletes)
	}
}

func TestClientDelete404IsNil(t *testing.T) {
	f := newFakeGoogle(t)
	f.status = http.StatusNotFound
	c := newTestClient(f)
	if err := c.Delete(context.Background(), "gone"); err != nil {
		t.Errorf("404 bei Delete muss nil sein, bekommen %v", err)
	}
}

func TestClientServerError(t *testing.T) {
	f := newFakeGoogle(t)
	f.status = http.StatusInternalServerError
	c := newTestClient(f)
	_, err := c.Upsert(context.Background(), sampleEvent(), "")
	if err == nil {
		t.Fatal("erwartet error bei 500, bekommen nil")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error nennt Status nicht: %v", err)
	}
}

func TestClientInvalidDate(t *testing.T) {
	f := newFakeGoogle(t)
	c := newTestClient(f)
	ev := sampleEvent()
	ev.Date = "nicht-ein-datum"
	if _, err := c.Upsert(context.Background(), ev, ""); err == nil {
		t.Error("erwartet error bei ungültigem Datum")
	}
}

func TestClientRemindersOverride(t *testing.T) {
	f := newFakeGoogle(t)
	c := newTestClient(f)
	c.Reminders = []int{0, 1440}
	if _, err := c.Upsert(context.Background(), sampleEvent(), ""); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	rem, ok := f.lastBody["reminders"].(map[string]any)
	if !ok {
		t.Fatalf("reminders fehlt im Payload: %v", f.lastBody)
	}
	if useDefault, _ := rem["useDefault"].(bool); useDefault {
		t.Error("useDefault sollte false sein")
	}
	overrides, _ := rem["overrides"].([]any)
	if len(overrides) != 2 {
		t.Fatalf("erwartet 2 Overrides, bekommen %v", overrides)
	}
	first, _ := overrides[0].(map[string]any)
	if first["minutes"] != float64(0) || first["method"] != "email" {
		t.Errorf("override[0] falsch: %v", first)
	}
}

func TestClientNoRemindersUsesDefault(t *testing.T) {
	f := newFakeGoogle(t)
	c := newTestClient(f)
	if _, err := c.Upsert(context.Background(), sampleEvent(), ""); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if _, ok := f.lastBody["reminders"]; ok {
		t.Error("reminders darf ohne Config nicht im Payload stehen")
	}
}
