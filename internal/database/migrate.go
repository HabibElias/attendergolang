package database

import (
	"log"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"gorm.io/gorm"
)

// MigrateModels runs GORM AutoMigrate and creates SQLite indexes on the provided DB.
func MigrateModels(db *gorm.DB) error {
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
	); err != nil {
		return err
	}
	return EnsureIndexesOnDB(db)
}

func Migrate() {
	if err := MigrateModels(DB); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}
	log.Println("SQLite database schema migrated cleanly")
}
