package router

import (
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/http/handlers"
	"github.com/HabibElias/attendergolang/internal/presentation/http/middleware"
	"github.com/gofiber/fiber/v2"
)

type Dependencies struct {
	UserRepo          repositories.UserRepository
	Tokens            *security.JWTUtils
	HealthHandler     *handlers.HealthHandler
	DashboardHandler  *handlers.DashboardHandler
	AuthHandler       *handlers.AuthHandler
	ProfileHandler    *handlers.ProfileHandler
	ClassHandler      *handlers.ClassHandler
	SessionHandler    *handlers.SessionHandler
	AttendanceHandler *handlers.AttendanceHandler
	RequestHandler    *handlers.RequestHandler
}

func SetupRoutes(app *fiber.App, deps Dependencies) {
	app.Get("/health", deps.HealthHandler.HealthCheck)

	v1 := app.Group("/api/v1")
	v1.Get("/health", deps.HealthHandler.HealthCheck)

	authLimiter := middleware.RateLimitMiddleware(20, 1*time.Minute)
	authGroup := v1.Group("/auth")
	authGroup.Post("/signup", authLimiter, deps.AuthHandler.Signup)
	authGroup.Post("/login", authLimiter, deps.AuthHandler.Login)
	authGroup.Post("/refresh", deps.AuthHandler.Refresh)

	jwtOnly := v1.Group("", middleware.JWTMiddleware(deps.UserRepo, deps.Tokens))
	jwtOnly.Post("/auth/logout", deps.AuthHandler.Logout)
	jwtOnly.Get("/profile", deps.ProfileHandler.GetProfile)
	jwtOnly.Put("/profile", deps.ProfileHandler.UpdateProfile)
	jwtOnly.Post("/profile/onboarding", deps.ProfileHandler.SetupOnboarding)
	jwtOnly.Get("/classes/discover", deps.ClassHandler.DiscoverClasses)
	jwtOnly.Post("/classes/students/lookup", deps.ClassHandler.LookupStudents)

	protected := v1.Group(
		"",
		middleware.JWTMiddleware(deps.UserRepo, deps.Tokens),
		middleware.RoleAuthMiddleware(),
	)

	protected.Get("/dashboard", deps.DashboardHandler.GetDashboard)
	protected.Get("/calendar", deps.DashboardHandler.ListCalendar)

	classes := protected.Group("/classes")
	classes.Get("", deps.ClassHandler.ListClasses)
	classes.Post("", deps.ClassHandler.CreateClass)
	classes.Post("/join", deps.ClassHandler.JoinClass)
	classes.Get("/join-requests", deps.ClassHandler.ListJoinRequests)
	classes.Post("/join-requests", deps.ClassHandler.RequestJoinClass)
	classes.Patch("/join-requests/:id/review", deps.ClassHandler.ReviewJoinRequest)
	classes.Get("/students", deps.ClassHandler.ListDirectory)
	classes.Post("/students", deps.ClassHandler.EnrollSingleStudent)
	classes.Post("/students/bulk", deps.ClassHandler.BulkEnrollStudents)
	classes.Get("/:id", deps.ClassHandler.GetClass)
	classes.Put("/:id", deps.ClassHandler.UpdateClass)
	classes.Delete("/:id", deps.ClassHandler.DeleteClass)

	sessions := protected.Group("/sessions")
	sessions.Get("", deps.SessionHandler.ListSessions)
	sessions.Post("", deps.SessionHandler.StartSession)
	sessions.Get("/:id", deps.SessionHandler.GetSession)
	sessions.Post("/:classId/rotate", deps.SessionHandler.RotateCode)
	sessions.Post("/:classId/close", deps.SessionHandler.CloseSession)

	attendance := protected.Group("/attendance")
	attendance.Post("/checkin", deps.AttendanceHandler.SubmitCheckIn)
	attendance.Get("/receipts", deps.AttendanceHandler.ListReceipts)
	attendance.Get("/sessions/:sessionId/roster", deps.AttendanceHandler.GetSessionRoster)
	attendance.Patch("/sessions/:sessionId/roster/:studentId", deps.AttendanceHandler.OverrideRosterStatus)

	requests := protected.Group("/requests")
	requests.Get("", deps.RequestHandler.ListRequests)
	requests.Post("", deps.RequestHandler.CreateRequest)
	requests.Patch("/:id/review", deps.RequestHandler.ReviewRequest)
}
