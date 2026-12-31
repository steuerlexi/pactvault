// Package core enthält die pure Domänenlogik von PactVault.
//
// Wichtig: core/ darf keine IO-, Framework- oder DB-Imports haben. Alle
// Entscheidungen (Validierung, Kosten, Fälligkeit, Statistik) leben hier und
// werden von den adapters/ nur aufgerufen. Zeit kommt immer als Parameter.
package core

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Cycle beschreibt den Zahlungszyklus eines Contracts.
type Cycle string

const (
	CycleMonthly    Cycle = "monatlich"
	CycleQuarterly  Cycle = "vierteljaehrlich"
	CycleHalfYearly Cycle = "halbjahrlich"
	CycleYearly     Cycle = "jaehrlich"
)

// ValidCycles gibt alle gültigen Zyklen in stabiler Reihenfolge zurück.
func ValidCycles() []Cycle {
	return []Cycle{CycleMonthly, CycleQuarterly, CycleHalfYearly, CycleYearly}
}

// Valid meldet, ob c ein bekannter Zyklus ist.
func (c Cycle) Valid() bool {
	switch c {
	case CycleMonthly, CycleQuarterly, CycleHalfYearly, CycleYearly:
		return true
	}
	return false
}

// Months gibt die Zykluslänge in Monaten zurück.
func (c Cycle) Months() int {
	switch c {
	case CycleQuarterly:
		return 3
	case CycleHalfYearly:
		return 6
	case CycleYearly:
		return 12
	default:
		return 1
	}
}

// Status beschreibt den Zustand eines Contracts.
type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
	StatusPending   Status = "pending"
)

// ValidStatuses gibt alle gültigen Status in stabiler Reihenfolge zurück.
func ValidStatuses() []Status {
	return []Status{StatusActive, StatusCancelled, StatusPending}
}

// Valid meldet, ob s ein bekannter Status ist.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusCancelled, StatusPending:
		return true
	}
	return false
}

// AttributeType beschreibt den Werttyp eines freien Attributs (REQ-093).
type AttributeType string

const (
	AttrTypeText   AttributeType = "text"
	AttrTypeNumber AttributeType = "number"
	AttrTypeDate   AttributeType = "date"
)

// Limits für freie Vertrag-Attribute (REQ-094).
const (
	MaxAttributes   = 20  // maximale Anzahl Attribute pro Vertrag
	MaxAttrKeyLen   = 40  // maximale Länge des Attribut-Schlüssels (Zeichen)
	MaxAttrValueLen = 200 // maximale Länge des Attribut-Wertes (Zeichen)
)

// MaxNoticeMonths ist die maximale Kündigungsfrist in Monaten (REQ-105).
const MaxNoticeMonths = 24

// Attribute ist ein freies, typisiertes Schlüssel-Wert-Feld eines Contracts
// (z. B. Versicherungsschutz, Garantie bis). Die Liste ist geordnet.
type Attribute struct {
	Key   string        `json:"key"`
	Type  AttributeType `json:"type"`
	Value string        `json:"value"`
}

// Contract ist ein Vertrag / Abo.
type Contract struct {
	ID               int64       `json:"id"`
	Name             string      `json:"name"`
	Category         string      `json:"category"`
	Provider         string      `json:"provider"`
	Cost             float64     `json:"cost"`
	Cycle            Cycle       `json:"cycle"`
	NextPayment      *time.Time  `json:"next_payment"`
	NoticeMonths     int         `json:"notice_months"` // Kündigungsfrist in Monaten (0 = aus, REQ-105)
	Logo             string      `json:"logo"`
	URL              string      `json:"url"`
	Details          string      `json:"details"`
	Status           Status      `json:"status"`
	Attributes       []Attribute `json:"attributes"`
	LastReminderDate *time.Time  `json:"-"` // intern (Reminder-Idempotenz)
	// LastCancellationReminderDate ist die Idempotenz der Kündigungs-Erinnerung
	// — unabhängig von LastReminderDate (REQ-107).
	LastCancellationReminderDate *time.Time `json:"-"`
	CreatedAt                    time.Time  `json:"created_at"`
	UpdatedAt                    time.Time  `json:"updated_at"`
}

// Validierungs- und Domain-Fehler (REQ-008).
var (
	ErrNotFound         = errors.New("nicht gefunden")
	ErrNameRequired     = errors.New("name ist erforderlich")
	ErrCategoryRequired = errors.New("category ist erforderlich")
	ErrCostPositive     = errors.New("cost muss größer als 0 sein")
	ErrInvalidCycle     = errors.New("ungültiger cycle")
	ErrInvalidStatus    = errors.New("ungültiger status")
	// ErrNoticeMonthsRange verbietet Fristen außerhalb 1..24 (REQ-105);
	// 0 bedeutet „keine Frist".
	ErrNoticeMonthsRange = errors.New("notice_months muss zwischen 1 und 24 liegen (0 = keine frist)")
)

// Attribut-Validierungsfehler (REQ-094).
var (
	ErrAttrTooMany       = errors.New("zu viele attribute (maximal 20)")
	ErrAttrKeyRequired   = errors.New("attribut-key ist erforderlich")
	ErrAttrKeyTooLong    = errors.New("attribut-key darf höchstens 40 zeichen haben")
	ErrAttrValueRequired = errors.New("attribut-wert ist erforderlich")
	ErrAttrValueTooLong  = errors.New("attribut-wert darf höchstens 200 zeichen haben")
	ErrAttrInvalidType   = errors.New("ungültiger attribut-typ (text/number/date)")
	ErrAttrInvalidNumber = errors.New("attribut-wert muss eine Zahl sein")
	ErrAttrInvalidDate   = errors.New("attribut-wert muss ein datum im format JJJJ-MM-TT sein")
	ErrAttrDuplicateKey  = errors.New("attribut-key kommt in diesem vertrag mehrfach vor")
)

