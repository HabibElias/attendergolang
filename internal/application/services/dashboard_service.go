package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/google/uuid"
)

type DashboardService struct {
	classSvc   *ClassService
	sessionSvc *SessionService
	reqSvc     *RequestService
	eventRepo  repositories.CampusEventRepository
}

func NewDashboardService(
	classSvc *ClassService,
	sessionSvc *SessionService,
	reqSvc *RequestService,
	eventRepo repositories.CampusEventRepository,
) *DashboardService {
	return &DashboardService{
		classSvc:   classSvc,
		sessionSvc: sessionSvc,
		reqSvc:     reqSvc,
		eventRepo:  eventRepo,
	}
}

func (s *DashboardService) GetDashboard(ctx context.Context, userID uuid.UUID, role string) (*dto.DashboardResponse, error) {
	classes, err := s.classSvc.ListClasses(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	overview, err := s.sessionSvc.ListSessionsOverview(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	requests, err := s.reqSvc.ListRequests(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	events, err := s.ListCalendarEvents(ctx, userID, role)
	if err != nil {
		return nil, err
	}

	directory := make([]dto.DirectoryStudentResponse, 0)
	receipts := make([]dto.CheckInReceiptResponse, 0)
	if role == valueobjects.RoleTeacher {
		if items, err := s.classSvc.ListDirectory(ctx, userID); err == nil && items != nil {
			directory = items
		}
	} else {
		if items, err := s.sessionSvc.ListStudentReceipts(ctx, userID); err == nil && items != nil {
			receipts = items
		}
	}

	joinRequests, err := s.classSvc.ListJoinRequests(ctx, userID, role)
	if err != nil {
		joinRequests = []dto.JoinRequestResponse{}
	}

	trend := buildTrendPoints(overview.PastSessions, overview.ActiveRoster)
	return &dto.DashboardResponse{
		Role:           role,
		WeeklyTrend:    trend,
		Classes:        classes,
		ActiveSession:  overview.ActiveSession,
		ActiveRoster:   overview.ActiveRoster,
		Directory:      directory,
		Receipts:       receipts,
		Requests:       requests,
		JoinRequests:   joinRequests,
		CalendarEvents: events,
	}, nil
}

func (s *DashboardService) ListCalendarEvents(ctx context.Context, userID uuid.UUID, role string) ([]dto.CalendarEventDTO, error) {
	classes, err := s.classSvc.ListClasses(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	overview, err := s.sessionSvc.ListSessionsOverview(ctx, userID, role)
	if err != nil {
		return nil, err
	}

	statusByKey := make(map[string]string)
	for _, past := range overview.PastSessions {
		for _, r := range past.Roster {
			if role == valueobjects.RoleStudent && r.StudentID == userID {
				statusByKey[fmt.Sprintf("%d", past.ClassID)] = r.Status
			}
		}
	}

	events := make([]dto.CalendarEventDTO, 0)
	now := time.Now()
	monday := now.AddDate(0, 0, -int((now.Weekday()+6)%7))
	dayOffsets := map[string]int{
		"Monday": 0, "Tuesday": 1, "Wednesday": 2, "Thursday": 3,
		"Friday": 4, "Saturday": 5, "Sunday": 6,
	}

	for week := -1; week <= 1; week++ {
		for _, cls := range classes {
			for _, sc := range cls.Schedules {
				offset, ok := dayOffsets[sc.Day]
				if !ok {
					continue
				}
				dateStr := monday.AddDate(0, 0, week*7+offset).Format("2006-01-02")
				kind := "scheduled"
				if week < 0 {
					if st, ok := statusByKey[fmt.Sprintf("%d", cls.ID)]; ok && st != "" && st != valueobjects.StatusAbsent {
						kind = st
					} else if role == valueobjects.RoleTeacher {
						kind = "present"
					}
				}
				events = append(events, dto.CalendarEventDTO{
					ID:         fmt.Sprintf("sch-%d-%d-%s", cls.ID, sc.ID, dateStr),
					Date:       dateStr,
					CourseCode: cls.Code,
					CourseName: cls.Name,
					Room:       cls.Room,
					TimeRange:  sc.Start + " – " + sc.End,
					Kind:       kind,
				})
			}
		}
	}

	campusEvents, err := s.eventRepo.ListAll(ctx)
	if err == nil {
		for _, ce := range campusEvents {
			events = append(events, dto.CalendarEventDTO{
				ID:         fmt.Sprintf("campus-%d", ce.ID),
				Date:       ce.Date,
				CourseCode: ce.CourseCode,
				CourseName: ce.CourseName,
				Room:       ce.Room,
				TimeRange:  ce.TimeRange,
				Kind:       ce.Kind,
			})
		}
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].Date < events[j].Date
	})
	return events, nil
}

func uniqueTrendLabel(p dto.PastSessionSummaryResponse, counts map[string]int) string {
	if counts[p.CourseCode] <= 1 {
		return p.CourseCode
	}
	short := p.DateLabel
	if idx := strings.Index(short, ", "); idx >= 0 && idx+2 < len(short) {
		short = short[idx+2:]
	}
	if short == "" {
		return p.CourseCode
	}
	return p.CourseCode + " · " + short
}

func buildTrendPoints(past []dto.PastSessionSummaryResponse, activeRoster []dto.RosterItemResponse) []dto.TrendPointDTO {
	if len(past) == 0 && len(activeRoster) == 0 {
		return []dto.TrendPointDTO{}
	}
	points := make([]dto.TrendPointDTO, 0, 6)
	start := len(past) - 5
	if start < 0 {
		start = 0
	}
	codeCounts := make(map[string]int)
	for i := len(past) - 1; i >= start; i-- {
		codeCounts[past[i].CourseCode]++
	}
	for i := len(past) - 1; i >= start; i-- {
		p := past[i]
		points = append(points, dto.TrendPointDTO{
			Label:   uniqueTrendLabel(p, codeCounts),
			Present: p.PresentCount,
			Late:    p.LateCount,
			Excused: p.ExcusedCount,
			Absent:  p.AbsentCount,
		})
	}
	if len(activeRoster) > 0 {
		var p, l, e, a int
		for _, r := range activeRoster {
			switch r.Status {
			case valueobjects.StatusPresent:
				p++
			case valueobjects.StatusLate:
				l++
			case valueobjects.StatusExcused:
				e++
			default:
				a++
			}
		}
		points = append(points, dto.TrendPointDTO{
			Label:   "Live",
			Present: p,
			Late:    l,
			Excused: e,
			Absent:  a,
		})
	}
	return points
}
