package core

import (
	"errors"
	"strings"
	"time"
)

// Anhang-Limits (REQ-115).
const (
	// MaxAttachmentsPerContract ist die harte Obergrenze pro Vertrag.
	MaxAttachmentsPerContract = 20
	// DefaultMaxUploadMB ist der Default für PACTVAULT_MAX_UPLOAD_MB.
	DefaultMaxUploadMB = 25
)

// Anhang-Validierungsfehler (REQ-115).
var (
	ErrAttachNameRequired = errors.New("dateiname ist erforderlich")
	ErrAttachTooLarge     = errors.New("datei ist zu groß")
	ErrAttachTooMany      = errors.New("zu viele anhänge (maximal 20 pro vertrag)")
)

// Attachment ist der Metadaten-Datensatz eines Dateianhangs (REQ-115).
// StoredName ist der Storage-Dateiname (UUID-basiert) und wird nie ans
// Frontend/JSON ausgeliefert — der Originalname (Filename) ist der
// Anzeigename.
type Attachment struct {
	ID          int64     `json:"id"`
	ContractID  int64     `json:"contract_id"`
	Filename    string    `json:"filename"`
	StoredName  string    `json:"-"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
}

// ValidateAttachment prüft einen neuen Anhang gegen die Geschäftsregeln
// (REQ-115): Name erforderlich, Größen-Limit, Anzahl-Limit. Reine
// Logik ohne IO — die HTTP-Schicht mappt die Fehler auf 400/409/413.
func ValidateAttachment(filename string, size int64, maxMB int, existing int) error {
	if strings.TrimSpace(filename) == "" {
		return ErrAttachNameRequired
	}
	if existing >= MaxAttachmentsPerContract {
		return ErrAttachTooMany
	}
	if maxMB <= 0 {
		maxMB = DefaultMaxUploadMB
	}
	if size > int64(maxMB)*1024*1024 {
		return ErrAttachTooLarge
	}
	return nil
}

// StoredNameFor baut den Storage-Namen aus einer zufälligen ID und der
// (geprüften) Extension der Originaldatei (REQ-116). Die Extension muss
// 1–5 Zeichen aus [a-zA-Z0-9] sein und wird kleingeschrieben; alles
// andere ergibt ".bin". Pfadkomponenten (/ und \) werden verworfen —
// der Resultat-Name enthält nie einen Separator.
func StoredNameFor(originalFilename string, randID string) string {
	base := originalFilename
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	ext := ""
	if i := strings.LastIndex(base, "."); i >= 0 && i < len(base)-1 {
		ext = base[i+1:]
	}
	if !validExtension(ext) {
		return randID + ".bin"
	}
	return randID + "." + strings.ToLower(ext)
}

// validExtension prüft: 1–5 Zeichen, nur Buchstaben/Ziffern.
func validExtension(ext string) bool {
	if len(ext) == 0 || len(ext) > 5 {
		return false
	}
	for _, r := range ext {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}
