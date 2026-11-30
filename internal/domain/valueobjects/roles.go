package valueobjects

const (
	RoleTeacher = "teacher"
	RoleStudent = "student"
)

func IsValidRole(role string) bool {
	return role == RoleTeacher || role == RoleStudent
}
