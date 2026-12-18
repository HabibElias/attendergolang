package database

import (
	"log"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"gorm.io/gorm"
)

// MigrateModels runs GORM AutoMigrate and creates SQLite indexes on the provided DB.
func MigrateModels(db *gorm.DB) error {
	grandfather := !db.Migrator().HasColumn(&entities.User{}, "email_verified_at")
	if err := db.AutoMigrate(
		&entities.User{},
		&entities.Session{},
		&entities.Classroom{},
		&entities.ClassSchedule{},
		&entities.Enrollment{},
		&entities.AttendanceSession{},
		&entities.AttendanceRecord{},
		&entities.ExcuseRequest{},
		&entities.CourseJoinRequest{},
		&entities.CampusEvent{},
		&entities.VerificationToken{},
		&entities.MFABackupCode{},
		&entities.RoleChangeRequest{},
		&entities.AccessReview{},
		&entities.AuditLog{},
		&entities.SecurityAlert{},
		&entities.SystemState{},
	); err != nil {
		return err
	}
	if grandfather {
		// Accounts created before email verification existed are treated as verified.
		if err := db.Exec("UPDATE users SET email_verified_at = created_at WHERE email_verified_at IS NULL").Error; err != nil {
			return err
		}
	}
	if err := EnsureIndexesOnDB(db); err != nil {
		return err
	}
	return EnsureAppendOnlyAudit(db)
}

// EnsureAppendOnlyAudit installs triggers that reject UPDATE and DELETE on audit_logs.
func EnsureAppendOnlyAudit(db *gorm.DB) error {
	statements := []string{
		`CREATE TRIGGER IF NOT EXISTS audit_logs_no_update BEFORE UPDATE ON audit_logs
		 BEGIN SELECT RAISE(ABORT, 'audit_logs is append-only'); END;`,
		`CREATE TRIGGER IF NOT EXISTS audit_logs_no_delete BEFORE DELETE ON audit_logs
		 BEGIN SELECT RAISE(ABORT, 'audit_logs is append-only'); END;`,
	}
	for _, stmt := range statements {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}

func Migrate() {
	if err := MigrateModels(DB); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}
	log.Println("SQLite database schema migrated cleanly")
}
