package config

import (
	"os"
	"testing"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"PORT", "PACTVAULT_DB", "PACTVAULT_PASSWORD_HASH", "REMINDER_DAYS", "NOTIFY_WEBHOOK_URL"} {
		os.Unsetenv(k)
	}
}

func TestConfigDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("port-default: %s", cfg.Port)
	}
	if cfg.ReminderDays != 3 {
		t.Errorf("reminder-default: %d", cfg.ReminderDays)
	}
	if cfg.DBPath != "./data/pactvault.db" {
		t.Errorf("db-default: %s", cfg.DBPath)
	}
}

func TestConfigFromEnv(t *testing.T) {
	clearEnv(t)
	os.Setenv("PORT", "9090")
	os.Setenv("REMINDER_DAYS", "7")
	os.Setenv("PACTVAULT_DB", "/tmp/x.db")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != "9090" || cfg.ReminderDays != 7 || cfg.DBPath != "/tmp/x.db" {
		t.Errorf("env nicht übernommen: %+v", cfg)
	}
}

func TestConfigInvalidReminderDays(t *testing.T) {
	clearEnv(t)
	os.Setenv("REMINDER_DAYS", "abc")
	defer clearEnv(t)
	if _, err := Load(); err == nil {
		t.Error("erwartet Fehler bei ungültigem REMINDER_DAYS")
	}
}
