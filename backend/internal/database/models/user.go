package models

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"size:320;not null;uniqueIndex"`
	FirstName string    `gorm:"size:100"`
	LastName  string    `gorm:"size:100"`
	IsAdmin   bool      `gorm:"not null;default:false;index"`
	CreatedAt time.Time `gorm:"not null;index"`
	UpdatedAt time.Time `gorm:"not null;index"`
}
