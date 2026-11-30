package dto

type TrendPointDTO struct {
	Label   string `json:"label"`
	Present int    `json:"present"`
	Late    int    `json:"late"`
	Excused int    `json:"excused"`
	Absent  int    `json:"absent"`
}

type CalendarEventDTO struct {
	ID         string `json:"id"`
	Date       string `json:"date"`
	CourseCode string `json:"courseCode"`
	CourseName string `json:"courseName"`
	Room       string `json:"room"`
	TimeRange  string `json:"timeRange"`
	Kind       string `json:"kind"`
}

type DashboardResponse struct {
	Role           string                     `json:"role"`
	WeeklyTrend    []TrendPointDTO            `json:"weeklyTrend"`
	Classes        []ClassResponse            `json:"classes"`
	ActiveSession  *SessionResponse           `json:"activeSession"`
	ActiveRoster   []RosterItemResponse       `json:"activeRoster"`
	Directory      []DirectoryStudentResponse `json:"directory"`
	Receipts       []CheckInReceiptResponse   `json:"receipts"`
	Requests       []ExcuseRequestResponse    `json:"requests"`
	JoinRequests   []JoinRequestResponse      `json:"joinRequests"`
	CalendarEvents []CalendarEventDTO         `json:"calendarEvents"`
}
