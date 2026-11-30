package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

type SessionService struct {
	sessionRepo    repositories.AttendanceSessionRepository
	attendanceRepo repositories.AttendanceRepository
	classRepo      repositories.ClassRepository
}

func NewSessionService(
	sessionRepo repositories.AttendanceSessionRepository,
	attendanceRepo repositories.AttendanceRepository,
	classRepo repositories.ClassRepository,
) *SessionService {
	return &SessionService{
		sessionRepo:    sessionRepo,
		attendanceRepo: attendanceRepo,
		classRepo:      classRepo,
	}
}

func (s *SessionService) StartSession(ctx context.Context, teacherID uuid.UUID, req dto.StartSessionRequest) (*dto.SessionResponse, error) {
	classroom, err := s.classRepo.GetByID(ctx, req.ClassID)
	if err != nil {
		return nil, err
	}
	if classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}

	if existing, err := s.sessionRepo.GetActiveByClassID(ctx, req.ClassID); err == nil {
		_, _ = s.CloseSession(ctx, teacherID, existing.ClassID)
	}

	code, err := utils.GenerateAttendanceCode(6)
	if err != nil {
		return nil, err
	}

	rotation := req.RotationSeconds
	if rotation == 0 {
		rotation = 60
	}
	lateAfter := req.LateAfterMinutes
	if lateAfter == 0 {
		lateAfter = 10
	}
	enforceGeo := true
	if req.EnforceGeofence != nil {
		enforceGeo = *req.EnforceGeofence
	}
	radius := req.GeofenceRadiusMeters
	if radius == 0 {
		radius = 50
	}

	now := time.Now()
	sess := &entities.AttendanceSession{
		ClassID:              classroom.ID,
		ScheduleID:           req.ScheduleID,
		SessionDate:          now.Format("2006-01-02"),
		AttendanceCode:       code,
		IsActive:             true,
		StartedAt:            now,
		CodeExpiresAt:        now.Add(time.Duration(rotation) * time.Second),
		RotationSeconds:      rotation,
		LateAfterMinutes:     lateAfter,
		EnforceGeofence:      enforceGeo,
		GeofenceRadiusMeters: radius,
	}
	if err := s.sessionRepo.Create(ctx, sess); err != nil {
		return nil, err
	}
	sess.Classroom = classroom
	return toSessionResponse(sess), nil
}

func (s *SessionService) RotateCode(ctx context.Context, teacherID uuid.UUID, classID uint) (*dto.SessionResponse, error) {
	sess, err := s.sessionRepo.GetActiveByClassID(ctx, classID)
	if err != nil {
		return nil, err
	}
	if sess.Classroom == nil || sess.Classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}

	if err := s.applyNewCode(ctx, sess); err != nil {
		return nil, err
	}
	return toSessionResponse(sess), nil
}

func (s *SessionService) CloseSession(ctx context.Context, teacherID uuid.UUID, classID uint) (*dto.SessionResponse, error) {
	sess, err := s.sessionRepo.GetActiveByClassID(ctx, classID)
	if err != nil {
		return nil, err
	}
	if sess.Classroom == nil || sess.Classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}

	now := time.Now()
	sess.IsActive = false
	sess.EndedAt = &now
	if err := s.sessionRepo.Update(ctx, sess); err != nil {
		return nil, err
	}

	// Snapshot enrolled students without a record as absent so archived rosters stay exact.
	enrollments, err := s.classRepo.ListEnrollmentsByClass(ctx, sess.ClassID)
	if err == nil {
		for _, en := range enrollments {
			exists, _ := s.attendanceRepo.ExistsBySessionAndStudent(ctx, sess.ID, en.StudentID)
			if !exists {
				_ = s.attendanceRepo.Create(ctx, &entities.AttendanceRecord{
					ID:        uuid.New(),
					SessionID: sess.ID,
					ClassID:   sess.ClassID,
					StudentID: en.StudentID,
					Status:    valueobjects.StatusAbsent,
					Channel:   valueobjects.ChannelOverride,
				})
			}
		}
	}

	return toSessionResponse(sess), nil
}

