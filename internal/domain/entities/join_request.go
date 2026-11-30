package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseJoinRequest struct {
	ID         uuid.UUID  `json:"id" gorm:"type:text;primaryKey"`
	ClassID    uint       `json:"classId" gorm:"uniqueIndex:idx_join_class_student;not null"`
	StudentID  uuid.UUID  `json:"studentId" gorm:"type:text;uniqueIndex:idx_join_class_student;not null"`
	Note       string     `json:"note" gorm:"type:text"`
	Status     string     `json:"status" gorm:"type:text;index;not null"`
	ReviewedBy *uuid.UUID `json:"reviewedBy,omitempty" gorm:"type:text"`
	ReviewedAt *time.Time `json:"reviewedAt,omitempty"`
	Classroom  *Classroom `json:"classroom,omitempty" gorm:"foreignKey:ClassID;constraint:OnDelete:CASCADE"`
	Student    *User      `json:"student,omitempty" gorm:"foreignKey:StudentID;constraint:OnDelete:CASCADE"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

func (r *CourseJoinRequest) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
