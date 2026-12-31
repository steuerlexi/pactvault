package core

import (
	"sort"
	"strconv"
	"strings"
)

// groupKey ist der normalisierte Gruppenschlüssel eines Attributs:
// Schlüssel case-insensitiv (getrimmt), Typ, Wert typsensitiv normalisiert.
type groupKey struct {
	key string
	typ AttributeType
	val string
}

// normalizeAttrKey normalisiert ein Attribut zu einem Gruppenschlüssel.
// Regeln wie REQ-095/REQ-108: Schlüssel case-insensitiv getrimmt; Wert
// typsensitiv — text case-insensitiv getrimmt, number als Zahl (also
// „10" = „10.0"), datum exakt getrimmt. ok=false für ungültige Attribute
// (leerer Schlüssel/Wert, unparsebare Zahl) — sie werden übersprungen.
func normalizeAttrKey(a Attribute) (groupKey, bool) {
	key := strings.ToLower(strings.TrimSpace(a.Key))
	val := strings.TrimSpace(a.Value)
	if key == "" || val == "" {
		return groupKey{}, false
	}
	switch a.Type {
	case AttrTypeText:
		return groupKey{key: key, typ: a.Type, val: strings.ToLower(val)}, true
	case AttrTypeNumber:
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return groupKey{}, false
		}
		return groupKey{key: key, typ: a.Type, val: strconv.FormatFloat(f, 'f', -1, 64)}, true
	case AttrTypeDate:
		return groupKey{key: key, typ: a.Type, val: val}, true
	default:
		return groupKey{}, false
	}
}

// FindDuplicateGroups gruppiert alle aktiven Contracts nach geteilten
// Attributen (REQ-108) — gleiche Matching-Regeln wie
// FindDuplicateAttributes (REQ-095): Schlüssel case-insensitiv, Wert
// typsensitiv normalisiert, Typ muss übereinstimmen. Nur aktive Contracts;
// ein Contract zählt pro Gruppe nur einmal und erscheint in mehreren
// Gruppen, wenn er mehrere geteilte Attribute hat. Gruppen mit weniger als
// 2 Contracts entfallen. Die Reihenfolge ist deterministisch: Gruppen nach
// Schlüssel (case-insensitiv) → Typ → normalisiertem Wert, Contracts
// innerhalb einer Gruppe nach ID.
func FindDuplicateGroups(all []Contract) []AttributeMatch {
	type entry struct {
		attr Attribute
		ids  []int64
		seen map[int64]bool
	}
	byID := map[int64]Contract{}
	index := map[groupKey]*entry{}
	order := []groupKey{}

	for _, c := range all {
		if c.Status != StatusActive {
			continue
		}
		byID[c.ID] = c
		for _, a := range c.Attributes {
			k, ok := normalizeAttrKey(a)
			if !ok {
				continue
			}
			e, ok := index[k]
			if !ok {
				e = &entry{attr: a, seen: map[int64]bool{}}
				index[k] = e
				order = append(order, k)
			}
			if !e.seen[c.ID] {
				e.seen[c.ID] = true
				e.ids = append(e.ids, c.ID)
			}
		}
	}

	out := []AttributeMatch{}
	for _, k := range order {
		e := index[k]
		if len(e.ids) < 2 {
			continue
		}
		ids := make([]int64, len(e.ids))
		copy(ids, e.ids)
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		contracts := make([]Contract, 0, len(ids))
		for _, id := range ids {
			contracts = append(contracts, byID[id])
		}
		out = append(out, AttributeMatch{Attribute: e.attr, Contracts: contracts})
	}

	// Deterministische Gruppen-Reihenfolge: Key → Typ → normalisierter Wert.
	sort.Slice(out, func(i, j int) bool {
		ki, _ := normalizeAttrKey(out[i].Attribute)
		kj, _ := normalizeAttrKey(out[j].Attribute)
		if ki.key != kj.key {
			return ki.key < kj.key
		}
		if ki.typ != kj.typ {
			return ki.typ < kj.typ
		}
		return ki.val < kj.val
	})
	return out
}
