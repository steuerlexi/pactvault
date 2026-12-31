// Package config liest die Umgebungsvariablen in ein striktes Config-Struct.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config sind die Laufzeit-Einstellungen (REQ-081).
type Config struct {
	Port                 string
	DBPath               string
	PasswordHash         string
	Password             string
	ReminderDays         int
	NotifyWebhookURL     string
	NotifyTelegramToken  string
	NotifyTelegramChatID string
	// MCPToken ist ein optionaler statischer Token für den /mcp-Endpoint
	// (PACTVAULT_MCP_TOKEN). Wenn leer, nutzt /mcp die normale Session-Auth.
	MCPToken string

	// OIDC (Story G-02): optionale OpenID-Connect-Anbindung. Alle Felder
	// leer → OIDC deaktiviert (nur Passwort-Login).
	OIDCIssuer       string
	OIDCClientID     string
	OIDCClientSecret string
	OIDCRedirectURI  string
	OIDCScopes       string
}

// Load liest die Konfiguration aus der Umgebung. Leere Variablen erhalten
// Defaults; ein ungültiges REMINDER_DAYS ist ein Fehler.
func Load() (Config, error) {
	c := Config{
		Port:                 envOr("PORT", "8080"),
		DBPath:               envOr("PACTVAULT_DB", "./data/pactvault.db"),
		PasswordHash:         os.Getenv("PACTVAULT_PASSWORD_HASH"),
		Password:             os.Getenv("PACTVAULT_PASSWORD"),
		ReminderDays:         3,
		NotifyWebhookURL:     os.Getenv("NOTIFY_WEBHOOK_URL"),
		NotifyTelegramToken:  os.Getenv("NOTIFY_TELEGRAM_BOT_TOKEN"),
		NotifyTelegramChatID: os.Getenv("NOTIFY_TELEGRAM_CHAT_ID"),
		MCPToken:             os.Getenv("PACTVAULT_MCP_TOKEN"),

		OIDCIssuer:       os.Getenv("PACTVAULT_OIDC_ISSUER"),
		OIDCClientID:     os.Getenv("PACTVAULT_OIDC_CLIENT_ID"),
		OIDCClientSecret: os.Getenv("PACTVAULT_OIDC_CLIENT_SECRET"),
		OIDCRedirectURI:  os.Getenv("PACTVAULT_OIDC_REDIRECT_URI"),
		OIDCScopes:       os.Getenv("PACTVAULT_OIDC_SCOPES"),
	}
	if v := os.Getenv("REMINDER_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("REMINDER_DAYS ungültig: %q", v)
		}
		c.ReminderDays = n
	}
	return c, nil
}

// envOr gibt den Env-Wert oder den Default zurück.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
