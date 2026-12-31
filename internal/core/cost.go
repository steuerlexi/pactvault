package core

// MonthlyCost normiert die Kosten eines Contracts auf einen Monat (REQ-030).
func MonthlyCost(c Contract) float64 {
	switch c.Cycle {
	case CycleQuarterly:
		return c.Cost / 3
	case CycleHalfYearly:
		return c.Cost / 6
	case CycleYearly:
		return c.Cost / 12
	default:
		return c.Cost
	}
}

// MonthlyTotal summiert die normierten Monatskosten aller aktiven Contracts (REQ-031).
func MonthlyTotal(contracts []Contract) float64 {
	total := 0.0
	for _, c := range contracts {
		if c.Status == StatusActive {
			total += MonthlyCost(c)
		}
	}
	return total
}
