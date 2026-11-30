package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Classroom struct {
	ID             uint            `json:"id" gorm:"primaryKey;autoIncrement"`
	TeacherID      uuid.UUID       `json:"teacherId" gorm:"type:text;index;not null"`
	Code           string          `json:"code" gorm:"type:text;index;not null"`
	Name           string          `json:"name" gorm:"type:text;not null"`
	Room           string          `json:"room" gorm:"type:text;default:'Room TBA'"`
	InstructorName string          `json:"instructorName" gorm:"type:text"`
	Icon           string          `json:"icon" gorm:"type:text;default:'default'"`
	Teacher        *User           `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
	Schedules      []ClassSchedule `json:"schedules,omitempty" gorm:"foreignKey:ClassID;constraint:OnDelete:CASCADE"`
	Enrollments    []Enrollment    `json:"enrollments,omitempty" gorm:"foreignKey:ClassID;constraint:OnDelete:CASCADE"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt  `json:"-" gorm:"index"`
}

type ClassSchedule struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	ClassID   uint      `json:"classId" gorm:"index;not null"`
	Day       string    `json:"day" gorm:"type:text;not null"`
	StartTime string    `json:"start" gorm:"type:text;not null"`
	EndTime   string    `json:"end" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Enrollment struct {
	ID          uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	ClassID     uint       `json:"classId" gorm:"uniqueIndex:idx_class_student;not null"`
	StudentID   uuid.UUID  `json:"studentId" gorm:"type:text;uniqueIndex:idx_class_student;not null"`
	StudentCode string     `json:"studentCode" gorm:"type:text"`
	Student     *User      `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	Classroom   *Classroom `json:"classroom,omitempty" gorm:"foreignKey:ClassID"`
	CreatedAt   time.Time  `json:"createdAt"`
}
