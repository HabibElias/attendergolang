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
	Sessions          middleware.SessionValidator
	DenialRecorder    middleware.DenialRecorder
	RequestAuditor    middleware.RequestAuditor
	AdminRequireMFA   bool
	HealthHandler     *handlers.HealthHandler
	DashboardHandler  *handlers.DashboardHandler
	AuthHandler       *handlers.AuthHandler
	SecurityHandler   *handlers.SecurityHandler
	AdminHandler      *handlers.AdminHandler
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

	setupAuthRoutes(v1, deps)

	jwt := middleware.JWTMiddleware(deps.UserRepo, deps.Tokens, deps.Sessions)
	userLimit := middleware.UserRateLimitMiddleware(300, time.Minute)
	audit := middleware.AuditMiddleware(deps.RequestAuditor)

	account := newChain(v1, jwt, userLimit, audit)
	setupAccountRoutes(account, deps)

	protected := newChain(v1, jwt, userLimit, middleware.RoleAuthMiddleware(deps.DenialRecorder), audit)
	setupAdminRoutes(protected.with(middleware.AdminMFAMiddleware(deps.AdminRequireMFA)), deps.AdminHandler)
	setupClassroomRoutes(protected, deps)
}

// setupAuthRoutes registers unauthenticated endpoints behind per-IP limits.
func setupAuthRoutes(v1 fiber.Router, deps Dependencies) {
	login := middleware.RateLimitMiddleware(10, time.Minute)
	recovery := middleware.RateLimitMiddleware(5, 15*time.Minute)
	auth := v1.Group("/auth")
	auth.Post("/signup", recovery, deps.AuthHandler.Signup)
	auth.Post("/login", login, deps.AuthHandler.Login)
	auth.Post("/mfa/verify", login, deps.AuthHandler.VerifyMFA)
	auth.Post("/refresh", middleware.RateLimitMiddleware(60, time.Minute), deps.AuthHandler.Refresh)
	auth.Post("/verify-email", login, deps.AuthHandler.VerifyEmail)
	auth.Post("/verify-email/resend", recovery, deps.AuthHandler.ResendVerification)
	auth.Post("/password/forgot", recovery, deps.AuthHandler.ForgotPassword)
	auth.Post("/password/reset", login, deps.AuthHandler.ResetPassword)
}

// setupAccountRoutes registers self-service endpoints for any signed-in user.
func setupAccountRoutes(r chain, deps Dependencies) {
	r.Post("/auth/logout", deps.AuthHandler.Logout)
	r.Post("/auth/logout-all", deps.AuthHandler.LogoutAll)
	r.Get("/profile", deps.ProfileHandler.GetProfile)
	r.Put("/profile", deps.ProfileHandler.UpdateProfile)
	r.Post("/profile/onboarding", deps.ProfileHandler.SetupOnboarding)
	r.Get("/classes/discover", deps.ClassHandler.DiscoverClasses)
	r.Post("/classes/students/lookup", deps.ClassHandler.LookupStudents)

	sec := deps.SecurityHandler
	r.Get("/account/security", sec.Status)
	r.Put("/account/password", sec.ChangePassword)
	r.Post("/account/mfa/setup", sec.BeginMFA)
	r.Post("/account/mfa/enable", sec.ConfirmMFA)
	r.Post("/account/mfa/backup-codes", sec.RegenerateCodes)
	r.Post("/account/mfa/disable", sec.DisableMFA)
	r.Get("/account/sessions", sec.Sessions)
	r.Delete("/account/sessions/:id", sec.RevokeSession)
	r.Get("/account/role-requests", sec.MyRoleRequests)
	r.Post("/account/role-requests", sec.RequestRole)
}

func setupAdminRoutes(admin chain, h *handlers.AdminHandler) {
	admin.Get("/admin/overview", h.Overview)
	admin.Get("/admin/users", h.ListUsers)
	admin.Post("/admin/users/:id/unlock", h.UnlockUser)
	admin.Patch("/admin/users/:id/status", h.SetUserStatus)
	admin.Get("/admin/roles", h.Roles)
	admin.Get("/admin/role-requests", h.RoleRequests)
	admin.Patch("/admin/role-requests/:id/review", h.ReviewRoleRequest)
	admin.Get("/admin/access-review", h.AccessReview)
	admin.Post("/admin/access-review", h.CompleteAccessReview)
	admin.Get("/admin/audit-logs", h.AuditLogs)
	admin.Get("/admin/audit-logs/verify", h.VerifyAudit)
	admin.Get("/admin/alerts", h.Alerts)
	admin.Patch("/admin/alerts/:id/ack", h.AckAlert)
	admin.Get("/admin/backups", h.Backups)
	admin.Post("/admin/backups", h.CreateBackup)
	admin.Post("/admin/backups/:name/verify", h.VerifyBackup)
}

func setupClassroomRoutes(p chain, deps Dependencies) {
	p.Get("/dashboard", deps.DashboardHandler.GetDashboard)
	p.Get("/calendar", deps.DashboardHandler.ListCalendar)

	p.Get("/classes", deps.ClassHandler.ListClasses)
	p.Post("/classes", deps.ClassHandler.CreateClass)
	p.Post("/classes/join", deps.ClassHandler.JoinClass)
	p.Get("/classes/join-requests", deps.ClassHandler.ListJoinRequests)
	p.Post("/classes/join-requests", deps.ClassHandler.RequestJoinClass)
	p.Patch("/classes/join-requests/:id/review", deps.ClassHandler.ReviewJoinRequest)
	p.Get("/classes/students", deps.ClassHandler.ListDirectory)
	p.Post("/classes/students", deps.ClassHandler.EnrollSingleStudent)
	p.Post("/classes/students/bulk", deps.ClassHandler.BulkEnrollStudents)
	p.Get("/classes/:id", deps.ClassHandler.GetClass)
	p.Put("/classes/:id", deps.ClassHandler.UpdateClass)
	p.Delete("/classes/:id", deps.ClassHandler.DeleteClass)

	p.Get("/sessions", deps.SessionHandler.ListSessions)
	p.Post("/sessions", deps.SessionHandler.StartSession)
	p.Get("/sessions/:id", deps.SessionHandler.GetSession)
	p.Post("/sessions/:classId/rotate", deps.SessionHandler.RotateCode)
	p.Post("/sessions/:classId/close", deps.SessionHandler.CloseSession)

	p.Post("/attendance/checkin", deps.AttendanceHandler.SubmitCheckIn)
	p.Get("/attendance/receipts", deps.AttendanceHandler.ListReceipts)
	p.Get("/attendance/sessions/:sessionId/roster", deps.AttendanceHandler.GetSessionRoster)
	p.Patch("/attendance/sessions/:sessionId/roster/:studentId", deps.AttendanceHandler.OverrideRosterStatus)

	p.Get("/requests", deps.RequestHandler.ListRequests)
	p.Post("/requests", deps.RequestHandler.CreateRequest)
	p.Patch("/requests/:id/review", deps.RequestHandler.ReviewRequest)
}
