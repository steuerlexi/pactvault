package core

import "testing"

func TestValidateCategory(t *testing.T) {
	if err := ValidateCategory(Category{Name: "Gaming"}); err != nil {
		t.Errorf("erwartet nil, bekam %v", err)
	}
	if err := ValidateCategory(Category{Name: "  "}); err != ErrCategoryNameRequired {
		t.Errorf("erwartet ErrCategoryNameRequired, bekam %v", err)
	}
	if err := ValidateCategory(Category{}); err != ErrCategoryNameRequired {
		t.Errorf("erwartet ErrCategoryNameRequired, bekam %v", err)
	}
}

func TestMergeCategories_DefaultsWin(t *testing.T) {
	defaults := []Category{{Name: "Abo", Icon: "mdi:a", Color: "#111"}}
	custom := []Category{
		{Name: "Abo", Icon: "mdi:custom", Color: "#999"}, // gleiche Name → Default gewinnt
		{Name: "Gaming", Icon: "mdi:game", Color: "#f00"},
	}
	got := MergeCategories(defaults, custom)
	if len(got) != 2 {
		t.Fatalf("erwartet 2, bekam %d: %+v", len(got), got)
	}
	// Sortiert: Abo vor Gaming.
	if got[0].Name != "Abo" || got[0].Icon != "mdi:a" {
		t.Errorf("Default sollte gewinnen: %+v", got[0])
	}
	if got[1].Name != "Gaming" {
		t.Errorf("erwartet Gaming an zweiter Stelle: %+v", got[1])
	}
}

func TestMergeCategories_CaseInsensitiveDedup(t *testing.T) {
	defaults := []Category{{Name: "Streaming"}}
	custom := []Category{{Name: "streaming"}, {Name: "Andere"}}
	got := MergeCategories(defaults, custom)
	if len(got) != 2 {
		t.Errorf("erwartet 2 (Dedup case-insensitiv), bekam %d: %+v", len(got), got)
	}
}

func TestMergeCategories_SkipsEmpty(t *testing.T) {
	got := MergeCategories(nil, []Category{{Name: ""}, {Name: "  "}, {Name: "X"}})
	if len(got) != 1 || got[0].Name != "X" {
		t.Errorf("erwartet nur X, bekam %+v", got)
	}
}

func TestMergeCategories_Sorted(t *testing.T) {
	got := MergeCategories(
		[]Category{{Name: "Zebra"}, {Name: "Alpha"}},
		[]Category{{Name: "Middle"}},
	)
	want := []string{"Alpha", "Middle", "Zebra"}
	for i, w := range want {
		if got[i].Name != w {
			t.Errorf("Position %d: erwartet %s, bekam %s", i, w, got[i].Name)
		}
	}
}
