package database

import "gorm.io/gorm"

func EnsureIndexesOnDB(db *gorm.DB) error {
	statements := []string{
		"CREATE INDEX IF NOT EXISTS idx_classrooms_teacher_id ON classrooms(teacher_id)",
		"CREATE INDEX IF NOT EXISTS idx_class_schedules_class_id ON class_schedules(class_id)",
		"CREATE INDEX IF NOT EXISTS idx_attendance_sessions_class_active ON attendance_sessions(class_id, is_active)",
		"CREATE INDEX IF NOT EXISTS idx_attendance_records_class_student ON attendance_records(class_id, student_id)",
		"CREATE INDEX IF NOT EXISTS idx_excuse_requests_class_status ON excuse_requests(class_id, status)",
		"CREATE INDEX IF NOT EXISTS idx_join_requests_class_status ON course_join_requests(class_id, status)",
	}
	for _, stmt := range statements {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}
