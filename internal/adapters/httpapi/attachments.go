// Handlers für Dateianhänge (Phase N, REQ-117/118). Alle Routen liegen
// hinter requireAuth (siehe server.go).
package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/steuerlexi/pactvault/internal/core"
)

// handleListAttachments liefert die Anhänge eines Vertrags (REQ-117).
func (s *Server) handleListAttachments(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	if _, err := s.deps.Contracts.Get(r.Context(), id); err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "vertrag nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "anhänge nicht lesbar")
		return
	}
	list, err := s.deps.Attachments.ListByContract(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "anhänge nicht lesbar")
		return
	}
	if list == nil {
		list = []core.Attachment{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"attachments": list})
}

// handleUploadAttachment nimmt einen neuen Anhang per multipart hoch
// (REQ-117). Reihenfolge der Fehler: 404 (Vertrag), 409 (Anzahl-Limit),
// 400/413 (Validierung), 500 (IO).
func (s *Server) handleUploadAttachment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	contract, err := s.deps.Contracts.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "vertrag nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "vertrag nicht lesbar")
		return
	}
	_ = contract // Existenzprüfung genügt; Felder werden nicht gebraucht.

	// Anzahl-Limit früh prüfen (bevor die Datei gelesen wird).
	existing, err := s.deps.Attachments.ListByContract(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "anhänge nicht lesbar")
		return
	}

	// Body-Harte-Grenze (Multipart-Overhead + 1 MB Puffer), damit riesige
	// Uploads nicht das Volume fluten können.
	maxMB := s.deps.MaxUploadMB
	if maxMB <= 0 {
		maxMB = core.DefaultMaxUploadMB
	}
	maxBytes := int64(maxMB) * 1024 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	if err := r.ParseMultipartForm(int64(16) << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "upload zu groß")
			return
		}
		writeError(w, http.StatusBadRequest, "ungültiges multipart-formular (feld \"file\" erforderlich)")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "keine datei gesendet (multipart-feld \"file\" erforderlich)")
		return
	}
	defer file.Close()

	// Geschäftsregeln (reine Logik im Core): Name, Größe, Anzahl.
	if err := core.ValidateAttachment(header.Filename, header.Size, maxMB, len(existing)); err != nil {
		switch {
		case errors.Is(err, core.ErrAttachNameRequired):
			writeError(w, http.StatusBadRequest, "dateiname fehlt")
		case errors.Is(err, core.ErrAttachTooMany):
			writeError(w, http.StatusConflict, fmt.Sprintf("maximal %d anhänge pro vertrag", core.MaxAttachmentsPerContract))
		case errors.Is(err, core.ErrAttachTooLarge):
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("datei größer als %d MB", maxMB))
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	// Storage-Name: zufällige ID + sichere Extension (kein Traversal, REQ-116).
	randID, err := randomHexID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "storage-name konnte nicht erzeugt werden")
		return
	}
	storedName := core.StoredNameFor(header.Filename, randID)

	n, err := s.deps.Files.Save(r.Context(), storedName, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "datei konnte nicht gespeichert werden")
		return
	}

	contentType := contentTypeFor(header)
	// Anzeige-Name: nur der Basisname (Browser senden teils Pfade mit).
	displayName := filepath.Base(strings.TrimSpace(header.Filename))

	a, err := s.deps.Attachments.Create(r.Context(), core.Attachment{
		ContractID:  id,
		Filename:    displayName,
		StoredName:  storedName,
		ContentType: contentType,
		Size:        n,
	})
	if err != nil {
		// Cleanup: keine verwaiste Datei, wenn das Metadata-Insert fällt.
		_ = s.deps.Files.Delete(r.Context(), storedName)
		writeError(w, http.StatusInternalServerError, "anhang konnte nicht gespeichert werden")
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

// handleDownloadAttachment liefert die Datei mit Originalnamen (REQ-117).
func (s *Server) handleDownloadAttachment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	a, err := s.deps.Attachments.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "anhang nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "anhang nicht lesbar")
		return
	}
	rc, err := s.deps.Files.Load(r.Context(), a.StoredName)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "datei fehlt im storage")
			return
		}
		writeError(w, http.StatusInternalServerError, "datei nicht lesbar")
		return
	}
	defer rc.Close()

	ct := a.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", contentDisposition(a.Filename))
	if a.Size > 0 {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", a.Size))
	}
	if _, err := io.Copy(w, rc); err != nil {
		log.Printf("attachments: download id=%d: %v", id, err)
	}
}

// handleDeleteAttachment entfernt Metadaten und Datei (REQ-117/118).
func (s *Server) handleDeleteAttachment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	a, err := s.deps.Attachments.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "anhang nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "anhang nicht lesbar")
		return
	}
	// Datei erst entfernen, wenn der Eintrag sicher weg ist — schlägt das
	// File-Delete fehl, bleibt die DB konsistent (höchstens eine verwaiste
	// Datei, die ein späterer Kaskade-Lauf noch wegräumt).
	if err := s.deps.Attachments.Delete(r.Context(), id); err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "anhang nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "anhang nicht löschbar")
		return
	}
	if err := s.deps.Files.Delete(r.Context(), a.StoredName); err != nil {
		log.Printf("attachments: datei %s nicht gelöscht: %v", a.StoredName, err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// randomHexID liefert 32 Hex-Zeichen aus crypto/rand (Storage-Namen).
func randomHexID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// contentTypeFor nutzt den vom Client gemeldeten Typ, sonst die
// Extension-Zuordnung, sonst application/octet-stream.
func contentTypeFor(header *multipart.FileHeader) string {
	if ct := header.Header.Get("Content-Type"); ct != "" {
		return ct
	}
	if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(header.Filename))); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

// contentDisposition baut den Header mit Originalnamen (ASCII-Fallback +
// RFC-5987-fresh filename* für Umlaute/Sonderzeichen).
func contentDisposition(filename string) string {
	if filename == "" {
		return "attachment"
	}
	var ascii strings.Builder
	for i := 0; i < len(filename); i++ {
		c := filename[i]
		if c < 0x20 || c > 0x7E || c == '"' || c == '\\' {
			ascii.WriteByte('_')
			continue
		}
		ascii.WriteByte(c)
	}
	return fmt.Sprintf("attachment; filename=%q; filename*=UTF-8''%s", ascii.String(), rfc5987(filename))
}

// rfc5987 percent-codiert für filename* (RFC 5987 attr-char-Regel).
func rfc5987(s string) string {
	const safe = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!#$&+-.^_`|~"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if strings.IndexByte(safe, c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteString(fmt.Sprintf("%%%02X", c))
	}
	return b.String()
}
