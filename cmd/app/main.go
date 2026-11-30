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

	app := router.BuildApp(database.DB, config.CFG)

	go func() {
		log.Printf("Attender API listening on %s\n", config.CFG.App.Listen)
		if err := app.Listen(config.CFG.App.Listen); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	timeout := time.Duration(config.CFG.App.Shutdown) * time.Second
	log.Println("Shutting down Attender API...")
	if err := app.ShutdownWithTimeout(timeout); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
}
