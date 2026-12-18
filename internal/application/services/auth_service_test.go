package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/database"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	gormRepo "github.com/HabibElias/attendergolang/internal/infrastructure/persistence/gorm"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/stretchr/testify/require"
)

var testUsers repositories.UserRepository

const strongPassword = "Correct-Horse-42!"

// signupVerified registers, verifies the email out of band, and signs in.
func signupVerified(t *testing.T, ctx context.Context, authSvc *services.AuthService, name, email string) *dto.AuthResponse {
	t.Helper()
	_, err := authSvc.Signup(ctx, dto.SignupRequest{FullName: name, Email: email, Password: strongPassword})
	require.NoError(t, err)
	user, err := testUsers.GetByEmail(ctx, email)
	require.NoError(t, err)
	now := time.Now()
	require.NoError(t, testUsers.UpdateFields(ctx, user.ID, map[string]interface{}{"email_verified_at": &now}))
	res, err := authSvc.Login(ctx, dto.LoginRequest{Email: email, Password: strongPassword})
	require.NoError(t, err)
	return res
}

func setupTestServices(t *testing.T) (
	*services.AuthService,
	*services.ProfileService,
	*services.ClassService,
	*services.SessionService,
	*services.RequestService,
	*services.DashboardService,
) {
	t.Helper()
	db, err := database.OpenSQLite(":memory:")
	require.NoError(t, err)
	require.NoError(t, database.MigrateModels(db))

	userRepo := gormRepo.NewUserRepository(db)
	sessionTokenRepo := gormRepo.NewSessionTokenRepository(db)
	classRepo := gormRepo.NewClassRepository(db)
	attSessionRepo := gormRepo.NewAttendanceSessionRepository(db)
	attRepo := gormRepo.NewAttendanceRepository(db)
	reqRepo := gormRepo.NewExcuseRequestRepository(db)
	joinReqRepo := gormRepo.NewJoinRequestRepository(db)
	eventRepo := gormRepo.NewCampusEventRepository(db)

	hasher := security.NewBcryptHasher(4)
	tokens := security.NewJWTUtils("test-secret-with-more-than-thirty-two-bytes-123", 3600, 7200)

	cipher, err := security.NewCipher(make([]byte, 32))
	require.NoError(t, err)
	audit := services.NewAuditService(gormRepo.NewAuditRepository(db), cipher, "")
	authSvc := services.NewAuthService(services.AuthDeps{
		Users: userRepo, Sessions: sessionTokenRepo, Security: gormRepo.NewSecurityRepository(db),
		Hasher: hasher, Tokens: tokens, Policy: security.NewPasswordPolicy(12, "local"),
		Captcha: security.NewCaptchaVerifier("none", ""), Mailer: security.NewOutboxMailer(""), Cipher: cipher, Audit: audit,
	}, services.AuthSettings{Hardening: config.DefaultHardening("test-secret-with-more-than-thirty-two-bytes-123"), RefreshTTL: 2 * time.Hour})
	testUsers = userRepo
	classSvc := services.NewClassService(classRepo, userRepo, attSessionRepo, attRepo, joinReqRepo, hasher)
	profileSvc := services.NewProfileService(userRepo, classRepo, classSvc, tokens)
	sessSvc := services.NewSessionService(attSessionRepo, attRepo, classRepo)
	reqSvc := services.NewRequestService(reqRepo, classRepo, attSessionRepo, attRepo)
	dashSvc := services.NewDashboardService(classSvc, sessSvc, reqSvc, eventRepo)
	return authSvc, profileSvc, classSvc, sessSvc, reqSvc, dashSvc
}

