// Package auth enthält Session-Verwaltung (und später bcrypt/Login).
package auth

import (
	"sync"
	"time"

	"github.com/steuerlexi/pactpilot/internal/core"
)

// InMemorySessionStore implementiert core.SessionStore im Speicher.
// Sessions sind flüchtig (Neustart → erneuter Login) — bewusst für v1 (REQ-041).
type InMemorySessionStore struct {
	mu     sync.Mutex
	tokens map[string]time.Time
}

// Compile-Check: erfüllt den Port.
var _ core.SessionStore = (*InMemorySessionStore)(nil)

// NewInMemorySessionStore erzeugt einen leeren Session-Store.
func NewInMemorySessionStore() *InMemorySessionStore {
	return &InMemorySessionStore{tokens: map[string]time.Time{}}
}

// Create registriert ein Token mit Ablaufzeit.
func (s *InMemorySessionStore) Create(token string, expiry time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[token] = expiry
	return nil
}

// Valid meldet, ob das Token noch gültig ist.
func (s *InMemorySessionStore) Valid(token string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.tokens[token]
	return ok && now.Before(exp)
}

// Delete entfernt ein Token.
func (s *InMemorySessionStore) Delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, token)
}
