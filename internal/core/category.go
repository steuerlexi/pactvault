package core

// Category ist eine Vertragskategorie mit Icon und Farbe.
type Category struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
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
