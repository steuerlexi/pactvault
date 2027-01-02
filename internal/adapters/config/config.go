// Package config liest die Umgebungsvariablen in ein striktes Config-Struct.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Config sind die Laufzeit-Einstellungen (REQ-081).
type Config struct {
	Port         string
	DBPath       string
	PasswordHash string
	Password     string
	ReminderDays int
	// ReminderCancellationDays ist der Vorlauf für die Kündigungs-Deadline-
	// Erinnerung (REQ-107), unabhängig von ReminderDays. Default 14.
	ReminderCancellationDays int
	NotifyWebhookURL         string
	NotifyTelegramToken      string
	NotifyTelegramChatID     string
	// SMTP-Notifier (Story K-01, REQ-103): optional. Host leer → deaktiviert.
	// Port Default 587, Mode Default "starttls" (off | starttls | tls).
	// Bei gesetztem Host sind From und To Pflicht (Startfehler sonst).
	NotifySMTPHost string
	NotifySMTPPort int
	NotifySMTPUser string
	NotifySMTPPass string
	NotifySMTPFrom string
	NotifySMTPTo   string
	NotifySMTPMode string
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

	// Google Kalender (Phase M, REQ-112): optional. Beide Service-Account-
	// Quellen leer → Integration deaktiviert.
	GoogleServiceAccountFile string
	GoogleServiceAccountJSON string
	// GoogleCalendarID ist der Zielkalender (Default "primary").
	GoogleCalendarID string
	// CalendarReminderDays sind optionale Erinnerungs-Vorläufe in Minuten
	// (kommagetrennt, z. B. "0,1440"); leer = Kalender-Defaults.
	CalendarReminderDays []int

	// MaxUploadMB ist das Größen-Limit pro Dateianhang (REQ-115,
	// Env PACTVAULT_MAX_UPLOAD_MB). Default 25; < 1 oder ungültig ist
	// ein Startfehler (Muster: REMINDER_DAYS).
	MaxUploadMB int
}

// GoogleCalendarConfigured meldet, ob die Kalender-Integration konfiguriert
// ist (mindestens eine Service-Account-Quelle gesetzt).
func (c Config) GoogleCalendarConfigured() bool {
	return strings.TrimSpace(c.GoogleServiceAccountFile) != "" ||
		strings.TrimSpace(c.GoogleServiceAccountJSON) != ""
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

		GoogleServiceAccountFile: os.Getenv("GOOGLE_SERVICE_ACCOUNT_FILE"),
		GoogleServiceAccountJSON: os.Getenv("GOOGLE_SERVICE_ACCOUNT_JSON"),
		GoogleCalendarID:         envOr("GOOGLE_CALENDAR_ID", "primary"),
	}
	// Kalender-Erinnerungen (M-03): optional, kommagetrennte Minutenwerte.
	if v := os.Getenv("CALENDAR_REMINDER_DAYS"); v != "" {
		parts := strings.Split(v, ",")
		days := make([]int, 0, len(parts))
		for _, p := range parts {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 0 {
				return Config{}, fmt.Errorf("CALENDAR_REMINDER_DAYS ungültig: %q", v)
			}
			days = append(days, n)
		}
		c.CalendarReminderDays = days
	}
	if v := os.Getenv("REMINDER_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("REMINDER_DAYS ungültig: %q", v)
		}
		c.ReminderDays = n
	}
	// Kündigungs-Erinnerung (L-01, REQ-107): Default 14 Tage, ungültige
	// Werte sind Startfehler (Muster: REMINDER_DAYS).
	c.ReminderCancellationDays = 14
	if v := os.Getenv("REMINDER_CANCELLATION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("REMINDER_CANCELLATION_DAYS ungültig: %q", v)
		}
		c.ReminderCancellationDays = n
	}

	// SMTP-Notifier (K-01, REQ-103): Defaults + Validierung. Ungültige
	// Port-/Mode-Werte sind Startfehler (Muster: REMINDER_DAYS); bei
	// gesetztem Host sind From + To Pflicht.
	c.NotifySMTPHost = os.Getenv("NOTIFY_SMTP_HOST")
	c.NotifySMTPPort = 587
	if v := os.Getenv("NOTIFY_SMTP_PORT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 {
			return Config{}, fmt.Errorf("NOTIFY_SMTP_PORT ungültig: %q", v)
		}
		c.NotifySMTPPort = n
	}
	c.NotifySMTPUser = os.Getenv("NOTIFY_SMTP_USER")
	c.NotifySMTPPass = os.Getenv("NOTIFY_SMTP_PASS")
	c.NotifySMTPFrom = os.Getenv("NOTIFY_SMTP_FROM")
	c.NotifySMTPTo = os.Getenv("NOTIFY_SMTP_TO")
	c.NotifySMTPMode = envOr("NOTIFY_SMTP_MODE", "starttls")
	switch c.NotifySMTPMode {
	case "off", "starttls", "tls":
	default:
		return Config{}, fmt.Errorf("NOTIFY_SMTP_MODE ungültig: %q (erlaubt: off, starttls, tls)", c.NotifySMTPMode)
	}
	if c.NotifySMTPHost != "" {
		if c.NotifySMTPFrom == "" {
			return Config{}, fmt.Errorf("NOTIFY_SMTP_FROM fehlt (bei NOTIFY_SMTP_HOST Pflicht)")
		}
		if c.NotifySMTPTo == "" {
			return Config{}, fmt.Errorf("NOTIFY_SMTP_TO fehlt (bei NOTIFY_SMTP_HOST Pflicht)")
		}
	}

	// Dateianhänge (N-01, REQ-115): Größen-Limit pro Datei.
	c.MaxUploadMB = core.DefaultMaxUploadMB
	if v := os.Getenv("PACTVAULT_MAX_UPLOAD_MB"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("PACTVAULT_MAX_UPLOAD_MB ungültig: %q", v)
		}
		c.MaxUploadMB = n
	}

	return c, nil
}

// SMTPRecipients zerlegt NOTIFY_SMTP_TO (kommagetrennt) in eine Empfänger-
// liste: Trim, leere Einträge fallen raus. Nil wenn nichts konfiguriert.
func (c Config) SMTPRecipients() []string {
	if strings.TrimSpace(c.NotifySMTPTo) == "" {
		return nil
	}
	parts := strings.Split(c.NotifySMTPTo, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// envOr gibt den Env-Wert oder den Default zurück.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
