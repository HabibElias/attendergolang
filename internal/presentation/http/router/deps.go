package router

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	gormRepo "github.com/HabibElias/attendergolang/internal/infrastructure/persistence/gorm"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/http/handlers"
	"gorm.io/gorm"
)

func buildDependencies(
	db *gorm.DB, cfg *config.Config, authService *services.AuthService, adminService *services.AdminService,
	audit *services.AuditService, backups *services.BackupService, userRepo repositories.UserRepository,
	tokens *security.JWTUtils, hasher *security.BcryptHasher,
) Dependencies {
	classRepo := gormRepo.NewClassRepository(db)
	attendanceSessionRepo := gormRepo.NewAttendanceSessionRepository(db)
	attendanceRepo := gormRepo.NewAttendanceRepository(db)
	requestRepo := gormRepo.NewExcuseRequestRepository(db)
	joinReqRepo := gormRepo.NewJoinRequestRepository(db)
	campusEventRepo := gormRepo.NewCampusEventRepository(db)

	classService := services.NewClassService(classRepo, userRepo, attendanceSessionRepo, attendanceRepo, joinReqRepo, hasher)
	profileService := services.NewProfileService(userRepo, classRepo, classService, tokens)
	sessionService := services.NewSessionService(attendanceSessionRepo, attendanceRepo, classRepo)
	requestService := services.NewRequestService(requestRepo, classRepo, attendanceSessionRepo, attendanceRepo)
	dashboardService := services.NewDashboardService(classService, sessionService, requestService, campusEventRepo)

	return Dependencies{
		UserRepo:        userRepo,
		Tokens:          tokens,
		Sessions:        authService,
		AdminRequireMFA: cfg.Hardening.AdminRequireMFA,
		DenialRecorder: func(ctx context.Context, resource, reason string) {
			audit.Record(ctx, services.AuditEvent{Category: services.CatAuthz, Action: "authz.denied", Outcome: services.OutcomeDn,
				Resource: resource, Details: map[string]interface{}{"reason": reason}})
		},
		RequestAuditor: func(ctx context.Context, category, action, outcome, resource string, details map[string]interface{}) {
			audit.Record(ctx, services.AuditEvent{Category: category, Action: action, Outcome: outcome, Resource: resource, Details: details})
		},
		HealthHandler:     handlers.NewHealthHandler(db),
		DashboardHandler:  handlers.NewDashboardHandler(dashboardService),
		AuthHandler:       handlers.NewAuthHandler(authService),
		SecurityHandler:   handlers.NewSecurityHandler(authService, adminService),
		AdminHandler:      handlers.NewAdminHandler(adminService, audit, backups),
		ProfileHandler:    handlers.NewProfileHandler(profileService),
		ClassHandler:      handlers.NewClassHandler(classService),
		SessionHandler:    handlers.NewSessionHandler(sessionService),
		AttendanceHandler: handlers.NewAttendanceHandler(sessionService),
		RequestHandler:    handlers.NewRequestHandler(requestService),
	}
}
