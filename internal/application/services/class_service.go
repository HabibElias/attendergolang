package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

type ClassService struct {
	classRepo      repositories.ClassRepository
	userRepo       repositories.UserRepository
	sessionRepo    repositories.AttendanceSessionRepository
	attendanceRepo repositories.AttendanceRepository
	joinReqRepo    repositories.JoinRequestRepository
	hasher         PasswordHasher
}

func NewClassService(
	classRepo repositories.ClassRepository,
	userRepo repositories.UserRepository,
	sessionRepo repositories.AttendanceSessionRepository,
	attendanceRepo repositories.AttendanceRepository,
	joinReqRepo repositories.JoinRequestRepository,
	hasher PasswordHasher,
) *ClassService {
	return &ClassService{
		classRepo:      classRepo,
		userRepo:       userRepo,
		sessionRepo:    sessionRepo,
		attendanceRepo: attendanceRepo,
		joinReqRepo:    joinReqRepo,
		hasher:         hasher,
	}
}

func (s *ClassService) CreateClass(ctx context.Context, teacherID uuid.UUID, req dto.CreateClassRequest) (*dto.ClassResponse, error) {
	schedules := toScheduleEntities(req.Schedules)
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		suffix, _ := utils.GenerateAttendanceCode(6)
		code = "CLS-" + suffix[:4]
	}
	room := strings.TrimSpace(req.Room)
	if room == "" {
		room = "Room TBA"
	}
	icon := strings.TrimSpace(req.Icon)
	if icon == "" {
		icon = "default"
	}
	teacher, _ := s.userRepo.GetByID(ctx, teacherID)
	instructorName := strings.TrimSpace(req.InstructorName)
	if instructorName == "" && teacher != nil {
		instructorName = teacher.FullName
	}

	classroom := &entities.Classroom{
		TeacherID:      teacherID,
		Code:           code,
		Name:           strings.TrimSpace(req.Name),
		Room:           room,
		InstructorName: instructorName,
		Icon:           icon,
		Schedules:      schedules,
	}
	if err := s.classRepo.Create(ctx, classroom); err != nil {
		return nil, err
	}

	var missingEmails []string
	if req.InitialStudent != nil && strings.TrimSpace(req.InitialStudent.Email) != "" {
		singleRes, err := s.EnrollSingleStudent(ctx, teacherID, dto.EnrollSingleStudentRequest{
			Email:    req.InitialStudent.Email,
			ClassIDs: []uint{classroom.ID},
		})
		if err != nil {
			missingEmails = append(missingEmails, strings.ToLower(strings.TrimSpace(req.InitialStudent.Email)))
		} else if len(singleRes.MissingEmails) > 0 {
			missingEmails = append(missingEmails, singleRes.MissingEmails...)
		}
	}
	if len(req.BulkEmails) > 0 {
		bulkRes, err := s.BulkEnrollStudents(ctx, teacherID, dto.BulkStudentsRequest{
			Emails:   req.BulkEmails,
			ClassIDs: []uint{classroom.ID},
		})
		if err == nil && len(bulkRes.MissingEmails) > 0 {
			missingEmails = append(missingEmails, bulkRes.MissingEmails...)
		}
	}

	reloaded, err := s.classRepo.GetByID(ctx, classroom.ID)
	if err == nil {
		classroom = reloaded
	} else {
		classroom.Teacher = teacher
	}
	resp := s.hydrateClassMetrics(ctx, classroom, uuid.Nil, valueobjects.RoleTeacher)
	if len(missingEmails) > 0 {
		resp.MissingEmails = missingEmails
		resp.EnrollmentNotice = "Course created. No student account found for: " + strings.Join(missingEmails, ", ")
	}
	return resp, nil
}

func (s *ClassService) UpdateClass(ctx context.Context, teacherID uuid.UUID, classID uint, req dto.UpdateClassRequest) (*dto.ClassResponse, error) {
	classroom, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
		return nil, err
	}
	if classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}

	classroom.Name = strings.TrimSpace(req.Name)
	if code := strings.ToUpper(strings.TrimSpace(req.Code)); code != "" {
		classroom.Code = code
	}
	if room := strings.TrimSpace(req.Room); room != "" {
		classroom.Room = room
	}
	if instructor := strings.TrimSpace(req.InstructorName); instructor != "" {
		classroom.InstructorName = instructor
	}
	if icon := strings.TrimSpace(req.Icon); icon != "" {
		classroom.Icon = icon
	}

	if err := s.classRepo.UpdateWithSchedules(ctx, classroom, toScheduleEntities(req.Schedules)); err != nil {
		return nil, err
	}
	return s.hydrateClassMetrics(ctx, classroom, uuid.Nil, valueobjects.RoleTeacher), nil
}

