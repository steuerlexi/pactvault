// Command pactvault startet den PactVault-Server (API + später eingebettete SPA).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/auth"
	"github.com/steuerlexi/pactvault/internal/adapters/calendar"
	"github.com/steuerlexi/pactvault/internal/adapters/clock"
	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/adapters/files"
	"github.com/steuerlexi/pactvault/internal/adapters/gcal"
	"github.com/steuerlexi/pactvault/internal/adapters/httpapi"
	"github.com/steuerlexi/pactvault/internal/adapters/notify"
	oidcadapter "github.com/steuerlexi/pactvault/internal/adapters/oidc"
	"github.com/steuerlexi/pactvault/internal/adapters/reminder"
	"github.com/steuerlexi/pactvault/internal/adapters/sqlite"
	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// DB öffnen (Parent-Verzeichnis anlegen, falls nötig) + Migration.
	if dir := filepath.Dir(cfg.DBPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatalf("db dir: %v", err)
		}
	}
	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()

	sessions := auth.NewInMemorySessionStore()
	verifier, err := auth.NewVerifier(cfg.PasswordHash, cfg.Password)
	if err != nil {
		log.Fatalf("auth: %v", err)
	}

	// Repositories für später (auch für Scheduler)
	contractRepo := sqlite.NewContractRepo(db)
	categoryRepo := sqlite.NewCategoryRepo(db)
	attachmentRepo := sqlite.NewAttachmentRepo(db)

	// Anhang-Dateien neben der DB ablegen (Container: /data/attachments/,
	// REQ-116) — Backup des Volumes sichert damit DB + Dateien.
	fileStore := files.NewFileStore(filepath.Join(filepath.Dir(cfg.DBPath), "attachments"))

	// Notifier initialisieren (optional, nur wenn Config gesetzt)
	var notifiers []core.Notifier
	if cfg.NotifyWebhookURL != "" {
		notifiers = append(notifiers, notify.NewWebhookNotifier(cfg.NotifyWebhookURL))
		log.Println("reminder: webhook notifier enabled")
	}
	if cfg.NotifyTelegramToken != "" && cfg.NotifyTelegramChatID != "" {
		notifiers = append(notifiers, notify.NewTelegramNotifier(cfg.NotifyTelegramToken, cfg.NotifyTelegramChatID))
		log.Println("reminder: telegram notifier enabled")
	}
	if cfg.NotifySMTPHost != "" {
		notifiers = append(notifiers, notify.NewEmailNotifier(
			notify.NewSMTPMailer(cfg.NotifySMTPHost, cfg.NotifySMTPPort, cfg.NotifySMTPUser, cfg.NotifySMTPPass, cfg.NotifySMTPMode),
			cfg.NotifySMTPFrom,
			cfg.SMTPRecipients(),
		))
		log.Println("reminder: email notifier enabled")
	}

	// Google-Kalender-Sync (Phase M, REQ-112/113): nur bauen, wenn konfiguriert.
	var calendarSyncer *calendar.Syncer
	if cfg.GoogleCalendarConfigured() {
		creds := []byte(cfg.GoogleServiceAccountJSON)
		if cfg.GoogleServiceAccountFile != "" {
			b, err := os.ReadFile(cfg.GoogleServiceAccountFile)
			if err != nil {
				log.Fatalf("google calendar: keyfile nicht lesbar: %v", err)
			}
			creds = b
		}
		client, err := gcal.NewClient(context.Background(), creds, cfg.GoogleCalendarID)
		if err != nil {
			log.Fatalf("google calendar: %v", err)
		}
		client.Reminders = cfg.CalendarReminderDays
		calendarSyncer = calendar.NewSyncer(contractRepo, sqlite.NewCalendarMappingRepo(db), client, clock.SystemClock{})
		log.Println("calendar: google sync enabled")
	}

	// OIDC-Provider (Story G-02): nur bauen, wenn konfiguriert.
	var oidcProvider httpapi.OIDCProvider
	oidcCfg := oidcadapter.Config{
		Issuer:       cfg.OIDCIssuer,
		ClientID:     cfg.OIDCClientID,
		ClientSecret: cfg.OIDCClientSecret,
		RedirectURI:  cfg.OIDCRedirectURI,
		Scopes:       cfg.OIDCScopes,
	}
	if oidcCfg.Configured() {
		provider, err := oidcadapter.NewRelyingParty(context.Background(), oidcCfg)
		if err != nil {
			log.Fatalf("oidc: %v", err)
		}
		oidcProvider = provider
		log.Println("oidc: relying party enabled")
	}

	deps := httpapi.Deps{
		Contracts:   contractRepo,
		Categories:  categoryRepo,
		Attachments: attachmentRepo,
		Files:       fileStore,
		MaxUploadMB: cfg.MaxUploadMB,
	}
	if calendarSyncer != nil {
		deps.CalendarSync = calendarSyncer
	}

	srv := httpapi.New(cfg, sessions, clock.SystemClock{}, verifier).
		WithDeps(deps).
		WithStatic(web.FS()).
		WithOIDC(oidcProvider)

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      srv.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful-Shutdown auf SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Reminder-Scheduler starten (falls Notifier oder Kalender-Sync konfiguriert)
	if len(notifiers) > 0 || calendarSyncer != nil {
		sysClock := clock.SystemClock{}
		scheduler := reminder.NewScheduler(contractRepo, notifiers, sysClock, cfg.ReminderDays, cfg.ReminderCancellationDays)
		if calendarSyncer != nil {
			syncer := calendarSyncer
			scheduler.WithCalendarSync(func(ctx context.Context) {
				if _, err := syncer.Sync(ctx); err != nil {
					log.Printf("calendar: sync failed: %v", err)
				}
			})
		}
		scheduler.Start(ctx)
		log.Printf("reminder: scheduler started (days=%d, cancellation_days=%d, calendar=%v, interval=1h)",
			cfg.ReminderDays, cfg.ReminderCancellationDays, calendarSyncer != nil)
	} else {
		log.Println("reminder: no notifiers configured, scheduler disabled")
	}

	go func() {
		log.Printf("pactvault listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("pactvault shutting down ...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
