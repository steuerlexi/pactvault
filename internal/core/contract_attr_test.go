package core

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// baseContract liefert einen minimal gültigen Contract für Attribut-Tests.
func baseContract() Contract {
	return Contract{
		Name:     "Hausrat",
		Category: "Versicherung",
		Cost:     30,
		Cycle:    CycleMonthly,
		Status:   StatusActive,
	}
}

func attr(k string, t AttributeType, v string) Attribute {
	return Attribute{Key: k, Type: t, Value: v}
}

// --- Validierung (REQ-094) ---

func TestValidateAttributesOK(t *testing.T) {
	c := baseContract()
	c.Attributes = []Attribute{
		attr("Versicherungsschutz", AttrTypeText, "Hausrat"),
		attr("Summe", AttrTypeNumber, "500000"),
		attr("Garantie bis", AttrTypeDate, "2028-06-30"),
	}
	if err := Validate(c); err != nil {
		t.Fatalf("gültige attribute sollten bestehen, bekam %v", err)
	}
}

func TestValidateAttributesLimits(t *testing.T) {
	tests := []struct {
		name  string
		attrs []Attribute
		want  error
	}{
		{"mehr als 20", repeatAttrs(21), ErrAttrTooMany},
		{"key leer", []Attribute{attr("  ", AttrTypeText, "x")}, ErrAttrKeyRequired},
		{"value leer", []Attribute{attr("k", AttrTypeText, "   ")}, ErrAttrValueRequired},
		{"key zu lang", []Attribute{attr(repeatStr("a", MaxAttrKeyLen+1), AttrTypeText, "x")}, ErrAttrKeyTooLong},
		{"value zu lang", []Attribute{attr("k", AttrTypeText, repeatStr("a", MaxAttrValueLen+1))}, ErrAttrValueTooLong},
		{"typ ungültig", []Attribute{attr("k", AttributeType("boole"), "x")}, ErrAttrInvalidType},
		{"zahl ungültig", []Attribute{attr("k", AttrTypeNumber, "abc")}, ErrAttrInvalidNumber},
		{"datum ungültig", []Attribute{attr("k", AttrTypeDate, "31.12.2026")}, ErrAttrInvalidDate},
		{"doppel-key", []Attribute{attr("Schutz", AttrTypeText, "a"), attr("schutz", AttrTypeText, "b")}, ErrAttrDuplicateKey},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := baseContract()
			c.Attributes = tc.attrs
			if err := Validate(c); !errors.Is(err, tc.want) {
				t.Errorf("erwartet %v, bekam %v", tc.want, err)
			}
		})
	}
}

func TestValidateAttributesExactLimits(t *testing.T) {
	// Genau an der Grenze muss es erlaubt sein.
	c := baseContract()
	c.Attributes = []Attribute{
		attr(repeatStr("k", MaxAttrKeyLen), AttrTypeText, repeatStr("w", MaxAttrValueLen)),
	}
	if err := Validate(c); err != nil {
		t.Fatalf("Grenzwerte sollten gelten, bekam %v", err)
	}
}

func TestValidateAttributesEmptyOK(t *testing.T) {
	c := baseContract() // keine attribute
	if err := Validate(c); err != nil {
		t.Fatalf("leere attribute sollten bestehen, bekam %v", err)
	}
}

// --- Duplikat-Erkennung (REQ-095) ---

func TestFindDuplicateAttributesTextCaseInsensitive(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Versicherungsschutz", AttrTypeText, "Hausrat")}

	other := baseContract()
	other.ID = 2
	other.Name = "Hausrat Plus"
	other.Attributes = []Attribute{attr("VERSICHERUNGSSCHUTZ", AttrTypeText, "  hausrat  ")}

	matches := FindDuplicateAttributes(target, []Contract{target, other})
	if len(matches) != 1 {
		t.Fatalf("erwartet 1 match, bekam %d", len(matches))
	}
	if len(matches[0].Contracts) != 1 || matches[0].Contracts[0].ID != 2 {
		t.Errorf("falscher treffer: %+v", matches[0].Contracts)
	}
}

func TestFindDuplicateAttributesNumberAsFloat(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Summe", AttrTypeNumber, "500000")}

	other := baseContract()
	other.ID = 2
	other.Attributes = []Attribute{attr("summe", AttrTypeNumber, "500000.0")}

	matches := FindDuplicateAttributes(target, []Contract{target, other})
	if len(matches) != 1 || len(matches[0].Contracts) != 1 {
		t.Fatalf("500000 == 500000.0 sollte matchen, bekam %+v", matches)
	}
}

