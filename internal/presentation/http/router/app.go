package router

import (
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/config"
	gormRepo "github.com/HabibElias/attendergolang/internal/infrastructure/persistence/gorm"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/http/handlers"
	"github.com/HabibElias/attendergolang/internal/presentation/http/middleware"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// BuildApp wires repositories, services, handlers, middleware, and Fiber routes.
func BuildApp(db *gorm.DB, cfg *config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:   cfg.App.Service,
		BodyLimit: 10 * 1024 * 1024,
	})

	app.Use(middleware.LoggerMiddleware())
	app.Use(middleware.Recover())
	app.Use(middleware.SecurityHeadersMiddleware())
	app.Use(middleware.CORSMiddleware())

	tokens := security.NewJWTUtils(
		cfg.Security.Secret,
		cfg.Security.AccessExpiries,
		cfg.Security.RefreshExpiries,
	)
	hasher := security.NewBcryptHasher(cfg.Security.Complexity)

	userRepo := gormRepo.NewUserRepository(db)
	sessionTokenRepo := gormRepo.NewSessionTokenRepository(db)
	classRepo := gormRepo.NewClassRepository(db)
	attendanceSessionRepo := gormRepo.NewAttendanceSessionRepository(db)
	attendanceRepo := gormRepo.NewAttendanceRepository(db)
	requestRepo := gormRepo.NewExcuseRequestRepository(db)
	joinReqRepo := gormRepo.NewJoinRequestRepository(db)
	campusEventRepo := gormRepo.NewCampusEventRepository(db)

	authService := services.NewAuthService(
		userRepo,
		sessionTokenRepo,
		hasher,
		tokens,
		cfg.Security.RefreshExpiries,
	)
	classService := services.NewClassService(classRepo, userRepo, attendanceSessionRepo, attendanceRepo, joinReqRepo, hasher)
	profileService := services.NewProfileService(userRepo, classRepo, classService, tokens)
	sessionService := services.NewSessionService(attendanceSessionRepo, attendanceRepo, classRepo)
	requestService := services.NewRequestService(requestRepo, classRepo, attendanceSessionRepo, attendanceRepo)
	dashboardService := services.NewDashboardService(classService, sessionService, requestService, campusEventRepo)

	SetupRoutes(app, Dependencies{
		UserRepo:          userRepo,
		Tokens:            tokens,
		HealthHandler:     handlers.NewHealthHandler(db),
		DashboardHandler:  handlers.NewDashboardHandler(dashboardService),
		AuthHandler:       handlers.NewAuthHandler(authService),
		ProfileHandler:    handlers.NewProfileHandler(profileService),
		ClassHandler:      handlers.NewClassHandler(classService),
		SessionHandler:    handlers.NewSessionHandler(sessionService),
		AttendanceHandler: handlers.NewAttendanceHandler(sessionService),
		RequestHandler:    handlers.NewRequestHandler(requestService),
	})

	return app
}