func (s *ClassService) DeleteClass(ctx context.Context, teacherID uuid.UUID, classID uint) error {
	classroom, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
		return err
	}
	if classroom.TeacherID != teacherID {
		return domain_errors.ErrForbidden
	}
	return s.classRepo.Delete(ctx, classID)
}

func (s *ClassService) JoinClassByCode(ctx context.Context, studentID uuid.UUID, req dto.JoinClassRequest) (*dto.ClassResponse, error) {
	classroom, err := s.classRepo.GetByCode(ctx, req.CourseCode)
	if err != nil {
		return nil, err
	}
	student, err := s.userRepo.GetByID(ctx, studentID)
	if err != nil {
		return nil, err
	}
	if err := s.classRepo.UpsertEnrollment(ctx, &entities.Enrollment{
		ClassID:     classroom.ID,
		StudentID:   student.ID,
		StudentCode: student.Code,
	}); err != nil {
		return nil, err
	}
	reloaded, err := s.classRepo.GetByID(ctx, classroom.ID)
	if err != nil {
		return nil, err
	}
	return s.hydrateClassMetrics(ctx, reloaded, studentID, valueobjects.RoleStudent), nil
}

func (s *ClassService) GetClass(ctx context.Context, userID uuid.UUID, role string, classID uint) (*dto.ClassResponse, error) {
	classroom, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
		return nil, err
	}
	if role == valueobjects.RoleTeacher && classroom.TeacherID != userID {
		return nil, domain_errors.ErrForbidden
	}
	if role == valueobjects.RoleStudent {
		enrolled, err := s.classRepo.IsStudentEnrolled(ctx, classID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain_errors.ErrForbidden
		}
	}
	return s.hydrateClassMetrics(ctx, classroom, userID, role), nil
}

func (s *ClassService) ListClasses(ctx context.Context, userID uuid.UUID, role string) ([]dto.ClassResponse, error) {
	var (
		items []entities.Classroom
		err   error
	)
	if role == valueobjects.RoleTeacher {
		items, err = s.classRepo.ListByTeacherID(ctx, userID)
	} else {
		items, err = s.classRepo.ListByStudentID(ctx, userID)
	}
	if err != nil {
		return nil, err
	}

	out := make([]dto.ClassResponse, 0, len(items))
	for i := range items {
		out = append(out, *s.hydrateClassMetrics(ctx, &items[i], userID, role))
	}
	return out, nil
}

func (s *ClassService) LookupStudentsByEmails(ctx context.Context, role string, emails []string) ([]dto.StudentLookupItem, error) {
	if role == valueobjects.RoleStudent {
		return nil, domain_errors.ErrForbidden
	}
	seen := make(map[string]bool)
	out := make([]dto.StudentLookupItem, 0, len(emails))
	for _, raw := range emails {
		clean := strings.ToLower(strings.TrimSpace(raw))
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		student, found, err := s.findExistingStudentByEmail(ctx, clean)
		if err != nil {
			return nil, err
		}
		item := dto.StudentLookupItem{Email: clean, Found: found}
		if found && student != nil {
			item.ID = student.ID.String()
			item.Name = student.FullName
			item.StudentCode = student.Code
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *ClassService) EnrollSingleStudent(ctx context.Context, teacherID uuid.UUID, req dto.EnrollSingleStudentRequest) (*dto.EnrollmentBatchResult, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))
	student, found, err := s.findExistingStudentByEmail(ctx, cleanEmail)
	if err != nil {
		return nil, err
	}
	if !found || student == nil {
		return nil, fmt.Errorf("%w: no student account found for %s", domain_errors.ErrUserNotFound, cleanEmail)
	}
	newlyAdded, err := s.enrollInTargets(ctx, teacherID, student, req.ClassIDs, req.CourseCodes)
	if err != nil {
		return nil, err
	}
	res := &dto.EnrollmentBatchResult{EnrolledEmails: []string{cleanEmail}}
	if newlyAdded {
		res.AddedCount = 1
	} else {
		res.UpdatedCount = 1
	}
	return res, nil
}

