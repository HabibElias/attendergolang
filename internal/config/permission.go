package config

import "github.com/HabibElias/attendergolang/internal/domain/valueobjects"

type Permission struct {
	API    string `json:"api"`
	Method string `json:"method"`
}

var permSharedWorkspace = []Permission{
	{API: "/dashboard", Method: "GET"},
	{API: "/calendar", Method: "GET"},
}

var permTeacherClasses = []Permission{
	{API: "/classes", Method: "GET"},
	{API: "/classes", Method: "POST"},
	{API: "/classes/:id", Method: "GET"},
	{API: "/classes/:id", Method: "PUT"},
	{API: "/classes/:id", Method: "DELETE"},
	{API: "/classes/students", Method: "GET"},
	{API: "/classes/students", Method: "POST"},
	{API: "/classes/students/bulk", Method: "POST"},
	{API: "/classes/join-requests", Method: "GET"},
	{API: "/classes/join-requests/:id/review", Method: "PATCH"},
}

var permTeacherSessions = []Permission{
	{API: "/sessions", Method: "GET"},
	{API: "/sessions", Method: "POST"},
	{API: "/sessions/:id", Method: "GET"},
	{API: "/sessions/:classId/rotate", Method: "POST"},
	{API: "/sessions/:classId/close", Method: "POST"},
	{API: "/attendance/sessions/:sessionId/roster", Method: "GET"},
	{API: "/attendance/sessions/:sessionId/roster/:studentId", Method: "PATCH"},
}

var permStudentClassesAndCheckIn = []Permission{
	{API: "/classes", Method: "GET"},
	{API: "/classes/join", Method: "POST"},
	{API: "/classes/join-requests", Method: "GET"},
	{API: "/classes/join-requests", Method: "POST"},
	{API: "/classes/:id", Method: "GET"},
	{API: "/sessions", Method: "GET"},
	{API: "/sessions/:id", Method: "GET"},
	{API: "/attendance/checkin", Method: "POST"},
	{API: "/attendance/receipts", Method: "GET"},
}

var permTeacherRequests = []Permission{
	{API: "/requests", Method: "GET"},
	{API: "/requests/:id/review", Method: "PATCH"},
}

var permStudentRequests = []Permission{
	{API: "/requests", Method: "GET"},
	{API: "/requests", Method: "POST"},
}

var RolePermissions = map[string][]Permission{
	valueobjects.RoleTeacher: mergePermissions(
		permSharedWorkspace,
		permTeacherClasses,
		permTeacherSessions,
		permTeacherRequests,
	),
	valueobjects.RoleStudent: mergePermissions(
		permSharedWorkspace,
		permStudentClassesAndCheckIn,
		permStudentRequests,
	),
}

func mergePermissions(groups ...[]Permission) []Permission {
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	merged := make([]Permission, 0, total)
	for _, g := range groups {
		merged = append(merged, g...)
	}
	return merged
}
