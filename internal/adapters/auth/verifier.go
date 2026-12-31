package auth

import (
	"golang.org/x/crypto/bcrypt"
)

// Verifier vergleicht Passwörter gegen einen bcrypt-Hash (REQ-040).
type Verifier struct {
	hash []byte
}

// NewVerifier erzeugt einen Verifier. Ist hash gesetzt, wird dieser direkt
// benutzt; sonst wird plaintext einmalig (in-memory) gehasht. Sind beide leer,
// wird (nil, nil) zurückgegeben — Auth ist dann deaktiviert.
func NewVerifier(hash, plaintext string) (*Verifier, error) {
	if hash != "" {
		return &Verifier{hash: []byte(hash)}, nil
	}
	if plaintext != "" {
		h, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		return &Verifier{hash: h}, nil
	}
	return nil, nil
}

// Configured meldet, ob ein Passwort gesetzt ist.
func (v *Verifier) Configured() bool {
	return v != nil && len(v.hash) > 0
}

// Verify prüft das Passwort gegen den Hash.
func (v *Verifier) Verify(password string) bool {
	if !v.Configured() {
		return false
	}
	return bcrypt.CompareHashAndPassword(v.hash, []byte(password)) == nil
}
