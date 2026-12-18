package valueobjects

const (
	RoleTeacher = "teacher"
	RoleStudent = "student"
	RoleAdmin   = "admin"
)

// IsValidRole reports roles a user may pick during onboarding.
func IsValidRole(role string) bool {
	return role == RoleTeacher || role == RoleStudent
}

// IsAssignableRole reports roles reachable through the approval workflow.
func IsAssignableRole(role string) bool {
	return IsValidRole(role) || role == RoleAdmin
}
