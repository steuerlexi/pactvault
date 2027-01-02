package core

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// CalendarEventKind unterscheidet die beiden Terminarten der Kalender-
// Integration (REQ-110).
type CalendarEventKind string

const (
	KindPayment      CalendarEventKind = "payment"
	KindCancellation CalendarEventKind = "cancellation"
)

// String liefert den stabilen Namen (auch für Mapping-Keys).
func (k CalendarEventKind) String() string { return string(k) }

// CalendarEvent ist ein zu synconisierendes Kalender-Event (ganztägig).
type CalendarEvent struct {
	ContractID  int64
	Kind        CalendarEventKind
	Date        string // YYYY-MM-DD (Ganztags-Event)
	Title       string
	Description string
}

// CalendarKey baut den Mapping-Schlüssel (Contract-ID + Art → Google-Event-ID).
func CalendarKey(contractID int64, kind CalendarEventKind) string {
	return fmt.Sprintf("%d:%s", contractID, kind)
}

// DesiredCalendarEvents berechnet die Soll-Events aller aktiven Verträge
// (REQ-110): pro Vertrag ein Zahlungs-Event an next_payment und — falls
// notice_months gesetzt — ein Kündigungs-Event an der Deadline (REQ-105).
// Gekündigte Verträge und Termine ohne Datum werden übersprungen. Die
// Reihenfolge ist deterministisch: Datum → Contract-ID → Kind
// ("cancellation" sortiert vor "payment").
func DesiredCalendarEvents(contracts []Contract, now time.Time) []CalendarEvent {
	out := make([]CalendarEvent, 0, len(contracts))
	for _, c := range contracts {
		if c.Status != StatusActive || c.NextPayment == nil {
			continue
		}
		if deadline, ok := CancellationDeadline(c); ok {
			out = append(out, CalendarEvent{
				ContractID:  c.ID,
				Kind:        KindCancellation,
				Date:        deadline.Format("2006-01-02"),
				Title:       calendarTitle(c.Name, "kündbar bis", deadline),
				Description: calendarDescription(c),
			})
		}
		out = append(out, CalendarEvent{
			ContractID:  c.ID,
			Kind:        KindPayment,
			Date:        truncDate(*c.NextPayment).Format("2006-01-02"),
			Title:       calendarTitle(c.Name, "fällig am", *c.NextPayment),
			Description: calendarDescription(c),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		if out[i].ContractID != out[j].ContractID {
			return out[i].ContractID < out[j].ContractID
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

// calendarTitle baut den Event-Titel im Format
// „PactVault: <Name> — <Suffix> am/bis TT.MM.JJJJ".
func calendarTitle(name, suffix string, d time.Time) string {
	return fmt.Sprintf("PactVault: %s — %s %s", name, suffix, d.Format("02.01.2006"))
}

// calendarDescription baut die Klartext-Beschreibung (Anbieter, Kosten,
// Kategorie, URL); leere Felder entfallen.
func calendarDescription(c Contract) string {
	var lines []string
	if strings.TrimSpace(c.Provider) != "" {
		lines = append(lines, "Anbieter: "+c.Provider)
	}
	lines = append(lines, fmt.Sprintf("Monatskosten: %.2f €", MonthlyCost(c)))
	if strings.TrimSpace(c.Category) != "" {
		lines = append(lines, "Kategorie: "+c.Category)
	}
	if strings.TrimSpace(c.URL) != "" {
		lines = append(lines, "URL: "+c.URL)
	}
	return strings.Join(lines, "\n")
}

// MappedEvent ist der gemappte Stand eines Events (SQLite calendar_sync).
type MappedEvent struct {
	EventID   string // Google-Event-ID
	Signature string // Signatur des letzten_syncten Inhalts (EventSignature)
}

// EventSignature berechnet die Änderungs-Signatur eines Events (Titel +
// Description, da beide Datum und Fakten enthalten).
func EventSignature(ev CalendarEvent) string {
	return ev.Title + "\x00" + ev.Description
}

// PlannedUpdate ist ein zu änderndes bestehendes Event (inkl. Google-ID).
type PlannedUpdate struct {
	Event   CalendarEvent
	EventID string
}

// CalendarPlan ist das Reconciliation-Ergebnis (REQ-111): anzulegende,
// zu ändernde und zu löschende Events.
type CalendarPlan struct {
	Create []CalendarEvent
	Update []PlannedUpdate
	Delete []string // Google-Event-IDs
}

// ReconcileCalendar vergleicht die Soll-Events mit dem bestehenden Mapping
// (Key = CalendarKey → MappedEvent) und erzeugt den Sync-Plan:
// unbekannter Key → Create; abweichende Signatur → Update; Mapping-Eintrag
// ohne Soll-Event → Delete.
func ReconcileCalendar(desired []CalendarEvent, existing map[string]MappedEvent) CalendarPlan {
	var plan CalendarPlan
	seen := make(map[string]bool, len(desired))
	for _, ev := range desired {
		key := CalendarKey(ev.ContractID, ev.Kind)
		seen[key] = true
		mapped, ok := existing[key]
		switch {
		case !ok || mapped.EventID == "":
			plan.Create = append(plan.Create, ev)
		case mapped.Signature != EventSignature(ev):
			plan.Update = append(plan.Update, PlannedUpdate{Event: ev, EventID: mapped.EventID})
		}
	}
	for key, mapped := range existing {
		if !seen[key] && mapped.EventID != "" {
			plan.Delete = append(plan.Delete, mapped.EventID)
		}
	}
	sort.Slice(plan.Delete, func(i, j int) bool { return plan.Delete[i] < plan.Delete[j] })
	return plan
}
