package config

import (
	"os"
	"testing"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"PORT", "PACTVAULT_DB", "PACTVAULT_PASSWORD_HASH", "REMINDER_DAYS",
		"REMINDER_CANCELLATION_DAYS", "NOTIFY_WEBHOOK_URL",
		"NOTIFY_SMTP_HOST", "NOTIFY_SMTP_PORT", "NOTIFY_SMTP_USER", "NOTIFY_SMTP_PASS",
		"NOTIFY_SMTP_FROM", "NOTIFY_SMTP_TO", "NOTIFY_SMTP_MODE",
		"GOOGLE_SERVICE_ACCOUNT_FILE", "GOOGLE_SERVICE_ACCOUNT_JSON",
		"GOOGLE_CALENDAR_ID", "CALENDAR_REMINDER_DAYS",
		"PACTVAULT_MAX_UPLOAD_MB",
	} {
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

// TestConfigCancellationDaysDefault prüft REQ-107: Default 14 Tage.
func TestConfigCancellationDaysDefault(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.ReminderCancellationDays != 14 {
		t.Errorf("kündigungs-frist-default: %d", cfg.ReminderCancellationDays)
	}
}

// TestConfigCancellationDaysFromEnv prüft REQ-107: Env-Wert wird übernommen.
func TestConfigCancellationDaysFromEnv(t *testing.T) {
	clearEnv(t)
	os.Setenv("REMINDER_CANCELLATION_DAYS", "30")
	defer clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.ReminderCancellationDays != 30 {
		t.Errorf("env nicht übernommen: %d", cfg.ReminderCancellationDays)
	}
}

// TestConfigCancellationDaysInvalid prüft REQ-107: ungültige Werte sind
// Startfehler (Muster REMINDER_DAYS).
func TestConfigCancellationDaysInvalid(t *testing.T) {
	for _, v := range []string{"abc", "-1", "3.5"} {
		clearEnv(t)
		os.Setenv("REMINDER_CANCELLATION_DAYS", v)
		_, err := Load()
		clearEnv(t)
		if err == nil {
			t.Errorf("erwartet Fehler bei REMINDER_CANCELLATION_DAYS=%q", v)
		}
	}
}

// --- SMTP-Notifier (K-01, REQ-103) ---

func TestConfigSMTPDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.NotifySMTPHost != "" {
		t.Errorf("host-default = %q, want leer", cfg.NotifySMTPHost)
	}
	if cfg.NotifySMTPPort != 587 {
		t.Errorf("port-default = %d, want 587", cfg.NotifySMTPPort)
	}
	if cfg.NotifySMTPMode != "starttls" {
		t.Errorf("mode-default = %q, want starttls", cfg.NotifySMTPMode)
	}
}

func TestConfigSMTPFromEnv(t *testing.T) {
	clearEnv(t)
	os.Setenv("NOTIFY_SMTP_HOST", "mail.example.com")
	os.Setenv("NOTIFY_SMTP_PORT", "465")
	os.Setenv("NOTIFY_SMTP_USER", "pv")
	os.Setenv("NOTIFY_SMTP_PASS", "geheim")
	os.Setenv("NOTIFY_SMTP_FROM", "pv@example.com")
	os.Setenv("NOTIFY_SMTP_TO", "ich@example.com")
	os.Setenv("NOTIFY_SMTP_MODE", "tls")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.NotifySMTPHost != "mail.example.com" || cfg.NotifySMTPPort != 465 ||
		cfg.NotifySMTPUser != "pv" || cfg.NotifySMTPPass != "geheim" ||
		cfg.NotifySMTPFrom != "pv@example.com" || cfg.NotifySMTPTo != "ich@example.com" ||
		cfg.NotifySMTPMode != "tls" {
		t.Errorf("env nicht übernommen: %+v", cfg)
	}
}

func TestConfigSMTPInvalidPort(t *testing.T) {
	for _, bad := range []string{"abc", "0", "-1", "70000"} {
		clearEnv(t)
		os.Setenv("NOTIFY_SMTP_PORT", bad)
		if _, err := Load(); err == nil {
			t.Errorf("NOTIFY_SMTP_PORT=%q: erwarteter Fehler", bad)
		}
	}
}

func TestConfigSMTPInvalidMode(t *testing.T) {
	clearEnv(t)
	os.Setenv("NOTIFY_SMTP_MODE", "ssl")
	defer clearEnv(t)
	if _, err := Load(); err == nil {
		t.Error("NOTIFY_SMTP_MODE=ssl: erwarteter Fehler")
	}
}

