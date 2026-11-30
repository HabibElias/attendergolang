package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttendanceSession struct {
	ID                   uint               `json:"id" gorm:"primaryKey;autoIncrement"`
	ClassID              uint               `json:"classId" gorm:"index;not null"`
	ScheduleID           *uint              `json:"scheduleId,omitempty"`
	SessionDate          string             `json:"sessionDate" gorm:"type:text;not null"`
	AttendanceCode       string             `json:"attendanceCode" gorm:"type:text;index;not null"`
	IsActive             bool               `json:"isActive" gorm:"index;not null"`
	StartedAt            time.Time          `json:"startedAt"`
	EndedAt              *time.Time         `json:"endedAt,omitempty"`
	CodeExpiresAt        time.Time          `json:"codeExpiresAt"`
	RotationSeconds      int                `json:"rotationSeconds" gorm:"default:60"`
	LateAfterMinutes     int                `json:"lateAfterMinutes" gorm:"default:10"`
	EnforceGeofence      bool               `json:"enforceGeofence" gorm:"not null"`
	GeofenceRadiusMeters int                `json:"geofenceRadiusMeters" gorm:"default:50"`
	Classroom            *Classroom         `json:"classroom,omitempty" gorm:"foreignKey:ClassID"`
	Records              []AttendanceRecord `json:"records,omitempty" gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	CreatedAt            time.Time          `json:"createdAt"`
	UpdatedAt            time.Time          `json:"updatedAt"`
}

type AttendanceRecord struct {
	ID             uuid.UUID          `json:"id" gorm:"type:text;primaryKey"`
	SessionID      uint               `json:"sessionId" gorm:"uniqueIndex:idx_session_student;not null"`
	ClassID        uint               `json:"classId" gorm:"index;not null"`
	StudentID      uuid.UUID          `json:"studentId" gorm:"type:text;uniqueIndex:idx_session_student;not null"`
	Status         string             `json:"status" gorm:"type:text;not null"`
	Channel        string             `json:"channel" gorm:"type:text;not null"`
	DistanceMeters int                `json:"distanceMeters" gorm:"default:0"`
	CheckedInAt    *time.Time         `json:"checkedInAt,omitempty"`
	Student        *User              `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	Session        *AttendanceSession `json:"session,omitempty" gorm:"foreignKey:SessionID"`
	CreatedAt      time.Time          `json:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
}

func (r *AttendanceRecord) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
