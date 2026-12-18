package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/database"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/http/router"
)

func main() {
	config.InitConfig()
	database.Connect(config.CFG)
	database.Migrate()

	security.InitJWT(config.CFG)
	security.InitPasswordUtils(config.CFG)

	rt := router.BuildRuntime(database.DB, config.CFG)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rt.System.RecordStartup(ctx, config.CFG)
	go rt.Backups.RunScheduler(ctx, time.Duration(config.CFG.Hardening.BackupIntervalHrs)*time.Hour)

	go func() {
		log.Printf("Attender API listening on %s\n", config.CFG.App.Listen)
		if err := listen(rt, config.CFG); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	rt.System.RecordShutdown(context.Background())
	timeout := time.Duration(config.CFG.App.Shutdown) * time.Second
	log.Println("Shutting down Attender API...")
	if err := rt.App.ShutdownWithTimeout(timeout); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
}

// listen serves plain HTTP in development, TLS when a certificate is set, and
// mutual TLS when a client CA is also configured (service-to-service calls).
func listen(rt *router.Runtime, cfg *config.Config) error {
	h := cfg.Hardening
	switch {
	case h.TLSCertFile != "" && h.TLSClientCAFile != "":
		return rt.App.ListenMutualTLS(cfg.App.Listen, h.TLSCertFile, h.TLSKeyFile, h.TLSClientCAFile)
	case h.TLSCertFile != "":
		return rt.App.ListenTLS(cfg.App.Listen, h.TLSCertFile, h.TLSKeyFile)
	default:
		if h.IsProduction() {
			log.Println("WARNING: serving plain HTTP in production; terminate TLS 1.2+ at the proxy")
		}
		return rt.App.Listen(cfg.App.Listen)
	}
}