func (s *ClassService) BulkEnrollStudents(ctx context.Context, teacherID uuid.UUID, req dto.BulkStudentsRequest) (*dto.EnrollmentBatchResult, error) {
	result := &dto.EnrollmentBatchResult{}
	seen := make(map[string]bool)
	for _, rawEmail := range req.Emails {
		cleanEmail := strings.ToLower(strings.TrimSpace(rawEmail))
		if cleanEmail == "" || seen[cleanEmail] {
			continue
		}
		seen[cleanEmail] = true

		student, found, err := s.findExistingStudentByEmail(ctx, cleanEmail)
		if err != nil {
			return nil, err
		}
		if !found || student == nil {
			result.MissingEmails = append(result.MissingEmails, cleanEmail)
			continue
		}
		newlyAdded, err := s.enrollInTargets(ctx, teacherID, student, req.ClassIDs, req.CourseCodes)
		if err != nil {
			return nil, err
		}
		result.EnrolledEmails = append(result.EnrolledEmails, cleanEmail)
		if newlyAdded {
			result.AddedCount++
		} else {
			result.UpdatedCount++
		}
	}
	return result, nil
}

func (s *ClassService) ListDirectory(ctx context.Context, teacherID uuid.UUID) ([]dto.DirectoryStudentResponse, error) {
	rows, err := s.classRepo.ListDirectoryByTeacher(ctx, teacherID)
	if err != nil {
		return nil, err
	}
	teacherSessions, _ := s.sessionRepo.ListByTeacherID(ctx, teacherID)
	recordsByStudent := make(map[uuid.UUID][]entities.AttendanceRecord)
	for _, sess := range teacherSessions {
		for _, rec := range sess.Records {
			recordsByStudent[rec.StudentID] = append(recordsByStudent[rec.StudentID], rec)
		}
	}

	byStudent := make(map[uuid.UUID]*dto.DirectoryStudentResponse)
	order := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		entry, exists := byStudent[row.StudentID]
		if !exists {
			name, email, code := "Student", "", row.StudentCode
			if row.Student != nil {
				name = row.Student.FullName
				email = row.Student.Email
				if code == "" {
					code = row.Student.Code
				}
			}
			rate, streak, lastSeen := computeStudentStats(recordsByStudent[row.StudentID])
			entry = &dto.DirectoryStudentResponse{
				ID:             row.StudentID,
				StudentCode:    code,
				Name:           name,
				Email:          email,
				CourseCodes:    []string{},
				AttendanceRate: rate,
				MissedStreak:   streak,
				LastSeen:       lastSeen,
			}
			byStudent[row.StudentID] = entry
			order = append(order, row.StudentID)
		}
		if row.Classroom != nil {
			entry.CourseCodes = append(entry.CourseCodes, row.Classroom.Code)
		}
	}

	out := make([]dto.DirectoryStudentResponse, 0, len(order))
	for _, id := range order {
		out = append(out, *byStudent[id])
	}
	return out, nil
}

func (s *ClassService) hydrateClassMetrics(
	ctx context.Context,
	c *entities.Classroom,
	viewerID uuid.UUID,
	role string,
) *dto.ClassResponse {
	res := toClassResponse(c)
	sessions, err := s.sessionRepo.ListByClassID(ctx, c.ID)
	if err != nil || len(sessions) == 0 {
		res.AttendanceRate = 100
		res.LastCheckIn = "No sessions yet"
		return res
	}
	res.TotalSessions = len(sessions)

	if role == valueobjects.RoleStudent && viewerID != uuid.Nil {
		attended, last := 0, "No check-ins yet"
		for _, sess := range sessions {
			for _, rec := range sess.Records {
				if rec.StudentID != viewerID {
					continue
				}
				if isCountedPresent(rec.Status) {
					attended++
				}
				if rec.CheckedInAt != nil && last == "No check-ins yet" {
					last = rec.CheckedInAt.Format("Jan 2 · 03:04 PM")
				}
			}
		}
		res.AttendedCount = attended
		res.AttendanceRate = roundOneDecimal(float64(attended) * 100 / float64(len(sessions)))
		res.LastCheckIn = last
		return res
	}

	totalMarks, countedPresent := 0, 0
	for _, sess := range sessions {
		for _, rec := range sess.Records {
			totalMarks++
			if isCountedPresent(rec.Status) {
				countedPresent++
			}
		}
	}
	res.AttendedCount = len(sessions)
	if totalMarks > 0 {
		res.AttendanceRate = roundOneDecimal(float64(countedPresent) * 100 / float64(totalMarks))
	} else {
		res.AttendanceRate = 100
	}
	res.LastCheckIn = sessions[0].StartedAt.Format("Jan 2 · 03:04 PM")
	return res
}

