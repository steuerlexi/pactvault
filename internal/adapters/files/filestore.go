// Package files ist der Dateisystem-Store für Anhang-Dateien (REQ-116).
// Dateien liegen außer der DB; Storage-Namen sind vom Core erzeugt und
// enthalten nie Pfadkomponenten — der Store lehnt alles andere strikt ab.
package files

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/steuerlexi/pactvault/internal/core"
)

// FileStore schreibt und liest Anhang-Dateien unterhalb eines Basis-Dirs.
type FileStore struct {
	dir string
}

// Compile-Check: Store implementiert den Port.
var _ core.FileStore = (*FileStore)(nil)

// NewFileStore erzeugt einen Store unterhalb dir (wird lazy angelegt).
func NewFileStore(dir string) *FileStore {
	return &FileStore{dir: dir}
}

// safePath prüft den Storage-Namen und liefert den absoluten Zielpfad.
// Nur ein einfacher Dateiname ist erlaubt (kein Separator, kein "..").
func (f *FileStore) safePath(storedName string) (string, error) {
	if storedName == "" || storedName == "." || storedName == ".." ||
		strings.ContainsAny(storedName, `/\`) || filepath.Base(storedName) != storedName {
		return "", fmt.Errorf("files: ungültiger stored name %q", storedName)
	}
	return filepath.Join(f.dir, storedName), nil
}

// Save schreibt die Daten (temp + rename) und liefert die Byte-Zahl.
func (f *FileStore) Save(_ context.Context, storedName string, data io.Reader) (int64, error) {
	path, err := f.safePath(storedName)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(f.dir, 0o750); err != nil {
		return 0, fmt.Errorf("files: mkdir: %w", err)
	}
	tmp, err := os.CreateTemp(f.dir, ".upload-*")
	if err != nil {
		return 0, fmt.Errorf("files: temp: %w", err)
	}
	tmpName := tmp.Name()
	n, err := io.Copy(tmp, data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmpName)
		return 0, fmt.Errorf("files: write: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return 0, fmt.Errorf("files: rename: %w", err)
	}
	return n, nil
}

// Load öffnet eine Datei; Unbekanntes → core.ErrNotFound.
func (f *FileStore) Load(_ context.Context, storedName string) (io.ReadCloser, error) {
	path, err := f.safePath(storedName)
	if err != nil {
		return nil, err
	}
	fh, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, core.ErrNotFound
		}
		return nil, fmt.Errorf("files: open: %w", err)
	}
	return fh, nil
}

// Delete entfernt eine Datei; Unbekanntes ist kein Fehler (idempotent).
func (f *FileStore) Delete(_ context.Context, storedName string) error {
	path, err := f.safePath(storedName)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("files: remove: %w", err)
	}
	return nil
}
