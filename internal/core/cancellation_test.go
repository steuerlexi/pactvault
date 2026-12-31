package core

import "testing"

// TestCancellationDeadline prüft REQ-106: Deadline = next_payment − Frist,
// nur wenn beide Werte gesetzt sind. Monats-Subtraktion normalisiert
// Overflow (wie Go's AddDate), kein Clamping.
func TestCancellationDeadline(t *testing.T) {
	np := date("2026-06-15")
	noDate := Contract{Status: StatusActive, NoticeMonths: 3}   // kein next_payment
	noFrist := Contract{Status: StatusActive, NextPayment: &np} // keine Frist
	negative := Contract{Status: StatusActive, NextPayment: &np, NoticeMonths: -2}
	normal := Contract{Status: StatusActive, NextPayment: &np, NoticeMonths: 3}

	if _, ok := CancellationDeadline(noDate); ok {
		t.Error("ohne next_payment: erwartet ok=false")
	}
	if _, ok := CancellationDeadline(noFrist); ok {
		t.Error("ohne Frist: erwartet ok=false")
	}
	if _, ok := CancellationDeadline(negative); ok {
		t.Error("negative Frist: erwartet ok=false")
	}
	got, ok := CancellationDeadline(normal)
	if !ok {
		t.Fatal("erwartet ok=true")
	}
	if want := date("2026-03-15"); !got.Equal(want) {
		t.Errorf("deadline: erwartet %v, bekam %v", want, got)
	}

	// Overflow: 31.03. − 1 Monat → 28.02. + 3 Übertrag = 03.03. (kein Clamping).
	overflow := date("2026-03-31")
	c := Contract{Status: StatusActive, NextPayment: &overflow, NoticeMonths: 1}
	got, ok = CancellationDeadline(c)
	if !ok {
		t.Fatal("erwartet ok=true (overflow)")
	}
	if want := date("2026-03-03"); !got.Equal(want) {
		t.Errorf("overflow-deadline: erwartet %v, bekam %v", want, got)
	}

	// Schaltjahr: 31.03.2024 − 1 Monat → 29.02.2024 + 2 = 02.03.2024.
	leap := date("2024-03-31")
	c2 := Contract{Status: StatusActive, NextPayment: &leap, NoticeMonths: 1}
	got, ok = CancellationDeadline(c2)
	if !ok {
		t.Fatal("erwartet ok=true (schaltjahr)")
	}
	if want := date("2024-03-02"); !got.Equal(want) {
		t.Errorf("schaltjahr-deadline: erwartet %v, bekam %v", want, got)
	}
}

// TestCancellationDueWithin prüft das Fenster [0, days] (heute inklusive),
// wie DueWithin — aber auf Basis der Kündigungs-Deadline.
func TestCancellationDueWithin(t *testing.T) {
	// Frist endet 2026-03-15 (next_payment 2026-06-15 − 3 Monate).
	np := date("2026-06-15")
	c := Contract{Status: StatusActive, NextPayment: &np, NoticeMonths: 3}

	tests := []struct {
		name string
		now  string
		days int
		want bool
	}{
		{"5 Tage vorher", "2026-03-10", 14, true},
		{"am Deadline-Tag", "2026-03-15", 14, true},
		{"genau am Rand", "2026-03-10", 5, true},
		{"15 Tage vorher, fuera", "2026-02-28", 14, false},
		{"nach Deadline", "2026-03-20", 14, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			now := date(tc.now)
			if got := CancellationDueWithin(c, now, tc.days); got != tc.want {
				t.Errorf("erwartet %v, bekam %v", tc.want, got)
			}
		})
	}

	// Kein Deadline → nie fällig.
	noDate := Contract{Status: StatusActive}
	if CancellationDueWithin(noDate, date("2026-03-10"), 14) {
		t.Error("ohne Deadline: erwartet false")
	}
}

// TestNeedsCancellationReminder prüft REQ-107: aktive Verträge mit Deadline im
// Fenster und offener Kündigungs-Erinnerung. Wichtig: unabhängig von der
// Zahlungserinnerung (eigene Idempotenz).
func TestNeedsCancellationReminder(t *testing.T) {
	np := date("2026-06-15") // Deadline 2026-03-15
	base := Contract{Status: StatusActive, NextPayment: &np, NoticeMonths: 3}
	now := date("2026-03-10")
	remindedToday := date("2026-03-10")
	paidToday := date("2026-03-10")

	if !NeedsCancellationReminder(base, now, 14) {
		t.Error("erwartet Reminder (aktiv, Frist in 5 Tagen, nie erinnert)")
	}

	cancelled := base
	cancelled.Status = StatusCancelled
	if NeedsCancellationReminder(cancelled, now, 14) {
		t.Error("inaktiv: erwartet false")
	}

	already := base
	already.LastCancellationReminderDate = &remindedToday
	if NeedsCancellationReminder(already, now, 14) {
		t.Error("Kündigung heute schon erinnert: erwartet false")
	}

	// Unabhängigkeit: Zahlung heute erinnert, Kündigung nicht → true.
	paymentDone := base
	paymentDone.LastReminderDate = &paidToday
	if !NeedsCancellationReminder(paymentDone, now, 14) {
		t.Error("Zahlungs-Erinnerung darf Kündigungs-Erinnerung nicht blockieren")
	}

	// Ohne Deadline nie.
	noDeadline := Contract{Status: StatusActive}
	if NeedsCancellationReminder(noDeadline, now, 14) {
		t.Error("ohne Deadline: erwartet false")
	}

	// Gestern erinnert ≠ heute → wieder erinnern.
	yesterday := date("2026-03-09")
	remindedYesterday := base
	remindedYesterday.LastCancellationReminderDate = &yesterday
	if !NeedsCancellationReminder(remindedYesterday, now, 14) {
		t.Error("gestern erinnert: erwartet true")
	}
}
