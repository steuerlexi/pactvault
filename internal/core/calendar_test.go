package core

import (
	"strings"
	"testing"
	"time"
)

func calContract(id int64, name string, next *time.Time, notice int) Contract {
	return Contract{
		ID:           id,
		Name:         name,
		Category:     "Streaming",
		Provider:     "Beispiel GmbH",
		Cost:         9.99,
		Cycle:        CycleMonthly,
		NextPayment:  next,
		NoticeMonths: notice,
		URL:          "https://example.com",
		Status:       StatusActive,
	}
}

func ptrCal(t time.Time) *time.Time { return &t }

func eventKeys(evs []CalendarEvent) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Kind.String() + "@" + e.Date
	}
	return out
}

func TestDesiredCalendarEvents_PaymentOnly(t *testing.T) {
	np := date("2026-02-01")
	evs := DesiredCalendarEvents([]Contract{calContract(1, "A", ptrCal(np), 0)}, date("2026-01-10"))
	if len(evs) != 1 {
		t.Fatalf("erwartet 1 Event, bekommen %d", len(evs))
	}
	if evs[0].Kind != KindPayment || evs[0].Date != "2026-02-01" || evs[0].ContractID != 1 {
		t.Errorf("Unerwartetes Event: %+v", evs[0])
	}
}

func TestDesiredCalendarEvents_PaymentAndCancellation(t *testing.T) {
	np := date("2026-04-15")
	evs := DesiredCalendarEvents([]Contract{calContract(1, "A", ptrCal(np), 3)}, date("2026-01-10"))
	if len(evs) != 2 {
		t.Fatalf("erwartet 2 Events, bekommen %d", len(evs))
	}
	// Kündigungs-Event zuerst (Determinismus: Kind sortiert, cancellation < payment)
	if evs[0].Kind != KindCancellation || evs[0].Date != "2026-01-15" {
		t.Errorf("Kündigungs-Event falsch: %+v", evs[0])
	}
	if evs[1].Kind != KindPayment || evs[1].Date != "2026-04-15" {
		t.Errorf("Zahlungs-Event falsch: %+v", evs[1])
	}
}

func TestDesiredCalendarEvents_SkipsInactiveAndDateless(t *testing.T) {
	np := date("2026-02-01")
	c1 := calContract(1, "Gekündigt", ptrCal(np), 0)
	c1.Status = StatusCancelled
	c2 := calContract(2, "Ohne Datum", nil, 3)
	evs := DesiredCalendarEvents([]Contract{c1, c2}, date("2026-01-10"))
	if len(evs) != 0 {
		t.Errorf("erwartet 0 Events, bekommen %d: %+v", len(evs), evs)
	}
}

func TestDesiredCalendarEvents_DeterministicOrder(t *testing.T) {
	d1 := date("2026-02-01")
	d2 := date("2026-01-20")
	a := []Contract{calContract(1, "A", ptrCal(d1), 0), calContract(2, "B", ptrCal(d2), 0)}
	b := []Contract{calContract(2, "B", ptrCal(d2), 0), calContract(1, "A", ptrCal(d1), 0)}
	now := date("2026-01-10")
	e1 := DesiredCalendarEvents(a, now)
	e2 := DesiredCalendarEvents(b, now)
	k1, k2 := eventKeys(e1), eventKeys(e2)
	for i := range k1 {
		if k1[i] != k2[i] {
			t.Fatalf("Reihenfolge nicht deterministisch: %v vs %v", k1, k2)
		}
	}
	if k1[0] != "payment@2026-01-20" || k1[1] != "payment@2026-02-01" {
		t.Errorf("Sortierung falsch: %v", k1)
	}
}

func TestDesiredCalendarEvents_TitleAndDescription(t *testing.T) {
	np := date("2026-02-01")
	evs := DesiredCalendarEvents([]Contract{calContract(1, "Spotify", ptrCal(np), 0)}, date("2026-01-10"))
	if evs[0].Title != "PactVault: Spotify — fällig am 01.02.2026" {
		t.Errorf("Titel falsch: %q", evs[0].Title)
	}
	for _, want := range []string{"Beispiel GmbH", "9.99", "Streaming", "https://example.com"} {
		if !strings.Contains(evs[0].Description, want) {
			t.Errorf("Description enthält %q nicht: %q", want, evs[0].Description)
		}
	}
}

