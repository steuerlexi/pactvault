// Package gcal ist der Google-Kalender-Adapter (REQ-112): dünner,
// handgeschriebener REST-Client für die Calendar API mit Service-Account-
// Auth. Nur ausgehende Schreibzugriffe (Events anlegen/ändern/löschen).
package gcal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// Scope für die Calendar API (Schreibzugriff).
const calendarScope = "https://www.googleapis.com/auth/calendar"

const defaultAPIBase = "https://www.googleapis.com/calendar/v3"

// Client erfüllt core.CalendarSink gegen die echte Google API. Für Tests
// werden http/tokens/apiBase direkt gesetzt (gleiche Paket-Tests).
type Client struct {
	http       *http.Client
	tokens     oauth2.TokenSource
	calendarID string
	apiBase    string
	// Reminders sind optionale Erinnerungs-Vorläufe in Minuten (REQ-112,
	// Env CALENDAR_REMINDER_DAYS). Leer = Kalender-Defaults.
	Reminders []int
}

// Compile-Check: Client implementiert den Port.
var _ core.CalendarSink = (*Client)(nil)

// NewClient baut den Client aus dem Service-Account-JSON. calendarID leer
// → "primary".
func NewClient(ctx context.Context, credsJSON []byte, calendarID string) (*Client, error) {
	if calendarID == "" {
		calendarID = "primary"
	}
	cfg, err := google.JWTConfigFromJSON(credsJSON, calendarScope)
	if err != nil {
		return nil, fmt.Errorf("gcal: service-account-json ungültig: %w", err)
	}
	return &Client{
		http:       &http.Client{Timeout: 30 * time.Second},
		tokens:     cfg.TokenSource(ctx),
		calendarID: calendarID,
		apiBase:    defaultAPIBase,
	}, nil
}

// eventPayload ist der Calendar-Event-Body (ganztägig, REQ-112).
type eventPayload struct {
	Summary            string            `json:"summary"`
	Description        string            `json:"description"`
	Start              startPayload      `json:"start"`
	End                endPayload        `json:"end"`
	ExtendedProperties extendedProps     `json:"extendedProperties"`
	Reminders          *remindersPayload `json:"reminders,omitempty"`
}

// remindersPayload steuert Erinnerungs-Overrides (useDefault=false).
type remindersPayload struct {
	UseDefault bool               `json:"useDefault"`
	Overrides  []reminderOverride `json:"overrides"`
}

type reminderOverride struct {
	Method  string `json:"method"`
	Minutes int    `json:"minutes"`
}

type startPayload struct {
	Date string `json:"date"`
}

type endPayload struct {
	Date string `json:"date"`
}

type extendedProps struct {
	Private map[string]string `json:"private"`
}

// Upsert legt ein Event an (eventID leer) oder ändert es (eventID gesetzt)
// und liefert die Remote-ID zurück.
func (c *Client) Upsert(ctx context.Context, ev core.CalendarEvent, eventID string) (string, error) {
	day, err := time.Parse("2006-01-02", ev.Date)
	if err != nil {
		return "", fmt.Errorf("gcal: ungültiges datum %q: %w", ev.Date, err)
	}
	p := eventPayload{
		Summary:     ev.Title,
		Description: ev.Description,
		Start:       startPayload{Date: ev.Date},
		End:         endPayload{Date: day.AddDate(0, 0, 1).Format("2006-01-02")},
		ExtendedProperties: extendedProps{
			Private: map[string]string{"pactvault-key": core.CalendarKey(ev.ContractID, ev.Kind)},
		},
	}
	if len(c.Reminders) > 0 {
		overrides := make([]reminderOverride, 0, len(c.Reminders))
		for _, minutes := range c.Reminders {
			overrides = append(overrides, reminderOverride{Method: "email", Minutes: minutes})
		}
		p.Reminders = &remindersPayload{UseDefault: false, Overrides: overrides}
	}
	body, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("gcal: payload-marshal: %w", err)
	}
	method, target := http.MethodPost, c.eventsURL("")
	if eventID != "" {
		method, target = http.MethodPatch, c.eventsURL(eventID)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := c.authorize(req); err != nil {
		return "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("gcal: %s: %w", method, err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("gcal: %s: status %d: %s", method, resp.StatusCode, truncate(string(respBody), 200))
	}
	var out struct {
		ID string `json:"id"`
	}
	if len(bytes.TrimSpace(respBody)) > 0 {
		if err := json.Unmarshal(respBody, &out); err != nil {
			return "", fmt.Errorf("gcal: antwort-parse: %w", err)
		}
	}
	if out.ID == "" {
		out.ID = eventID // PATCH kann ohne id antworten
	}
	return out.ID, nil
}

// Delete löscht ein Event; 404 gilt als Erfolg (idempotent).
func (c *Client) Delete(ctx context.Context, eventID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.eventsURL(eventID), nil)
	if err != nil {
		return err
	}
	if err := c.authorize(req); err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("gcal: delete: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("gcal: delete: status %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	return nil
}

// authorize hängt den aktuellen Access-Token als Bearer an.
func (c *Client) authorize(req *http.Request) error {
	tok, err := c.tokens.Token()
	if err != nil {
		return fmt.Errorf("gcal: token: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	return nil
}

// eventsURL baut die Ziel-URL (ohne oder mit Event-ID).
func (c *Client) eventsURL(eventID string) string {
	base := fmt.Sprintf("%s/calendars/%s/events", c.apiBase, url.PathEscape(c.calendarID))
	if eventID != "" {
		return base + "/" + url.PathEscape(eventID)
	}
	return base
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