func TestFindDuplicateAttributesDateExact(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Garantie bis", AttrTypeDate, "2028-06-30")}

	same := baseContract()
	same.ID = 2
	same.Attributes = []Attribute{attr("garantie bis", AttrTypeDate, "2028-06-30")}

	diff := baseContract()
	diff.ID = 3
	diff.Attributes = []Attribute{attr("garantie bis", AttrTypeDate, "2029-01-01")}

	matches := FindDuplicateAttributes(target, []Contract{target, same, diff})
	if len(matches) != 1 || len(matches[0].Contracts) != 1 || matches[0].Contracts[0].ID != 2 {
		t.Errorf("nur exaktes datum soll matchen, bekam %+v", matches)
	}
}

func TestFindDuplicateAttributesOnlyActive(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Schutz", AttrTypeText, "Hausrat")}

	cancelled := baseContract()
	cancelled.ID = 2
	cancelled.Status = StatusCancelled
	cancelled.Attributes = []Attribute{attr("schutz", AttrTypeText, "hausrat")}

	pending := baseContract()
	pending.ID = 3
	pending.Status = StatusPending
	pending.Attributes = []Attribute{attr("schutz", AttrTypeText, "hausrat")}

	matches := FindDuplicateAttributes(target, []Contract{target, cancelled, pending})
	if len(matches) != 0 {
		t.Errorf("cancelled/pending sollten nicht matchen, bekam %+v", matches)
	}
}

func TestFindDuplicateAttributesTargetInactive(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Status = StatusCancelled
	target.Attributes = []Attribute{attr("Schutz", AttrTypeText, "Hausrat")}

	other := baseContract()
	other.ID = 2
	other.Attributes = []Attribute{attr("schutz", AttrTypeText, "hausrat")}

	if m := FindDuplicateAttributes(target, []Contract{target, other}); len(m) != 0 {
		t.Errorf("inaktives target sollte keine matches liefern, bekam %+v", m)
	}
}

func TestFindDuplicateAttributesExcludesSelf(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Schutz", AttrTypeText, "Hausrat")}

	// Nur der target selbst in der Liste → keine matches (kein Selbsttreffer).
	if m := FindDuplicateAttributes(target, []Contract{target}); len(m) != 0 {
		t.Errorf("target selbst sollte ausgeschlossen sein, bekam %+v", m)
	}
}

func TestFindDuplicateAttributesMultipleAttributes(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{
		attr("Schutz", AttrTypeText, "Hausrat"),
		attr("Summe", AttrTypeNumber, "500000"),
	}

	other := baseContract()
	other.ID = 2
	other.Attributes = []Attribute{
		attr("schutz", AttrTypeText, "hausrat"),
		attr("summe", AttrTypeNumber, "250000"), // anders → kein match
	}

	matches := FindDuplicateAttributes(target, []Contract{target, other})
	if len(matches) != 1 {
		t.Fatalf("nur 'schutz' soll matchen, bekam %d matches", len(matches))
	}
	if matches[0].Attribute.Key != "Schutz" {
		t.Errorf("falsches attribut gematcht: %v", matches[0].Attribute)
	}
}

func TestFindDuplicateAttributesContractCountedOnce(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Schutz", AttrTypeText, "Hausrat")}

	// Other hat denselben normalisierten wert unter zwei variationen.
	other := baseContract()
	other.ID = 2
	other.Attributes = []Attribute{
		attr("schutz", AttrTypeText, "hausrat"),
		attr("SCHUTZ", AttrTypeText, "HAUSRAT"),
	}

	matches := FindDuplicateAttributes(target, []Contract{target, other})
	if len(matches) != 1 || len(matches[0].Contracts) != 1 {
		t.Errorf("contract sollte nur einmal occurrence, bekam %+v", matches)
	}
}

func TestFindDuplicateAttributesTypeMustMatch(t *testing.T) {
	target := baseContract()
	target.ID = 1
	target.Attributes = []Attribute{attr("Wert", AttrTypeText, "123")}

	// Gleiches key, gleicher wert-string, aber anderer typ → kein match.
	other := baseContract()
	other.ID = 2
	other.Attributes = []Attribute{attr("wert", AttrTypeNumber, "123")}

	if m := FindDuplicateAttributes(target, []Contract{target, other}); len(m) != 0 {
		t.Errorf("unterschiedliche typen sollen nicht matchen, bekam %+v", m)
	}
}

// --- Helper ---

func repeatAttrs(n int) []Attribute {
	out := make([]Attribute, 0, n)
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		key := "k" + strconv.Itoa(i)
		for seen[key] { // sichergehen, dass alle keys eindeutig sind
			key += "x"
		}
		seen[key] = true
		out = append(out, attr(key, AttrTypeText, "x"))
	}
	return out
}

func repeatStr(s string, n int) string {
	return strings.Repeat(s, n)
}