func TestDesiredCalendarEvents_CancellationTitle(t *testing.T) {
	np := date("2026-04-15")
	evs := DesiredCalendarEvents([]Contract{calContract(1, "Gym", ptrCal(np), 3)}, date("2026-01-10"))
	if evs[0].Title != "PactVault: Gym — kündbar bis 15.01.2026" {
		t.Errorf("Kündigungs-Titel falsch: %q", evs[0].Title)
	}
}

func TestCalendarKey(t *testing.T) {
	if k := CalendarKey(7, KindPayment); k != "7:payment" {
		t.Errorf("Key falsch: %q", k)
	}
}

func TestReconcileCalendar_EmptyExistingCreatesAll(t *testing.T) {
	desired := []CalendarEvent{
		{ContractID: 1, Kind: KindPayment, Date: "2026-02-01", Title: "t1"},
		{ContractID: 2, Kind: KindCancellation, Date: "2026-01-15", Title: "t2"},
	}
	plan := ReconcileCalendar(desired, map[string]MappedEvent{})
	if len(plan.Create) != 2 || len(plan.Update) != 0 || len(plan.Delete) != 0 {
		t.Fatalf("erwartet 2 Creates, bekommen %+v", plan)
	}
}

func TestReconcileCalendar_UnchangedIsNoop(t *testing.T) {
	ev := CalendarEvent{ContractID: 1, Kind: KindPayment, Date: "2026-02-01", Title: "t1", Description: "d"}
	existing := map[string]MappedEvent{
		CalendarKey(1, KindPayment): {EventID: "evt-1", Signature: EventSignature(ev)},
	}
	plan := ReconcileCalendar([]CalendarEvent{ev}, existing)
	if len(plan.Create) != 0 || len(plan.Update) != 0 || len(plan.Delete) != 0 {
		t.Fatalf("erwartet Noop, bekommen %+v", plan)
	}
}

func TestReconcileCalendar_ChangedTitleUpdates(t *testing.T) {
	ev := CalendarEvent{ContractID: 1, Kind: KindPayment, Date: "2026-03-01", Title: "neu", Description: "d"}
	existing := map[string]MappedEvent{
		CalendarKey(1, KindPayment): {EventID: "evt-1", Signature: "alt-signatur"},
	}
	plan := ReconcileCalendar([]CalendarEvent{ev}, existing)
	if len(plan.Update) != 1 {
		t.Fatalf("erwartet 1 Update, bekommen %+v", plan)
	}
	if plan.Update[0].EventID != "evt-1" || plan.Update[0].Event.Title != "neu" {
		t.Errorf("Update falsch: %+v", plan.Update[0])
	}
}

func TestReconcileCalendar_OrphanDeletes(t *testing.T) {
	survivor := CalendarEvent{ContractID: 1, Kind: KindPayment, Date: "2026-02-01", Title: "t"}
	existing := map[string]MappedEvent{
		CalendarKey(1, KindPayment): {EventID: "evt-1", Signature: EventSignature(survivor)},
		CalendarKey(9, KindPayment): {EventID: "evt-9"},
		CalendarKey(2, KindPayment): {EventID: "evt-2"},
	}
	plan := ReconcileCalendar([]CalendarEvent{survivor}, existing)
	if len(plan.Create) != 0 || len(plan.Update) != 0 || len(plan.Delete) != 2 {
		t.Fatalf("erwartet 2 Deletes, bekommen %+v", plan)
	}
	for _, id := range plan.Delete {
		if id != "evt-9" && id != "evt-2" {
			t.Errorf("Unerwartete Delete-ID: %q", id)
		}
	}
}

func TestReconcileCalendar_EmptyEverything(t *testing.T) {
	plan := ReconcileCalendar(nil, nil)
	if len(plan.Create)+len(plan.Update)+len(plan.Delete) != 0 {
		t.Errorf("erwartet leeren Plan, bekommen %+v", plan)
	}
}
