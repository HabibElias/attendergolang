package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ExcuseRequest struct {
	ID          uuid.UUID  `json:"id" gorm:"type:text;primaryKey"`
	ClassID     uint       `json:"classId" gorm:"index;not null"`
	StudentID   uuid.UUID  `json:"studentId" gorm:"type:text;index;not null"`
	SessionDate string     `json:"sessionDate" gorm:"type:text;not null"`
	Category    string     `json:"category" gorm:"type:text;not null"`
	Reason      string     `json:"reason" gorm:"type:text;not null"`
	Status      string     `json:"status" gorm:"type:text;default:'pending';index"`
	ReviewedBy  *uuid.UUID `json:"reviewedBy,omitempty" gorm:"type:text"`
	ReviewedAt  *time.Time `json:"reviewedAt,omitempty"`
	Classroom   *Classroom `json:"classroom,omitempty" gorm:"foreignKey:ClassID"`
	Student     *User      `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func (e *ExcuseRequest) BeforeCreate(_ *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
