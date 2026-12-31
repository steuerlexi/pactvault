// Package oidc baut den OpenID-Connect-Relying-Party-Client (Story G-02).
//
// Der Client ist generisch (Issuer + Client-ID + Secret via Env) und
// unterstützt Authorization Code Flow mit PKCE. Die Bibliothek
// github.com/zitadel/oidc/v3 übernimmt Discovery, ID-Token-Validierung und
// State/PKCE-Cookie-Handling.
package oidc

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"strings"

	"github.com/zitadel/oidc/v3/pkg/client/rp"
	httphelper "github.com/zitadel/oidc/v3/pkg/http"
	"github.com/zitadel/oidc/v3/pkg/oidc"
)

// Config sind die OIDC-Einstellungen (aus config.Config gemappt).
type Config struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       string //逗号-getrennt, z.B. "openid profile email"
}

// Configured meldet, ob OIDC konfiguriert ist (Issuer + Client-ID gesetzt).
func (c Config) Configured() bool {
	return strings.TrimSpace(c.Issuer) != "" && strings.TrimSpace(c.ClientID) != ""
}

// scopeList parst die Scopes-Config in eine Slice. Default: openid profile email.
func (c Config) scopeList() []string {
	if strings.TrimSpace(c.Scopes) == "" {
		return []string{"openid", "profile", "email"}
	}
	parts := strings.Split(c.Scopes, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return []string{"openid", "profile", "email"}
	}
	return out
}

// Provider kapselt den OIDC-Relying-Party.
type Provider struct {
	rp rp.RelyingParty
}

// NewRelyingParty baut den OIDC-Provider (Discovery + PKCE + Cookie-Handler).
// Der Cookie-Handler-Key wird zufällig generiert (State/PKCE-Cookies sind
// flüchtig wie die Sessions — ein Neustart invalidiert laufende Logins, ist
// aber unkritisch).
func NewRelyingParty(ctx context.Context, cfg Config) (*Provider, error) {
	if !cfg.Configured() {
		return nil, errors.New("oidc nicht konfiguriert (Issuer/Client-ID fehlen)")
	}

	// 32-Byte-Key für den Cookie-Handler (State + PKCE-Verifier).
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	// Mitsecure nur wenn Redirect über HTTPS — hier bewusst unsecure, damit
	// die App auch hinter einem lokalen HTTP-Test-Proxy funktioniert.
	cookieHandler := httphelper.NewCookieHandler(key, key, httphelper.WithUnsecure())

	provider, err := rp.NewRelyingPartyOIDC(
		ctx,
		cfg.Issuer,
		cfg.ClientID,
		cfg.ClientSecret,
		cfg.RedirectURI,
		cfg.scopeList(),
		rp.WithCookieHandler(cookieHandler),
		rp.WithPKCE(cookieHandler),
		rp.WithErrorHandler(rp.DefaultErrorHandler),
	)
	if err != nil {
		return nil, err
	}

	return &Provider{rp: provider}, nil
}

// LoginHandler liefert den Handler, der zum Provider redirectet
// (AuthURLHandler). stateFn erzeugt den State-Wert.
func (p *Provider) LoginHandler(stateFn func() string) http.HandlerFunc {
	return rp.AuthURLHandler(stateFn, p.rp)
}

// CallbackHandler liefert den Handler für den Code-Exchange. Der Callback
// wird nach erfolgreichem Exchange + ID-Token-Validierung aufgerufen.
func (p *Provider) CallbackHandler(onSuccess func(w http.ResponseWriter, r *http.Request, claims *oidc.IDTokenClaims)) http.HandlerFunc {
	return rp.CodeExchangeHandler[*oidc.IDTokenClaims](
		func(w http.ResponseWriter, r *http.Request, tokens *oidc.Tokens[*oidc.IDTokenClaims], state string, rp rp.RelyingParty) {
			onSuccess(w, r, tokens.IDTokenClaims)
		},
		p.rp,
	)
}
