package core

import (
	"sort"
	"time"
)

// CategoryStat ist die normierte Monatskosten-Summe einer Kategorie.
type CategoryStat struct {
	Category string  `json:"category"`
	Monthly  float64 `json:"monthly"`
}

// CategoryBreakdown summiert die normierten Monatskosten aktiver Contracts pro
// Kategorie, absteigend sortiert (REQ-061).
func CategoryBreakdown(contracts []Contract) []CategoryStat {
	totals := map[string]float64{}
	for _, c := range contracts {
		if c.Status != StatusActive {
			continue
		}
		totals[c.Category] += MonthlyCost(c)
	}
	out := make([]CategoryStat, 0, len(totals))
	for name, monthly := range totals {
		out = append(out, CategoryStat{Category: name, Monthly: monthly})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Monthly != out[j].Monthly {
			return out[i].Monthly > out[j].Monthly
		}
		return out[i].Category < out[j].Category
	})
	return out
}

// ForecastItem ist eine einzelne erwartete Zahlung in der Prognose.
type ForecastItem struct {
	Contract Contract `json:"contract"`
	Amount   float64  `json:"amount"`
}

// MonthBucket ist ein Monat in der Zahlungsprognose.
type MonthBucket struct {
	Month string         `json:"month"` // YYYY-MM
	Total float64        `json:"total"`
	Items []ForecastItem `json:"items"`
}

// PaymentForecast projiziert die Zahlungen aktiver Contracts mit next_payment
// über die nächsten `months` Monate (REQ-062). Contracts ohne next_payment
// werden übersehen (kein bekannter Zeitplan). Der Betrag je Zahlung ist c.Cost
// (der tatsächliche Zahlungsbetrag pro Zyklus, nicht normiert).
func PaymentForecast(contracts []Contract, now time.Time, months int) []MonthBucket {
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, months, 0)

	buckets := make([]MonthBucket, months)
	for i := 0; i < months; i++ {
		m := start.AddDate(0, i, 0)
		buckets[i] = MonthBucket{Month: m.Format("2006-01"), Items: []ForecastItem{}}
	}

	for _, c := range contracts {
		if c.Status != StatusActive || c.NextPayment == nil {
			continue
		}
		step := c.Cycle.Months()
		next := truncDate(*c.NextPayment)
		for next.Before(start) {
			next = next.AddDate(0, step, 0)
		}
		for next.Before(end) {
			idx := (next.Year()-start.Year())*12 + int(next.Month()-start.Month())
			if idx >= 0 && idx < months {
				buckets[idx].Items = append(buckets[idx].Items, ForecastItem{Contract: c, Amount: c.Cost})
				buckets[idx].Total += c.Cost
			}
			next = next.AddDate(0, step, 0)
		}
	}
	return buckets
}
