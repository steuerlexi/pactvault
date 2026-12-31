package core

import "time"

// truncDate kürzt einen Zeitpunkt auf Mitternacht (UTC) — reine Tagesbasis.
func truncDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// dateDiffDays gibt die ganzen Tage von a bis b zurück (b - a).
func dateDiffDays(a, b time.Time) int {
	return int(truncDate(b).Sub(truncDate(a)).Hours() / 24)
}

// DueWithin meldet true, wenn next_payment gesetzt ist und innerhalb der
// nächsten `days` Tage (inklusive heute) liegt (REQ-050).
func DueWithin(c Contract, now time.Time, days int) bool {
	if c.NextPayment == nil {
		return false
	}
	d := dateDiffDays(now, *c.NextPayment)
	return d >= 0 && d <= days
}
