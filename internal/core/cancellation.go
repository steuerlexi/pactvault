package core

import "time"

// CancellationDeadline liefert die Kündigungs-Deadline eines Contracts:
// next_payment − notice_months (REQ-106). ok=false, wenn next_payment oder
// die Frist nicht gesetzt ist (NoticeMonths <= 0). Die Monats-Subtraktion
// normalisiert Overflow wie time.AddDate (31.03. − 1 Monat → 03.03., kein
// Clamping) — das Frontend repliziert dieselbe Regel.
func CancellationDeadline(c Contract) (time.Time, bool) {
	if c.NextPayment == nil || c.NoticeMonths <= 0 {
		return time.Time{}, false
	}
	return c.NextPayment.AddDate(0, -c.NoticeMonths, 0), true
}

// CancellationDueWithin meldet true, wenn die Kündigungs-Deadline gesetzt ist
// und innerhalb der nächsten `days` Tage (inklusive heute) liegt (REQ-107) —
// wie DueWithin, nur auf Basis der Deadline.
func CancellationDueWithin(c Contract, now time.Time, days int) bool {
	deadline, ok := CancellationDeadline(c)
	if !ok {
		return false
	}
	d := dateDiffDays(now, deadline)
	return d >= 0 && d <= days
}

// NeedsCancellationReminder meldet true, wenn an die Kündigungs-Deadline
// erinnert werden soll: aktiv, Deadline im Fenster, und heute für die
// Kündigung noch nicht erinnert. Die Idempotenz ist unabhängig von der
// Zahlungserinnerung (eigenes Feld, REQ-107): ein Contract kann am selben
// Tag beide Erinnerungen bekommen.
func NeedsCancellationReminder(c Contract, now time.Time, days int) bool {
	if c.Status != StatusActive {
		return false
	}
	if !CancellationDueWithin(c, now, days) {
		return false
	}
	if c.LastCancellationReminderDate == nil {
		return true
	}
	return !truncDate(*c.LastCancellationReminderDate).Equal(truncDate(now))
}
