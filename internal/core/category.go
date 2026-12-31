package core

import (
	"errors"
	"strings"
)

// ErrCategoryNameRequired meldet eine fehlende CategoriesName (REQ-011).
var ErrCategoryNameRequired = errors.New("name ist erforderlich")

// Category ist eine Vertragskategorie mit Icon und Farbe.
type Category struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

// ValidateCategory prüft eine (benutzerdefinierte) Kategorie (REQ-008, REQ-011).
func ValidateCategory(c Category) error {
	if strings.TrimSpace(c.Name) == "" {
		return ErrCategoryNameRequired
	}
	return nil
}

// MergeCategories fügt benutzerdefinierte Kategorien zu den Defaults hinzu.
// Defaults haben Vorrang (gleicher Name → Default gewinnt); neue Namen werden
// angehängt. Ergebnis ist stabil sortiert (alphabetisch, case-insensitiv).
func MergeCategories(defaults, custom []Category) []Category {
	seen := map[string]bool{}
	out := make([]Category, 0, len(defaults)+len(custom))
	for _, c := range append(append([]Category{}, defaults...), custom...) {
		key := strings.ToLower(strings.TrimSpace(c.Name))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	sortCategories(out)
	return out
}

// sortCategories sortiert Kategorien alphabetisch (case-insensitiv).
func sortCategories(cats []Category) {
	for i := 1; i < len(cats); i++ {
		for j := i; j > 0 &&
			strings.ToLower(cats[j].Name) < strings.ToLower(cats[j-1].Name); j-- {
			cats[j], cats[j-1] = cats[j-1], cats[j]
		}
	}
}

// DefaultCategories liefert das Standard-Kategorien-Set (REQ-010).
func DefaultCategories() []Category {
	return []Category{
		{Name: "Versicherung", Icon: "mdi:shield-check", Color: "#4caf50"},
		{Name: "Streaming", Icon: "mdi:television", Color: "#e91e63"},
		{Name: "Cloud & IT", Icon: "mdi:cloud", Color: "#2196f3"},
		{Name: "Wohnen", Icon: "mdi:home", Color: "#ff9800"},
		{Name: "Mobilität", Icon: "mdi:car", Color: "#795548"},
		{Name: "Finanzen", Icon: "mdi:bank", Color: "#9c27b0"},
		{Name: "Abo", Icon: "mdi:package-variant", Color: "#607d8b"},
		{Name: "Sonstiges", Icon: "mdi:dots-horizontal", Color: "#9e9e9e"},
	}
}
