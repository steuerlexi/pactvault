package core

import "testing"

func TestNeedsReminder(t *testing.T) {
	now := date("2026-01-10")
	due := date("2026-01-12")           // in 2 tagen
	past := date("2026-01-01")          // vorbei
	remindedToday := date("2026-01-10") // heute schon erinnert

	tests := []struct {
		name string
		c    Contract
		want bool
	}{
		{"aktiv + fällig", Contract{Status: StatusActive, NextPayment: &due}, true},
		{"inaktiv + fällig", Contract{Status: StatusCancelled, NextPayment: &due}, false},
		{"pending + fällig", Contract{Status: StatusPending, NextPayment: &due}, false},
		{"aktiv + kein datum", Contract{Status: StatusActive, NextPayment: nil}, false},
		{"aktiv + vorbei", Contract{Status: StatusActive, NextPayment: &past}, false},
		{"aktiv + fällig + bereits heute erinnert", Contract{Status: StatusActive, NextPayment: &due, LastReminderDate: &remindedToday}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NeedsReminder(tc.c, now, 3); got != tc.want {
				t.Errorf("erwartet %v, bekam %v", tc.want, got)
			}
		})
	}
}

func TestNeedsReminder_RemindedYesterdayNotToday(t *testing.T) {
	now := date("2026-01-10")
	due := date("2026-01-11")
	remindedYesterday := date("2026-01-09")
	c := Contract{Status: StatusActive, NextPayment: &due, LastReminderDate: &remindedYesterday}
	if !NeedsReminder(c, now, 3) {
		t.Error("erwartet Reminder (gestern erinnert ≠ heute)")
	}
}