func (s *SessionService) ListSessionsOverview(ctx context.Context, userID uuid.UUID, role string) (*dto.SessionsOverviewResponse, error) {
	sessions, err := s.loadUserSessions(ctx, userID, role)
	if err != nil {
		return nil, err
	}

	overview := &dto.SessionsOverviewResponse{
		ActiveRoster: []dto.RosterItemResponse{},
		PastSessions: []dto.PastSessionSummaryResponse{},
	}

	for i := range sessions {
		sess := &sessions[i]
		if sess.IsActive && overview.ActiveSession == nil {
			s.rotateIfExpired(ctx, sess)
			overview.ActiveSession = toSessionResponse(sess)
			overview.ActiveRoster = s.buildSessionRoster(ctx, sess)
			continue
		}
		if !sess.IsActive {
			roster := s.buildSessionRoster(ctx, sess)
			overview.PastSessions = append(overview.PastSessions, toPastSessionSummary(sess, roster))
		}
	}
	return overview, nil
}

func (s *SessionService) GetSessionDetail(ctx context.Context, userID uuid.UUID, role string, sessionID uint) (*dto.SessionDetailResponse, error) {
	sess, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if role == valueobjects.RoleTeacher {
		if sess.Classroom == nil || sess.Classroom.TeacherID != userID {
			return nil, domain_errors.ErrForbidden
		}
	} else {
		enrolled, err := s.classRepo.IsStudentEnrolled(ctx, sess.ClassID, userID)
		if err != nil || !enrolled {
			return nil, domain_errors.ErrForbidden
		}
	}

	s.rotateIfExpired(ctx, sess)
	roster := s.buildSessionRoster(ctx, sess)
	detail := &dto.SessionDetailResponse{
		Session: *toSessionResponse(sess),
		Roster:  roster,
	}
	if !sess.IsActive {
		past := toPastSessionSummary(sess, roster)
		detail.Past = &past
	}
	return detail, nil
}

func (s *SessionService) SubmitCheckIn(ctx context.Context, studentID uuid.UUID, req dto.CheckInRequest) (*dto.CheckInReceiptResponse, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	sess, err := s.sessionRepo.GetActiveByCode(ctx, code)
	if err != nil {
		return nil, domain_errors.ErrSessionClosed
	}

	if !sess.CodeExpiresAt.IsZero() && time.Now().After(sess.CodeExpiresAt) {
		return nil, domain_errors.ErrSessionClosed
	}
	if sess.EnforceGeofence && req.DistanceMeters > sess.GeofenceRadiusMeters {
		return nil, domain_errors.ErrGeofenceExceeded
	}

	exists, err := s.attendanceRepo.ExistsBySessionAndStudent(ctx, sess.ID, studentID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain_errors.ErrDuplicateCheckIn
	}

	status := valueobjects.StatusPresent
	if time.Since(sess.StartedAt) > time.Duration(sess.LateAfterMinutes)*time.Minute {
		status = valueobjects.StatusLate
	}
	channel := req.Channel
	if channel == "" {
		channel = valueobjects.ChannelCode
	}

	now := time.Now()
	record := &entities.AttendanceRecord{
		ID:             uuid.New(),
		SessionID:      sess.ID,
		ClassID:        sess.ClassID,
		StudentID:      studentID,
		Status:         status,
		Channel:        channel,
		DistanceMeters: req.DistanceMeters,
		CheckedInAt:    &now,
	}
	if err := s.attendanceRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	className, room := "", ""
	if sess.Classroom != nil {
		className = sess.Classroom.Name
		room = sess.Classroom.Room
	}
	return &dto.CheckInReceiptResponse{
		ID:          record.ID,
		SessionID:   sess.ID,
		ClassName:   className,
		Room:        room,
		Status:      record.Status,
		Channel:     record.Channel,
		CodeUsed:    code,
		CheckedInAt: now,
	}, nil
}

func (s *SessionService) GetSessionRoster(ctx context.Context, teacherID uuid.UUID, sessionID uint) ([]dto.RosterItemResponse, error) {
	sess, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.Classroom == nil || sess.Classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}
	return s.buildSessionRoster(ctx, sess), nil
}

