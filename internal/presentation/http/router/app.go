package router

import (
	"context"
	"log"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/config"
	gormRepo "github.com/HabibElias/attendergolang/internal/infrastructure/persistence/gorm"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/http/middleware"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Runtime exposes long-lived services that main and tests need besides the app.
type Runtime struct {
	App     *fiber.App
	System  *services.SystemEvents
	Backups *services.BackupService
	Audit   *services.AuditService
	Mailer  *security.OutboxMailer
}

// BuildApp wires repositories, services, handlers, middleware, and Fiber routes.
func BuildApp(db *gorm.DB, cfg *config.Config) *fiber.App {
	return BuildRuntime(db, cfg).App
}

func newFiber(cfg *config.Config) *fiber.App {
	return fiber.New(fiber.Config{
		AppName:                 cfg.App.Service,
		BodyLimit:               1 * 1024 * 1024,
		ReadTimeout:             15 * time.Second,
		WriteTimeout:            15 * time.Second,
		IdleTimeout:             60 * time.Second,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "::1"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
	})
}

func BuildRuntime(db *gorm.DB, cfg *config.Config) *Runtime {
	if len(cfg.Hardening.DataKey) != 32 {
		cfg.Hardening = config.DefaultHardening(cfg.Security.Secret)
	}
	h := cfg.Hardening
	cipher, err := security.NewCipher(h.DataKey)
	if err != nil {
		log.Fatalf("cipher init: %v", err)
	}
	tokens := security.NewJWTUtils(cfg.Security.Secret, cfg.Security.AccessExpiries, cfg.Security.RefreshExpiries)
	hasher := security.NewBcryptHasher(cfg.Security.Complexity)
	mailer := security.NewOutboxMailer(h.MailOutboxFile)

	userRepo := gormRepo.NewUserRepository(db)
	sessionTokenRepo := gormRepo.NewSessionTokenRepository(db)
	govRepo := gormRepo.NewGovernanceRepository(db)
	auditRepo := gormRepo.NewAuditRepository(db)

	audit := services.NewAuditService(auditRepo, cipher, h.AuditFile)
	audit.SetAlertEvaluator(services.NewAlertEngine(govRepo, auditRepo, mailer, h.AlertEmail, h.LockoutThreshold))

	authService := services.NewAuthService(services.AuthDeps{
		Users: userRepo, Sessions: sessionTokenRepo, Security: gormRepo.NewSecurityRepository(db),
		Hasher: hasher, Tokens: tokens, Policy: security.NewPasswordPolicy(h.PasswordMinLength, h.BreachCheck),
		Captcha: security.NewCaptchaVerifier(h.CaptchaProvider, h.CaptchaSecret), Mailer: mailer, Cipher: cipher, Audit: audit,
	}, services.AuthSettings{Hardening: h, RefreshTTL: time.Duration(cfg.Security.RefreshExpiries) * time.Second, FrontendURL: cfg.App.FrontendURL})
	adminService := services.NewAdminService(userRepo, sessionTokenRepo, govRepo, audit)
	backups := services.NewBackupService(db, cipher, services.BackupConfig{PrimaryDir: h.BackupDir, OffsiteDir: h.BackupOffsiteDir, Keep: h.BackupKeep}, audit)

	app := newFiber(cfg)
	app.Use(middleware.ClientMetaMiddleware())
	app.Use(middleware.LoggerMiddleware())
	app.Use(middleware.Recover(func(ctx context.Context, path string, err error) {
		audit.Record(ctx, services.AuditEvent{Category: services.CatSystem, Action: "system.panic", Outcome: services.OutcomeNo, Resource: path,
			Details: map[string]interface{}{"error": err.Error()}})
	}))
	app.Use(middleware.SecurityHeadersMiddleware())
	app.Use(middleware.CORSMiddleware())

	SetupRoutes(app, buildDependencies(db, cfg, authService, adminService, audit, backups, userRepo, tokens, hasher))
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "code": "NOT_FOUND", "message": "Endpoint not found."})
	})
	return &Runtime{App: app, System: services.NewSystemEvents(govRepo, audit), Backups: backups, Audit: audit, Mailer: mailer}
}
