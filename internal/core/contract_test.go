package core

import "testing"

func TestValidate_Valid(t *testing.T) {
	c := Contract{
		Name:     "Netflix",
		Category: "Streaming",
		Cost:     12.99,
		Cycle:    CycleMonthly,
		Status:   StatusActive,
	}
	if err := Validate(c); err != nil {
		t.Fatalf("erwartet nil, bekam %v", err)
	}
}

func TestValidate_Errors(t *testing.T) {
	base := Contract{
		Name:     "Netflix",
		Category: "Streaming",
		Cost:     12.99,
		Cycle:    CycleMonthly,
		Status:   StatusActive,
	}
	tests := []struct {
		name   string
		mutate func(*Contract)
		want   error
	}{
		{"name leer", func(c *Contract) { c.Name = "" }, ErrNameRequired},
		{"name nur leerzeichen", func(c *Contract) { c.Name = "   " }, ErrNameRequired},
		{"category leer", func(c *Contract) { c.Category = "" }, ErrCategoryRequired},
		{"cost 0", func(c *Contract) { c.Cost = 0 }, ErrCostPositive},
		{"cost negativ", func(c *Contract) { c.Cost = -5 }, ErrCostPositive},
		{"cycle ungültig", func(c *Contract) { c.Cycle = "wöchentlich" }, ErrInvalidCycle},
		{"status ungültig", func(c *Contract) { c.Status = "gelöscht" }, ErrInvalidStatus},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.mutate(&c)
			if err := Validate(c); err != tc.want {
				t.Fatalf("erwartet %v, bekam %v", tc.want, err)
			}
		})
	}
}

func TestCycleValid(t *testing.T) {
	for _, c := range ValidCycles() {
		if !c.Valid() {
			t.Errorf("cycle %q sollte gültig sein", c)
		}
	}
	if Cycle("nö").Valid() {
		t.Error("erwartet ungültig für unbekanntes cycle")
	}
}

func TestCycleMonths(t *testing.T) {
	tests := map[Cycle]int{
		CycleMonthly:    1,
		CycleQuarterly:  3,
		CycleHalfYearly: 6,
		CycleYearly:     12,
	}
	for c, want := range tests {
		if got := c.Months(); got != want {
			t.Errorf("cycle %q: erwartet %d Monate, bekam %d", c, want, got)
		}
	}
}

func TestStatusValid(t *testing.T) {
	for _, s := range ValidStatuses() {
		if !s.Valid() {
			t.Errorf("status %q sollte gültig sein", s)
		}
	}
	if Status("x").Valid() {
		t.Error("erwartet ungültig für unbekannten status")
	}
}

func TestDefaultCategories(t *testing.T) {
	cats := DefaultCategories()
	if len(cats) != 8 {
		t.Errorf("erwartet 8 Standard-Kategorien, bekam %d", len(cats))
	}
	seen := map[string]bool{}
	for _, c := range cats {
		if seen[c.Name] {
			t.Errorf("doppelte Kategorie %q", c.Name)
		}
		seen[c.Name] = true
		if c.Icon == "" || c.Color == "" {
			t.Errorf("Kategorie %q hat leeres Icon/Farbe", c.Name)
		}
	}
}
