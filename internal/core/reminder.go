package core

import "time"

// remindedToday meldet true, wenn für diesen Contract bereits heute erinnert wurde.
func remindedToday(c Contract, now time.Time) bool {
	if c.LastReminderDate == nil {
		return false
	}
	return truncDate(*c.LastReminderDate).Equal(truncDate(now))
}

// NeedsReminder meldet true, wenn ein Contract erinnert werden soll: aktiv,
// fällig innerhalb von `days`, und heute noch nicht erinnert (REQ-050, REQ-052, REQ-053).
func NeedsReminder(c Contract, now time.Time, days int) bool {
	if c.Status != StatusActive {
		return false
	}
	if !DueWithin(c, now, days) {
		return false
	}
	return !remindedToday(c, now)
}
