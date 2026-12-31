// Command pactpilot startet den PactPilot-Server (API + später eingebettete SPA).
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

	"github.com/steuerlexi/pactpilot/internal/adapters/auth"
	"github.com/steuerlexi/pactpilot/internal/adapters/clock"
	"github.com/steuerlexi/pactpilot/internal/adapters/config"
	"github.com/steuerlexi/pactpilot/internal/adapters/httpapi"
	"github.com/steuerlexi/pactpilot/internal/adapters/sqlite"
	"github.com/steuerlexi/pactpilot/web"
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
	srv := httpapi.New(cfg, sessions, clock.SystemClock{}, verifier).
		WithDeps(httpapi.Deps{
			Contracts:  sqlite.NewContractRepo(db),
			Categories: sqlite.NewCategoryRepo(db),
		}).
		WithStatic(web.FS())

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

	go func() {
		log.Printf("pactpilot listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("pactpilot shutting down ...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
