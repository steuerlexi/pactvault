package core

import "testing"

func TestCategoryBreakdown(t *testing.T) {
	contracts := []Contract{
		{Category: "Streaming", Cost: 30, Cycle: CycleMonthly, Status: StatusActive},       // 30
		{Category: "Streaming", Cost: 12, Cycle: CycleMonthly, Status: StatusActive},       // +12 = 42
		{Category: "Abo", Cost: 120, Cycle: CycleYearly, Status: StatusActive},             // 10
		{Category: "Versicherung", Cost: 60, Cycle: CycleMonthly, Status: StatusCancelled}, // ignoriert
	}
	got := CategoryBreakdown(contracts)
	if len(got) != 2 {
		t.Fatalf("erwartet 2 Kategorien, bekam %d: %+v", len(got), got)
	}
	if got[0].Category != "Streaming" || got[0].Monthly != 42 {
		t.Errorf("erste: erwartet Streaming/42, bekam %s/%v", got[0].Category, got[0].Monthly)
	}
	if got[1].Category != "Abo" || got[1].Monthly != 10 {
		t.Errorf("zweite: erwartet Abo/10, bekam %s/%v", got[1].Category, got[1].Monthly)
	}
}

func TestCategoryBreakdown_Empty(t *testing.T) {
	if got := CategoryBreakdown(nil); len(got) != 0 {
		t.Errorf("erwartet leer, bekam %+v", got)
	}
}

func TestPaymentForecast(t *testing.T) {
	now := date("2026-01-15")
	monthly := Contract{Name: "M", Status: StatusActive, Cost: 10, Cycle: CycleMonthly, NextPayment: ptr(date("2026-01-20"))}
	quarterly := Contract{Name: "Q", Status: StatusActive, Cost: 30, Cycle: CycleQuarterly, NextPayment: ptr(date("2026-03-01"))}
	inactive := Contract{Name: "I", Status: StatusCancelled, Cost: 99, Cycle: CycleMonthly, NextPayment: ptr(date("2026-02-01"))}
	noDate := Contract{Name: "N", Status: StatusActive, Cost: 50, Cycle: CycleMonthly, NextPayment: nil}

	fc := PaymentForecast([]Contract{monthly, quarterly, inactive, noDate}, now, 6)
	if len(fc) != 6 {
		t.Fatalf("erwartet 6 Buckets, bekam %d", len(fc))
	}

	wantTotals := []float64{10, 10, 40, 10, 10, 40}
	for i, want := range wantTotals {
		if fc[i].Total != want {
			t.Errorf("Monat %d (%s): erwartet %v, bekam %v", i, fc[i].Month, want, fc[i].Total)
		}
	}
	for _, b := range fc {
		for _, it := range b.Items {
			if it.Contract.Name == "I" || it.Contract.Name == "N" {
				t.Errorf("Contract %q sollte nicht in der Prognose sein", it.Contract.Name)
			}
		}
	}
}

func TestPaymentForecast_MonthLabels(t *testing.T) {
	now := date("2026-01-15")
	fc := PaymentForecast(nil, now, 3)
	want := []string{"2026-01", "2026-02", "2026-03"}
	for i, w := range want {
		if fc[i].Month != w {
			t.Errorf("Bucket %d: erwartet %s, bekam %s", i, w, fc[i].Month)
		}
	}
}

func TestPaymentForecast_AdvancesPastNextPayment(t *testing.T) {
	// next_payment liegt in der Vergangenheit → wird auf den nächsten künftigen Termin verschoben.
	now := date("2026-01-15")
	c := Contract{Name: "X", Status: StatusActive, Cost: 100, Cycle: CycleYearly, NextPayment: ptr(date("2020-01-10"))}
	fc := PaymentForecast([]Contract{c}, now, 12)
	if fc[0].Total != 100 {
		t.Errorf("Jan: erwartet 100, bekam %v", fc[0].Total)
	}
	if fc[1].Total != 0 {
		t.Errorf("Feb: erwartet 0, bekam %v", fc[1].Total)
	}
}
