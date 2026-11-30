package entities

import "time"

type CampusEvent struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Date       string    `json:"date" gorm:"type:text;index;not null"`
	CourseCode string    `json:"courseCode" gorm:"type:text;not null"`
	CourseName string    `json:"courseName" gorm:"type:text;not null"`
	Room       string    `json:"room" gorm:"type:text;default:'Campus'"`
	TimeRange  string    `json:"timeRange" gorm:"type:text;default:'All Day'"`
	Kind       string    `json:"kind" gorm:"type:text;default:'holiday'"`
	CreatedAt  time.Time `json:"createdAt"`
}