func TestConfigSMTPHostRequiresFromTo(t *testing.T) {
	// HOST ohne FROM → Fehler
	clearEnv(t)
	os.Setenv("NOTIFY_SMTP_HOST", "mail.example.com")
	if _, err := Load(); err == nil {
		t.Error("HOST ohne FROM: erwarteter Fehler")
	}

	// HOST + FROM ohne TO → Fehler
	clearEnv(t)
	os.Setenv("NOTIFY_SMTP_HOST", "mail.example.com")
	os.Setenv("NOTIFY_SMTP_FROM", "pv@example.com")
	if _, err := Load(); err == nil {
		t.Error("HOST+FROM ohne TO: erwarteter Fehler")
	}

	// Vollständig → ok
	clearEnv(t)
	os.Setenv("NOTIFY_SMTP_HOST", "mail.example.com")
	os.Setenv("NOTIFY_SMTP_FROM", "pv@example.com")
	os.Setenv("NOTIFY_SMTP_TO", "ich@example.com")
	if _, err := Load(); err != nil {
		t.Errorf("vollständige SMTP-Config: unerwarteter Fehler: %v", err)
	}
}

func TestConfigSMTPRecipients(t *testing.T) {
	c := Config{NotifySMTPTo: "a@x.de, b@y.de"}
	got := c.SMTPRecipients()
	if len(got) != 2 || got[0] != "a@x.de" || got[1] != "b@y.de" {
		t.Errorf("recipients = %v, want [a@x.de b@y.de]", got)
	}

	// Leer → nil
	if got := (Config{NotifySMTPTo: "  "}).SMTPRecipients(); got != nil {
		t.Errorf("leer = %v, want nil", got)
	}

	// Leere Einträge werden rausgefiltert
	got3 := (Config{NotifySMTPTo: "a@x.de,, ,b@y.de"}).SMTPRecipients()
	if len(got3) != 2 || got3[0] != "a@x.de" || got3[1] != "b@y.de" {
		t.Errorf("recipients = %v, want [a@x.de b@y.de]", got3)
	}
}

func TestGoogleCalendarDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.GoogleServiceAccountFile != "" || cfg.GoogleServiceAccountJSON != "" {
		t.Errorf("sollte deaktiviert sein: %+v", cfg)
	}
	if cfg.GoogleCalendarConfigured() {
		t.Error("GoogleCalendarConfigured() = true ohne Config")
	}
	if cfg.GoogleCalendarID != "primary" {
		t.Errorf("calendar-id-default: %s", cfg.GoogleCalendarID)
	}
	if cfg.CalendarReminderDays != nil {
		t.Errorf("reminder-default sollte nil sein: %v", cfg.CalendarReminderDays)
	}
}

func TestGoogleCalendarFromEnv(t *testing.T) {
	clearEnv(t)
	os.Setenv("GOOGLE_SERVICE_ACCOUNT_FILE", "/secrets/gcal.json")
	os.Setenv("GOOGLE_CALENDAR_ID", "family@group.calendar.google.com")
	os.Setenv("CALENDAR_REMINDER_DAYS", "0,1440")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.GoogleCalendarConfigured() {
		t.Error("GoogleCalendarConfigured() = false mit File-Config")
	}
	if cfg.GoogleCalendarID != "family@group.calendar.google.com" {
		t.Errorf("calendar-id: %s", cfg.GoogleCalendarID)
	}
	if len(cfg.CalendarReminderDays) != 2 || cfg.CalendarReminderDays[0] != 0 || cfg.CalendarReminderDays[1] != 1440 {
		t.Errorf("reminder-days: %v", cfg.CalendarReminderDays)
	}
}

func TestGoogleCalendarInlineJSONConfigured(t *testing.T) {
	clearEnv(t)
	os.Setenv("GOOGLE_SERVICE_ACCOUNT_JSON", `{"type":"service_account"}`)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.GoogleCalendarConfigured() {
		t.Error("inline JSON zählt auch als konfiguriert")
	}
}

func TestCalendarReminderDaysInvalid(t *testing.T) {
	for _, bad := range []string{"abc", "-5", "10,x"} {
		clearEnv(t)
		os.Setenv("CALENDAR_REMINDER_DAYS", bad)
		if _, err := Load(); err == nil {
			t.Errorf("CALENDAR_REMINDER_DAYS=%q sollte Fehler sein", bad)
		}
	}
}

func TestMaxUploadMBDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.MaxUploadMB != 25 {
		t.Errorf("default: %d, erwartet 25", cfg.MaxUploadMB)
	}
}

func TestMaxUploadMBFromEnv(t *testing.T) {
	clearEnv(t)
	os.Setenv("PACTVAULT_MAX_UPLOAD_MB", "50")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.MaxUploadMB != 50 {
		t.Errorf("env: %d, erwartet 50", cfg.MaxUploadMB)
	}
}

func TestMaxUploadMBInvalid(t *testing.T) {
	for _, bad := range []string{"0", "-1", "abc", "2.5"} {
		clearEnv(t)
		os.Setenv("PACTVAULT_MAX_UPLOAD_MB", bad)
		if _, err := Load(); err == nil {
			t.Errorf("PACTVAULT_MAX_UPLOAD_MB=%q sollte Startfehler sein", bad)
		}
	}
}
