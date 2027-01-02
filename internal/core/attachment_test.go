package core

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateAttachment_NameRequired(t *testing.T) {
	for _, name := range []string{"", "   "} {
		if err := ValidateAttachment(name, 100, 25, 0); !errors.Is(err, ErrAttachNameRequired) {
			t.Errorf("Name %q: erwartet ErrAttachNameRequired, bekommen %v", name, err)
		}
	}
}

func TestValidateAttachment_SizeBoundary(t *testing.T) {
	maxByte := int64(25) * 1024 * 1024
	if err := ValidateAttachment("v.pdf", maxByte, 25, 0); err != nil {
		t.Errorf("exakt am Limit sollte passen: %v", err)
	}
	if err := ValidateAttachment("v.pdf", maxByte+1, 25, 0); !errors.Is(err, ErrAttachTooLarge) {
		t.Errorf("1 Byte über Limit: erwartet ErrAttachTooLarge, bekommen %v", err)
	}
	if err := ValidateAttachment("v.pdf", 10, 1, 0); err != nil {
		t.Errorf("10 Bytes bei 1 MB Limit sollte passen: %v", err)
	}
}

func TestValidateAttachment_CountBoundary(t *testing.T) {
	if err := ValidateAttachment("v.pdf", 10, 25, MaxAttachmentsPerContract-1); err != nil {
		t.Errorf("19 vorhandene sollten passen: %v", err)
	}
	if err := ValidateAttachment("v.pdf", 10, 25, MaxAttachmentsPerContract); !errors.Is(err, ErrAttachTooMany) {
		t.Errorf("20 vorhandene: erwartet ErrAttachTooMany, bekommen %v", err)
	}
}

func TestStoredNameFor(t *testing.T) {
	cases := []struct {
		original string
		randID   string
		want     string
	}{
		{"vertrag.pdf", "abc123", "abc123.pdf"},
		{"Foto.PNG", "abc123", "abc123.png"}, // Extension wird kleingeschrieben
		{"ohne-ext", "abc123", "abc123.bin"},
		{"..", "abc123", "abc123.bin"},
		{"../../etc/passwd", "abc123", "abc123.bin"}, // kein Pfad geht durch
		{"/abs/path/dok.txt", "abc123", "abc123.txt"},
		{"tool.verylongext", "abc123", "abc123.bin"}, // >5 Zeichen → .bin
		{"dot.", "abc123", "abc123.bin"},             // leere Extension
		{"weird name (1).pdf", "abc123", "abc123.pdf"},
	}
	for _, c := range cases {
		got := StoredNameFor(c.original, c.randID)
		if got != c.want {
			t.Errorf("StoredNameFor(%q) = %q, erwartet %q", c.original, got, c.want)
		}
		if strings.ContainsAny(got, "/\\") {
			t.Errorf("StoredNameFor(%q) enthält Pfadseparator: %q", c.original, got)
		}
	}
}
