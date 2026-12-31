package auth

import (
	"testing"
	"time"
)

func TestInMemorySessionStore(t *testing.T) {
	s := NewInMemorySessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if err := s.Create("tok", now.Add(time.Hour)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if !s.Valid("tok", now) {
		t.Error("erwartet gültig innerhalb expiry")
	}
	if s.Valid("tok", now.Add(2*time.Hour)) {
		t.Error("erwartet abgelaufen nach expiry")
	}
	if s.Valid("anderes", now) {
		t.Error("erwartet ungültig für unbekanntes token")
	}
	s.Delete("tok")
	if s.Valid("tok", now) {
		t.Error("erwartet ungültig nach delete")
	}
}
