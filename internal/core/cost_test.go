package core

import "testing"

func TestMonthlyCost(t *testing.T) {
	tests := []struct {
		cycle Cycle
		cost  float64
		want  float64
	}{
		{CycleMonthly, 12, 12},
		{CycleQuarterly, 30, 10},
		{CycleHalfYearly, 60, 10},
		{CycleYearly, 120, 10},
	}
	for _, tc := range tests {
		t.Run(string(tc.cycle), func(t *testing.T) {
			c := Contract{Cost: tc.cost, Cycle: tc.cycle}
			if got := MonthlyCost(c); got != tc.want {
				t.Errorf("erwartet %v, bekam %v", tc.want, got)
			}
		})
	}
}

func TestMonthlyTotal_OnlyActive(t *testing.T) {
	contracts := []Contract{
		{Cost: 30, Cycle: CycleMonthly, Status: StatusActive},    // 30
		{Cost: 120, Cycle: CycleYearly, Status: StatusActive},    // 10
		{Cost: 99, Cycle: CycleMonthly, Status: StatusCancelled}, // ignoriert
		{Cost: 99, Cycle: CycleMonthly, Status: StatusPending},   // ignoriert
	}
	if got := MonthlyTotal(contracts); got != 40 {
		t.Errorf("erwartet 40, bekam %v", got)
	}
}

func TestMonthlyTotal_Empty(t *testing.T) {
	if got := MonthlyTotal(nil); got != 0 {
		t.Errorf("erwartet 0, bekam %v", got)
	}
}
