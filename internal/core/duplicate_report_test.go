package core

import (
	"strings"
	"testing"
)

func activeContract(id int64, name string, attrs ...Attribute) Contract {
	return Contract{
		ID: id, Name: name, Category: "Abo", Cost: 5,
		Cycle: CycleMonthly, Status: StatusActive, Attributes: attrs,
	}
}

// TestFindDuplicateGroupsBasic prüft REQ-108: zwei aktive Verträge mit
// gleichem Attribut → eine Gruppe mit beiden (Reihenfolge nach ID).
func TestFindDuplicateGroupsBasic(t *testing.T) {
	a1 := activeContract(1, "A", attr("Versicherungsschutz", AttrTypeText, "Haftpflicht"))
	a2 := activeContract(2, "B", attr("Versicherungsschutz", AttrTypeText, "Haftpflicht"))

	groups := FindDuplicateGroups([]Contract{a2, a1}) // absichtlich umgekehrt
	if len(groups) != 1 {
		t.Fatalf("erwartet 1 Gruppe, bekam %d: %+v", len(groups), groups)
	}
	if len(groups[0].Contracts) != 2 {
		t.Fatalf("erwartet 2 Contracts, bekam %d", len(groups[0].Contracts))
	}
	if groups[0].Contracts[0].ID != 1 || groups[0].Contracts[1].ID != 2 {
		t.Errorf("erwartet ID-Reihenfolge [1,2], bekam [%d,%d]",
			groups[0].Contracts[0].ID, groups[0].Contracts[1].ID)
	}
	if groups[0].Attribute.Key != "Versicherungsschutz" {
		t.Errorf("Attribut falsch: %+v", groups[0].Attribute)
	}
}

// TestFindDuplicateGroupsSingleExcluded prüft: Gruppen mit < 2 Contracts
// entfallen; leerer Input → leer.
func TestFindDuplicateGroupsSingleExcluded(t *testing.T) {
	unique := activeContract(1, "Einzig", attr("Police", AttrTypeText, "12345"))
	groups := FindDuplicateGroups([]Contract{unique})
	if len(groups) != 0 {
		t.Errorf("eindeutiges Attribut darf keine Gruppe bilden: %+v", groups)
	}
	if g := FindDuplicateGroups(nil); len(g) != 0 {
		t.Errorf("leerer Input: erwartet leer, bekam %+v", g)
	}
	if g := FindDuplicateGroups([]Contract{}); len(g) != 0 {
		t.Errorf("leere Liste: erwartet leer, bekam %+v", g)
	}
}

// TestFindDuplicateGroupsNormalization prüft die Matching-Regeln wie
// REQ-095: Key case-insensitiv, Wert typsensitiv (text case-insensitiv,
// number als Zahl, datum exakt), Typ muss übereinstimmen.
func TestFindDuplicateGroupsNormalization(t *testing.T) {
	t.Run("key case-insensitiv", func(t *testing.T) {
		a := activeContract(1, "A", attr("Schutz", AttrTypeText, "x"))
		b := activeContract(2, "B", attr("schutz", AttrTypeText, "x"))
		if g := FindDuplicateGroups([]Contract{a, b}); len(g) != 1 || len(g[0].Contracts) != 2 {
			t.Errorf("erwartet 1 Gruppe mit 2: %+v", g)
		}
	})

	t.Run("text case-insensitiv", func(t *testing.T) {
		a := activeContract(1, "A", attr("Schutz", AttrTypeText, "Haftpflicht"))
		b := activeContract(2, "B", attr("Schutz", AttrTypeText, "haftpflicht "))
		if g := FindDuplicateGroups([]Contract{a, b}); len(g) != 1 {
			t.Errorf("erwartet 1 Gruppe: %+v", g)
		}
	})

	t.Run("number als zahl (10 = 10.0)", func(t *testing.T) {
		a := activeContract(1, "A", attr("Summe", AttrTypeNumber, "10"))
		b := activeContract(2, "B", attr("Summe", AttrTypeNumber, "10.0"))
		if g := FindDuplicateGroups([]Contract{a, b}); len(g) != 1 {
			t.Errorf("erwartet 1 Gruppe: %+v", g)
		}
	})

	t.Run("datum exakt (1. vs 2. januar → getrennt)", func(t *testing.T) {
		a := activeContract(1, "A", attr("Garantie", AttrTypeDate, "2026-01-01"))
		b := activeContract(2, "B", attr("Garantie", AttrTypeDate, "2026-01-02"))
		if g := FindDuplicateGroups([]Contract{a, b}); len(g) != 0 {
			t.Errorf("verschiedene datum dürfen nicht matchen: %+v", g)
		}
	})

	t.Run("typ-mismatch (text 10 ≠ number 10)", func(t *testing.T) {
		a := activeContract(1, "A", attr("Summe", AttrTypeText, "10"))
		b := activeContract(2, "B", attr("Summe", AttrTypeNumber, "10"))
		if g := FindDuplicateGroups([]Contract{a, b}); len(g) != 0 {
			t.Errorf("typ-mismatch darf nicht matchen: %+v", g)
		}
	})
}

