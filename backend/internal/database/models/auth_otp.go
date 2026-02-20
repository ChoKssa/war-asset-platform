package models

import "time"

type AuthOTP struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"size:320;not null;index:idx_otp_email_created,priority:1"`
	Purpose   string    `gorm:"size:32;not null;index:idx_otp_email_created,priority:2"`
	CodeHash  string    `gorm:"size:128;not null"`
	FirstName string    `gorm:"size:100"`
	LastName  string    `gorm:"size:100"`
	ExpiresAt time.Time `gorm:"not null;index"`
	UsedAt    *time.Time
	Tries     uint      `gorm:"not null;default:0"`
	CreatedAt time.Time `gorm:"not null;index:idx_otp_email_created,priority:3"`
}

func (AuthOTP) TableName() string { return "auth_otps" }