func computeStudentStats(records []entities.AttendanceRecord) (float64, int, string) {
	if len(records) == 0 {
		return 100.0, 0, "No sessions yet"
	}
	presentOrExcused := 0
	streak := 0
	streakOpen := true
	lastSeen := "Pending"
	for _, rec := range records {
		if isCountedPresent(rec.Status) {
			presentOrExcused++
			streakOpen = false
			if rec.CheckedInAt != nil && lastSeen == "Pending" {
				lastSeen = rec.CheckedInAt.Format("Jan 2 · 03:04 PM")
			}
		} else if streakOpen && rec.Status == valueobjects.StatusAbsent {
			streak++
		}
	}
	rate := roundOneDecimal(float64(presentOrExcused) * 100 / float64(len(records)))
	return rate, streak, lastSeen
}

func isCountedPresent(status string) bool {
	return status == valueobjects.StatusPresent ||
		status == valueobjects.StatusLate ||
		status == valueobjects.StatusExcused
}

func roundOneDecimal(v float64) float64 {
	return math.Round(v*10) / 10
}

func toScheduleEntities(items []dto.ScheduleInput) []entities.ClassSchedule {
	out := make([]entities.ClassSchedule, 0, len(items))
	for _, item := range items {
		out = append(out, entities.ClassSchedule{
			Day:       item.Day,
			StartTime: item.Start,
			EndTime:   item.End,
		})
	}
	return out
}

func (s *ClassService) findExistingStudentByEmail(ctx context.Context, email string) (*entities.User, bool, error) {
	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain_errors.ErrUserNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if existing.Role != valueobjects.RoleStudent {
		return nil, false, nil
	}
	return existing, true, nil
}

func (s *ClassService) enrollInTargets(
	ctx context.Context,
	teacherID uuid.UUID,
	student *entities.User,
	classIDs []uint,
	codes []string,
) (bool, error) {
	owned, err := s.classRepo.ListByTeacherID(ctx, teacherID)
	if err != nil {
		return false, err
	}
	byID := make(map[uint]entities.Classroom, len(owned))
	byCode := make(map[string]entities.Classroom, len(owned))
	for _, c := range owned {
		byID[c.ID] = c
		byCode[strings.ToUpper(c.Code)] = c
	}

	var targets []entities.Classroom
	for _, cid := range classIDs {
		if course, ok := byID[cid]; ok {
			targets = append(targets, course)
		}
	}
	if len(classIDs) == 0 {
		for _, raw := range codes {
			if course, ok := byCode[strings.ToUpper(strings.TrimSpace(raw))]; ok {
				targets = append(targets, course)
			}
		}
	}
	if len(targets) == 0 {
		return false, fmt.Errorf("%w: no matching instructor courses found", domain_errors.ErrClassNotFound)
	}

	anyAdded := false
	for _, course := range targets {
		already, err := s.classRepo.IsStudentEnrolled(ctx, course.ID, student.ID)
		if err != nil {
			return false, err
		}
		if !already {
			anyAdded = true
		}
		if err := s.classRepo.UpsertEnrollment(ctx, &entities.Enrollment{
			ClassID:     course.ID,
			StudentID:   student.ID,
			StudentCode: student.Code,
		}); err != nil {
			return false, err
		}
	}
	return anyAdded, nil
}

func resolveInstructorName(c *entities.Classroom) string {
	if strings.TrimSpace(c.InstructorName) != "" {
		return strings.TrimSpace(c.InstructorName)
	}
	if c.Teacher != nil && c.Teacher.FullName != "" {
		return c.Teacher.FullName
	}
	return "Faculty"
}

func toClassResponse(c *entities.Classroom) *dto.ClassResponse {
	schedules := make([]dto.ClassScheduleDTO, 0, len(c.Schedules))
	for _, sc := range c.Schedules {
		schedules = append(schedules, dto.ClassScheduleDTO{
			ID:    sc.ID,
			Day:   sc.Day,
			Start: sc.StartTime,
			End:   sc.EndTime,
		})
	}
	return &dto.ClassResponse{
		ID:             c.ID,
		Code:           c.Code,
		Name:           c.Name,
		Room:           c.Room,
		Icon:           c.Icon,
		Instructor:     resolveInstructorName(c),
		EnrolledCount:  len(c.Enrollments),
		AttendanceRate: 100,
		LastCheckIn:    "New course",
		Schedules:      schedules,
	}
}
