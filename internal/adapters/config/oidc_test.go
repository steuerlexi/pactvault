package config

import (
	"os"
	"testing"
)

func TestConfigOIDCDefaults(t *testing.T) {
	clearEnv(t)
	for _, k := range []string{"PACTVAULT_OIDC_ISSUER", "PACTVAULT_OIDC_CLIENT_ID", "PACTVAULT_OIDC_CLIENT_SECRET", "PACTVAULT_OIDC_REDIRECT_URI", "PACTVAULT_OIDC_SCOPES"} {
		os.Unsetenv(k)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.OIDCIssuer != "" || cfg.OIDCClientID != "" || cfg.OIDCClientSecret != "" {
		t.Errorf("oidc-defaults sollten leer sein: %+v", cfg)
	}
}

func TestConfigOIDCFromEnv(t *testing.T) {
	clearEnv(t)
	os.Setenv("PACTVAULT_OIDC_ISSUER", "https://id.example.com")
	os.Setenv("PACTVAULT_OIDC_CLIENT_ID", "pactvault")
	os.Setenv("PACTVAULT_OIDC_CLIENT_SECRET", "secret123")
	os.Setenv("PACTVAULT_OIDC_REDIRECT_URI", "https://app.example.com/api/auth/oidc/callback")
	os.Setenv("PACTVAULT_OIDC_SCOPES", "openid profile")
	defer func() {
		os.Unsetenv("PACTVAULT_OIDC_ISSUER")
		os.Unsetenv("PACTVAULT_OIDC_CLIENT_ID")
		os.Unsetenv("PACTVAULT_OIDC_CLIENT_SECRET")
		os.Unsetenv("PACTVAULT_OIDC_REDIRECT_URI")
		os.Unsetenv("PACTVAULT_OIDC_SCOPES")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.OIDCIssuer != "https://id.example.com" {
		t.Errorf("issuer: %s", cfg.OIDCIssuer)
	}
	if cfg.OIDCClientID != "pactvault" {
		t.Errorf("clientID: %s", cfg.OIDCClientID)
	}
	if cfg.OIDCClientSecret != "secret123" {
		t.Errorf("clientSecret: %s", cfg.OIDCClientSecret)
	}
	if cfg.OIDCRedirectURI != "https://app.example.com/api/auth/oidc/callback" {
		t.Errorf("redirectURI: %s", cfg.OIDCRedirectURI)
	}
	if cfg.OIDCScopes != "openid profile" {
		t.Errorf("scopes: %s", cfg.OIDCScopes)
	}
}