// TestFindDuplicateGroupsOnlyActive prüft: nur aktive Verträge werden
// berücksichtigt (REQ-108, wie REQ-095).
func TestFindDuplicateGroupsOnlyActive(t *testing.T) {
	a := activeContract(1, "A", attr("Schutz", AttrTypeText, "x"))
	cancelled := activeContract(2, "B", attr("Schutz", AttrTypeText, "x"))
	cancelled.Status = StatusCancelled
	pending := activeContract(3, "C", attr("Schutz", AttrTypeText, "x"))
	pending.Status = StatusPending

	if g := FindDuplicateGroups([]Contract{a, cancelled, pending}); len(g) != 0 {
		t.Errorf("erwartet keine Gruppe (nur aktiver Partner zählt): %+v", g)
	}
}

// TestFindDuplicateGroupsDeterministic prüft die determinierte Sortierung
// (Key → Typ → Wert) und dass ein Contract mit mehreren geteilten Attributen
// in mehreren Gruppen erscheint.
func TestFindDuplicateGroupsDeterministic(t *testing.T) {
	a := activeContract(1, "A",
		attr("Zoo", AttrTypeText, "wert"),
		attr("Alpha", AttrTypeText, "wert"),
	)
	b := activeContract(2, "B",
		attr("zoo", AttrTypeText, "WERT"),
		attr("alpha", AttrTypeText, "Wert"),
	)

	g1 := FindDuplicateGroups([]Contract{a, b})
	g2 := FindDuplicateGroups([]Contract{b, a}) // umgekehrte Eingabereihenfolge
	if len(g1) != 2 || len(g2) != 2 {
		t.Fatalf("erwartet 2 Gruppen, bekam %d/%d", len(g1), len(g2))
	}
	// Gleiche Reihenfolge unabhängig von der Eingabereihenfolge. Der
	// Representative ist das Attribut der ersten Begegnung (Design §21),
	// deshalb hier case-insensitiv vergleichen.
	for i := range g1 {
		if !strings.EqualFold(g1[i].Attribute.Key, g2[i].Attribute.Key) {
			t.Errorf("Reihenfolge nicht deterministisch: %+v vs %+v", g1[i].Attribute, g2[i].Attribute)
		}
	}
	if !strings.EqualFold(g1[0].Attribute.Key, "alpha") {
		t.Errorf("erwartet alpha zuerst (case-insensitiv), bekam %q", g1[0].Attribute.Key)
	}
	// Jeder Contract in beiden Gruppen.
	for _, g := range g1 {
		if len(g.Contracts) != 2 {
			t.Errorf("gruppe %q: erwartet 2 Contracts, bekam %d", g.Attribute.Key, len(g.Contracts))
		}
	}
}

// TestFindDuplicateGroupsInvalidAttributesSkipped prüft, dass ungültige
// Attribute (leer/ungeparst) übersprungen werden statt zu panicken
// oder falsche Gruppen zu bilden.
func TestFindDuplicateGroupsInvalidAttributesSkipped(t *testing.T) {
	a := activeContract(1, "A", attr("", AttrTypeText, "x"), attr("Zahl", AttrTypeNumber, "kein"))
	b := activeContract(2, "B", attr("", AttrTypeText, "x"), attr("Zahl", AttrTypeNumber, "auch kaputt"))
	if g := FindDuplicateGroups([]Contract{a, b}); len(g) != 0 {
		t.Errorf("ungültige attribute dürfen keine gruppe bilden: %+v", g)
	}
}
