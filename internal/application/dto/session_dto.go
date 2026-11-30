package dto

import "time"

type StartSessionRequest struct {
	ClassID              uint  `json:"classId" validate:"required,gt=0"`
	ScheduleID           *uint `json:"scheduleId,omitempty"`
	RotationSeconds      int   `json:"rotationSeconds" validate:"omitempty,min=15,max=600"`
	LateAfterMinutes     int   `json:"lateAfterMinutes" validate:"omitempty,min=1,max=120"`
	EnforceGeofence      *bool `json:"enforceGeofence,omitempty"`
	GeofenceRadiusMeters int   `json:"geofenceRadiusMeters" validate:"omitempty,min=10,max=2000"`
}

type SessionResponse struct {
	ID                   uint       `json:"id"`
	ClassID              uint       `json:"classId"`
	ClassName            string     `json:"className"`
	ClassCode            string     `json:"classCode"`
	Room                 string     `json:"room"`
	ScheduleID           *uint      `json:"scheduleId,omitempty"`
	SessionDate          string     `json:"sessionDate"`
	AttendanceCode       string     `json:"attendanceCode"`
	IsActive             bool       `json:"isActive"`
	StartedAt            time.Time  `json:"startedAt"`
	EndedAt              *time.Time `json:"endedAt,omitempty"`
	SecondsRemaining     int        `json:"secondsRemaining"`
	RotationSeconds      int        `json:"rotationSeconds"`
	LateAfterMinutes     int        `json:"lateAfterMinutes"`
	EnforceGeofence      bool       `json:"enforceGeofence"`
	GeofenceRadiusMeters int        `json:"geofenceRadiusMeters"`
}

type PastSessionSummaryResponse struct {
	ID                   uint                 `json:"id"`
	ClassID              uint                 `json:"classId"`
	CourseCode           string               `json:"courseCode"`
	ClassName            string               `json:"className"`
	Room                 string               `json:"room"`
	DateLabel            string               `json:"dateLabel"`
	TimeRange            string               `json:"timeRange"`
	RotationSeconds      int                  `json:"rotationSeconds"`
	LateAfterMinutes     int                  `json:"lateAfterMinutes"`
	EnforceGeofence      bool                 `json:"enforceGeofence"`
	GeofenceRadiusMeters int                  `json:"geofenceRadiusMeters"`
	PresentCount         int                  `json:"presentCount"`
	LateCount            int                  `json:"lateCount"`
	AbsentCount          int                  `json:"absentCount"`
	ExcusedCount         int                  `json:"excusedCount"`
	TotalStudents        int                  `json:"totalStudents"`
	Roster               []RosterItemResponse `json:"roster"`
}

type SessionsOverviewResponse struct {
	ActiveSession *SessionResponse             `json:"activeSession"`
	ActiveRoster  []RosterItemResponse         `json:"activeRoster"`
	PastSessions  []PastSessionSummaryResponse `json:"pastSessions"`
}

type SessionDetailResponse struct {
	Session SessionResponse             `json:"session"`
	Roster  []RosterItemResponse        `json:"roster"`
	Past    *PastSessionSummaryResponse `json:"past,omitempty"`
}
