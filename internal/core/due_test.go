package core

import (
	"testing"
	"time"
)

// date parst ein ISO-Datum (Hilfsfunktion für Tests).
func date(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// ptr zeige auf ein time.Time (Hilfsfunktion für Tests).
func ptr(t time.Time) *time.Time { return &t }

func TestDueWithin(t *testing.T) {
	now := date("2026-01-10")
	tests := []struct {
		name        string
		nextPayment *time.Time
		days        int
		want        bool
	}{
		{"kein datum", nil, 3, false},
		{"heute", ptr(date("2026-01-10")), 3, true},
		{"in 3 tagen (grenze)", ptr(date("2026-01-13")), 3, true},
		{"in 4 tagen (ausserhalb)", ptr(date("2026-01-14")), 3, false},
		{"vorbei (gestern)", ptr(date("2026-01-09")), 3, false},
		{"heute bei days=0", ptr(date("2026-01-10")), 0, true},
		{"morgen bei days=0", ptr(date("2026-01-11")), 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Contract{NextPayment: tc.nextPayment}
			if got := DueWithin(c, now, tc.days); got != tc.want {
				t.Errorf("erwartet %v, bekam %v", tc.want, got)
			}
		})
	}
}

func TestDueWithin_TimezoneIndependent(t *testing.T) {
	// now in spätender Zeitzone, Datum bleibt gleich → gleiches Ergebnis.
	nowUTC := date("2026-01-10")
	nowLocal := nowUTC.Add(20 * time.Hour) // 2026-01-10 20:00 UTC, immer noch derselbe Tag
	c := Contract{NextPayment: ptr(date("2026-01-12"))}
	if !DueWithin(c, nowUTC, 3) || !DueWithin(c, nowLocal, 3) {
		t.Error("erwartet DueWithin bei beiden Zeitpunkten (gleicher Tag)")
	}
}