func TestOnboardingRoleLockAndAttendanceLifecycle(t *testing.T) {
	ctx := context.Background()
	authSvc, profileSvc, classSvc, sessSvc, reqSvc, dashSvc := setupTestServices(t)

	teacherSignup := signupVerified(t, ctx, authSvc, "Prof. Eleanor Vance", "eleanor@university.edu")
	require.False(t, teacherSignup.User.ProfileComplete)

	profile, err := profileSvc.SetupOnboarding(ctx, teacherSignup.User.ID, dto.SetupProfileRequest{
		Role:       valueobjects.RoleTeacher,
		Goal:       "fast-qr",
		Preference: "strict-geofence",
		Department: "Computer Science",
		CourseCode: "CS 320",
		CourseName: "Computer Networks",
		CourseRoom: "Hall A2",
	})
	require.NoError(t, err)
	require.True(t, profile.ProfileComplete)
	require.Equal(t, valueobjects.RoleTeacher, profile.Role)
	require.NotEmpty(t, profile.AccessToken)

	// Re-running onboarding must reject changing a locked role.
	_, err = profileSvc.SetupOnboarding(ctx, teacherSignup.User.ID, dto.SetupProfileRequest{
		Role: valueobjects.RoleStudent,
	})
	require.ErrorIs(t, err, domain_errors.ErrRoleAlreadyLocked)

	classes, err := classSvc.ListClasses(ctx, teacherSignup.User.ID, valueobjects.RoleTeacher)
	require.NoError(t, err)
	require.Len(t, classes, 1)
	require.Equal(t, "CS 320", classes[0].Code)

	live, err := sessSvc.StartSession(ctx, teacherSignup.User.ID, dto.StartSessionRequest{
		ClassID: classes[0].ID,
	})
	require.NoError(t, err)
	require.True(t, live.IsActive)
	require.Len(t, live.AttendanceCode, 6)
	require.Greater(t, live.SecondsRemaining, 0)

	studentSignup := signupVerified(t, ctx, authSvc, "David Miller", "david@university.edu")
	_, err = profileSvc.SetupOnboarding(ctx, studentSignup.User.ID, dto.SetupProfileRequest{
		Role:       valueobjects.RoleStudent,
		Department: "B.Sc. Computer Science",
		CourseCode: "CS 320",
	})
	require.NoError(t, err)

	pendingReqs, err := classSvc.ListJoinRequests(ctx, teacherSignup.User.ID, valueobjects.RoleTeacher)
	require.NoError(t, err)
	require.Len(t, pendingReqs, 1)
	_, err = classSvc.ReviewJoinRequest(ctx, teacherSignup.User.ID, pendingReqs[0].ID, valueobjects.ExcuseStatusApproved)
	require.NoError(t, err)

	// Outside geofence should fail cleanly.
	_, err = sessSvc.SubmitCheckIn(ctx, studentSignup.User.ID, dto.CheckInRequest{
		Code:           live.AttendanceCode,
		Channel:        valueobjects.ChannelQR,
		DistanceMeters: 120,
	})
	require.ErrorIs(t, err, domain_errors.ErrGeofenceExceeded)

	receipt, err := sessSvc.SubmitCheckIn(ctx, studentSignup.User.ID, dto.CheckInRequest{
		Code:           live.AttendanceCode,
		Channel:        valueobjects.ChannelQR,
		DistanceMeters: 12,
	})
	require.NoError(t, err)
	require.Equal(t, valueobjects.StatusPresent, receipt.Status)

	// Duplicate submission must fail cleanly.
	_, err = sessSvc.SubmitCheckIn(ctx, studentSignup.User.ID, dto.CheckInRequest{
		Code:           live.AttendanceCode,
		Channel:        valueobjects.ChannelCode,
		DistanceMeters: 12,
	})
	require.ErrorIs(t, err, domain_errors.ErrDuplicateCheckIn)

	// Closing session and loading dashboard works end-to-end.
	closed, err := sessSvc.CloseSession(ctx, teacherSignup.User.ID, classes[0].ID)
	require.NoError(t, err)
	require.False(t, closed.IsActive)

	excuse, err := reqSvc.CreateRequest(ctx, studentSignup.User.ID, dto.CreateExcuseRequest{
		ClassID:     classes[0].ID,
		SessionDate: closed.SessionDate,
		Category:    valueobjects.ExcuseCategoryMedical,
		Reason:      "Visited campus medical clinic for fever treatment.",
	})
	require.NoError(t, err)
	reviewed, err := reqSvc.ReviewRequest(ctx, teacherSignup.User.ID, excuse.ID, dto.ReviewExcuseRequest{
		Decision: valueobjects.ExcuseStatusApproved,
	})
	require.NoError(t, err)
	require.Equal(t, valueobjects.ExcuseStatusApproved, reviewed.Status)

	dash, err := dashSvc.GetDashboard(ctx, teacherSignup.User.ID, valueobjects.RoleTeacher)
	require.NoError(t, err)
	require.Len(t, dash.Classes, 1)
	require.NotEmpty(t, dash.CalendarEvents)

	// Single enrollment rejects emails without an existing student account.
	_, err = classSvc.EnrollSingleStudent(ctx, teacherSignup.User.ID, dto.EnrollSingleStudentRequest{
		Email:    "nonexistent@university.edu",
		ClassIDs: []uint{classes[0].ID},
	})
	require.ErrorIs(t, err, domain_errors.ErrUserNotFound)

	// Bulk enrollment skips missing emails cleanly and reports them.
	bulkRes, err := classSvc.BulkEnrollStudents(ctx, teacherSignup.User.ID, dto.BulkStudentsRequest{
		Emails:   []string{"david@university.edu", "missing.student@university.edu"},
		ClassIDs: []uint{classes[0].ID},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"missing.student@university.edu"}, bulkRes.MissingEmails)
	require.Equal(t, []string{"david@university.edu"}, bulkRes.EnrolledEmails)
}
