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
}

// Load liest die Konfiguration aus der Umgebung. Leere Variablen erhalten
// Defaults; ein ungültiges REMINDER_DAYS ist ein Fehler.
func Load() (Config, error) {
	c := Config{
		Port:                 envOr("PORT", "8080"),
		DBPath:               envOr("PACTPILOT_DB", "./data/pactpilot.db"),
		PasswordHash:         os.Getenv("PACTPILOT_PASSWORD_HASH"),
		Password:             os.Getenv("PACTPILOT_PASSWORD"),
		ReminderDays:         3,
		NotifyWebhookURL:     os.Getenv("NOTIFY_WEBHOOK_URL"),
		NotifyTelegramToken:  os.Getenv("NOTIFY_TELEGRAM_BOT_TOKEN"),
		NotifyTelegramChatID: os.Getenv("NOTIFY_TELEGRAM_CHAT_ID"),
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