func (s *SessionService) OverrideRosterStatus(ctx context.Context, teacherID uuid.UUID, sessionID uint, studentID uuid.UUID, status string) error {
	if !valueobjects.IsValidAttendanceStatus(status) {
		return domain_errors.ErrInvalidInput
	}
	sess, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.Classroom == nil || sess.Classroom.TeacherID != teacherID {
		return domain_errors.ErrForbidden
	}

	existing, err := s.attendanceRepo.FindBySessionAndStudent(ctx, sessionID, studentID)
	now := time.Now()
	if errors.Is(err, domain_errors.ErrNotFound) {
		rec := &entities.AttendanceRecord{
			ID:        uuid.New(),
			SessionID: sessionID,
			ClassID:   sess.ClassID,
			StudentID: studentID,
			Status:    status,
			Channel:   valueobjects.ChannelOverride,
		}
		if status != valueobjects.StatusAbsent {
			rec.CheckedInAt = &now
		}
		return s.attendanceRepo.Create(ctx, rec)
	}
	if err != nil {
		return err
	}

	existing.Status = status
	existing.Channel = valueobjects.ChannelOverride
	if status == valueobjects.StatusAbsent {
		existing.CheckedInAt = nil
	} else if existing.CheckedInAt == nil {
		existing.CheckedInAt = &now
	}
	return s.attendanceRepo.Update(ctx, existing)
}

func (s *SessionService) ListStudentReceipts(ctx context.Context, studentID uuid.UUID) ([]dto.CheckInReceiptResponse, error) {
	records, err := s.attendanceRepo.ListByStudentID(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CheckInReceiptResponse, 0, len(records))
	for _, rec := range records {
		if rec.Status == valueobjects.StatusAbsent {
			continue
		}
		className, room, code := "", "", ""
		if rec.Session != nil {
			code = rec.Session.AttendanceCode
			if rec.Session.Classroom != nil {
				className = rec.Session.Classroom.Name
				room = rec.Session.Classroom.Room
			}
		}
		checkedAt := rec.CreatedAt
		if rec.CheckedInAt != nil {
			checkedAt = *rec.CheckedInAt
		}
		out = append(out, dto.CheckInReceiptResponse{
			ID:          rec.ID,
			SessionID:   rec.SessionID,
			ClassName:   className,
			Room:        room,
			Status:      rec.Status,
			Channel:     rec.Channel,
			CodeUsed:    code,
			CheckedInAt: checkedAt,
		})
	}
	return out, nil
}

func (s *SessionService) loadUserSessions(ctx context.Context, userID uuid.UUID, role string) ([]entities.AttendanceSession, error) {
	if role == valueobjects.RoleTeacher {
		return s.sessionRepo.ListByTeacherID(ctx, userID)
	}
	classes, err := s.classRepo.ListByStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var all []entities.AttendanceSession
	for _, c := range classes {
		classSessions, err := s.sessionRepo.ListByClassID(ctx, c.ID)
		if err == nil {
			all = append(all, classSessions...)
		}
	}
	return all, nil
}

func (s *SessionService) buildSessionRoster(ctx context.Context, sess *entities.AttendanceSession) []dto.RosterItemResponse {
	enrollments, _ := s.classRepo.ListEnrollmentsByClass(ctx, sess.ClassID)
	records, _ := s.attendanceRepo.ListBySessionID(ctx, sess.ID)

	byStudent := make(map[uuid.UUID]entities.AttendanceRecord, len(records))
	for _, rec := range records {
		byStudent[rec.StudentID] = rec
	}

	out := make([]dto.RosterItemResponse, 0, len(enrollments))
	for _, en := range enrollments {
		item := dto.RosterItemResponse{
			StudentID:   en.StudentID,
			StudentCode: en.StudentCode,
			Status:      valueobjects.StatusAbsent,
		}
		if en.Student != nil {
			item.Name = en.Student.FullName
			item.Email = en.Student.Email
			if item.StudentCode == "" {
				item.StudentCode = en.Student.Code
			}
		}
		if rec, ok := byStudent[en.StudentID]; ok {
			item.RecordID = rec.ID.String()
			item.Status = rec.Status
			item.Channel = rec.Channel
			item.CheckedInAt = rec.CheckedInAt
		}
		out = append(out, item)
	}
	return out
}