// Validate prüft einen Contract gegen die Geschäftsregeln (REQ-001, REQ-008,
// REQ-094).
func Validate(c Contract) error {
	if strings.TrimSpace(c.Name) == "" {
		return ErrNameRequired
	}
	if strings.TrimSpace(c.Category) == "" {
		return ErrCategoryRequired
	}
	if c.Cost <= 0 {
		return ErrCostPositive
	}
	if !c.Cycle.Valid() {
		return ErrInvalidCycle
	}
	if !c.Status.Valid() {
		return ErrInvalidStatus
	}
	if c.NoticeMonths < 0 || c.NoticeMonths > MaxNoticeMonths {
		return ErrNoticeMonthsRange
	}
	return validateAttributes(c.Attributes)
}

// validateAttributes prüft die freie Attributliste eines Contracts (REQ-094).
// Regeln: max. 20 Attribute; Schlüssel/Wert nicht leer und innerhalb der
// Längenlimits; gültiger Typ; number-Wert als Zahl, date-Wert als JJJJ-MM-TT
// parsebar; keine Doppel-Schlüssel (case-insensitiv) im selben Vertrag.
func validateAttributes(attrs []Attribute) error {
	if len(attrs) > MaxAttributes {
		return ErrAttrTooMany
	}
	seen := make(map[string]bool, len(attrs))
	for _, a := range attrs {
		key := strings.TrimSpace(a.Key)
		val := strings.TrimSpace(a.Value)
		if key == "" {
			return ErrAttrKeyRequired
		}
		if utf8.RuneCountInString(key) > MaxAttrKeyLen {
			return ErrAttrKeyTooLong
		}
		if val == "" {
			return ErrAttrValueRequired
		}
		if utf8.RuneCountInString(val) > MaxAttrValueLen {
			return ErrAttrValueTooLong
		}
		switch a.Type {
		case AttrTypeText:
			// Jeder nicht-leere Text ist gültig.
		case AttrTypeNumber:
			if _, err := strconv.ParseFloat(val, 64); err != nil {
				return ErrAttrInvalidNumber
			}
		case AttrTypeDate:
			if _, err := time.Parse("2006-01-02", val); err != nil {
				return ErrAttrInvalidDate
			}
		default:
			return ErrAttrInvalidType
		}
		lk := strings.ToLower(key)
		if seen[lk] {
			return ErrAttrDuplicateKey
		}
		seen[lk] = true
	}
	return nil
}

// AttributeMatch fasst ein Attribut des Ziel-Contracts mit anderen aktiven
// Contracts zusammen, die dasselbe Attribut teilen (REQ-095).
type AttributeMatch struct {
	Attribute Attribute  `json:"attribute"` // das gemeinsame Attribut (aus dem Ziel-Contract)
	Contracts []Contract `json:"contracts"` // andere aktive Contracts mit gleichem Attribut
}

// FindDuplicateAttributes findet andere aktive Contracts, die mindestens ein
// Attribut mit target teilen (REQ-095). Nur aktive Contracts werden betrachtet
// (sowohl target als auch Kandidaten). Schlüssel werden case-insensitiv
// normalisiert, Werte typsensitiv (text case-insensitiv, number als Zahl,
// datum exakt). Target und Kandidaten mit unterschiedlichem Attribut-Typ
// matchen nicht. Das target selbst wird ausgeschlossen; ein Treffer-Contract
// erscheint nur einmal pro Match.
func FindDuplicateAttributes(target Contract, all []Contract) []AttributeMatch {
	if target.Status != StatusActive {
		return []AttributeMatch{}
	}
	matches := []AttributeMatch{}
	for _, ta := range target.Attributes {
		hits := []Contract{}
		for _, c := range all {
			if c.ID == target.ID || c.Status != StatusActive {
				continue
			}
			for _, ca := range c.Attributes {
				if attrEqual(ta, ca) {
					hits = append(hits, c)
					break // Contract zählt nur einmal pro Attribut
				}
			}
		}
		if len(hits) > 0 {
			matches = append(matches, AttributeMatch{Attribute: ta, Contracts: hits})
		}
	}
	return matches
}

// attrEqual vergleicht zwei Attribute auf Gleichheit: Schlüssel
// case-insensitiv (getrimmt), Typ gleich, Wert typsensitiv normalisiert.
func attrEqual(a, b Attribute) bool {
	if !strings.EqualFold(strings.TrimSpace(a.Key), strings.TrimSpace(b.Key)) {
		return false
	}
	if a.Type != b.Type {
		return false
	}
	switch a.Type {
	case AttrTypeText:
		return strings.EqualFold(strings.TrimSpace(a.Value), strings.TrimSpace(b.Value))
	case AttrTypeNumber:
		fa, err1 := strconv.ParseFloat(strings.TrimSpace(a.Value), 64)
		fb, err2 := strconv.ParseFloat(strings.TrimSpace(b.Value), 64)
		return err1 == nil && err2 == nil && fa == fb
	case AttrTypeDate:
		return strings.TrimSpace(a.Value) == strings.TrimSpace(b.Value)
	}
	return false
}
