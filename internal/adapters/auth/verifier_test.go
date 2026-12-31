package auth

import "testing"

func TestVerifierFromPlaintext(t *testing.T) {
	v, err := NewVerifier("", "geheim")
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if !v.Configured() {
		t.Error("erwartet konfiguriert")
	}
	if !v.Verify("geheim") {
		t.Error("erwartet true für richtiges Passwort")
	}
	if v.Verify("falsch") {
		t.Error("erwartet false für falsches Passwort")
	}
}

func TestVerifierFromExistingHash(t *testing.T) {
	orig, err := NewVerifier("", "meinpass")
	if err != nil {
		t.Fatalf("new orig: %v", err)
	}
	v, err := NewVerifier(string(orig.hash), "")
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if !v.Verify("meinpass") {
		t.Error("erwartet true")
	}
	if v.Verify("falsch") {
		t.Error("erwartet false")
	}
}

func TestVerifierNotConfigured(t *testing.T) {
	v, err := NewVerifier("", "")
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if v.Configured() {
		t.Error("erwartet nicht konfiguriert")
	}
	if v.Verify("irgendwas") {
		t.Error("erwartet false wenn nicht konfiguriert")
	}
}