func (s *SessionService) rotateIfExpired(ctx context.Context, sess *entities.AttendanceSession) {
	if !sess.IsActive || sess.RotationSeconds <= 0 {
		return
	}
	if sess.CodeExpiresAt.IsZero() || time.Now().After(sess.CodeExpiresAt) {
		_ = s.applyNewCode(ctx, sess)
	}
}

func (s *SessionService) applyNewCode(ctx context.Context, sess *entities.AttendanceSession) error {
	code, err := utils.GenerateAttendanceCode(6)
	if err != nil {
		return err
	}
	rotation := sess.RotationSeconds
	if rotation <= 0 {
		rotation = 60
	}
	sess.AttendanceCode = code
	sess.CodeExpiresAt = time.Now().Add(time.Duration(rotation) * time.Second)
	return s.sessionRepo.Update(ctx, sess)
}

func toSessionResponse(s *entities.AttendanceSession) *dto.SessionResponse {
	className, classCode, room := "", "", ""
	if s.Classroom != nil {
		className = s.Classroom.Name
		classCode = s.Classroom.Code
		room = s.Classroom.Room
	}
	remaining := 0
	if s.IsActive {
		if !s.CodeExpiresAt.IsZero() {
			remaining = int(time.Until(s.CodeExpiresAt).Seconds())
		}
		if remaining < 0 {
			remaining = 0
		}
	}
	return &dto.SessionResponse{
		ID:                   s.ID,
		ClassID:              s.ClassID,
		ClassName:            className,
		ClassCode:            classCode,
		Room:                 room,
		ScheduleID:           s.ScheduleID,
		SessionDate:          s.SessionDate,
		AttendanceCode:       s.AttendanceCode,
		IsActive:             s.IsActive,
		StartedAt:            s.StartedAt,
		EndedAt:              s.EndedAt,
		SecondsRemaining:     remaining,
		RotationSeconds:      s.RotationSeconds,
		LateAfterMinutes:     s.LateAfterMinutes,
		EnforceGeofence:      s.EnforceGeofence,
		GeofenceRadiusMeters: s.GeofenceRadiusMeters,
	}
}

func toPastSessionSummary(s *entities.AttendanceSession, roster []dto.RosterItemResponse) dto.PastSessionSummaryResponse {
	courseCode, className, room := "", "", ""
	if s.Classroom != nil {
		courseCode = s.Classroom.Code
		className = s.Classroom.Name
		room = s.Classroom.Room
	}
	var present, late, absent, excused int
	for _, item := range roster {
		switch item.Status {
		case valueobjects.StatusPresent:
			present++
		case valueobjects.StatusLate:
			late++
		case valueobjects.StatusExcused:
			excused++
		default:
			absent++
		}
	}
	endLabel := "Ended"
	if s.EndedAt != nil {
		endLabel = s.EndedAt.Format("03:04 PM")
	}
	return dto.PastSessionSummaryResponse{
		ID:                   s.ID,
		ClassID:              s.ClassID,
		CourseCode:           courseCode,
		ClassName:            className,
		Room:                 room,
		DateLabel:            s.StartedAt.Format("Jan 2, 2006"),
		TimeRange:            s.StartedAt.Format("03:04 PM") + " – " + endLabel,
		RotationSeconds:      s.RotationSeconds,
		LateAfterMinutes:     s.LateAfterMinutes,
		EnforceGeofence:      s.EnforceGeofence,
		GeofenceRadiusMeters: s.GeofenceRadiusMeters,
		PresentCount:         present,
		LateCount:            late,
		AbsentCount:          absent,
		ExcusedCount:         excused,
		TotalStudents:        len(roster),
		Roster:               roster,
	}
}
