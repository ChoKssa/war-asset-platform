package models

import (
	"time"

	"gorm.io/gorm"
)

type IndexerCursor struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string         `gorm:"uniqueIndex;size:64;not null"`
	ChainID   uint64         `gorm:"not null;index"`
	LastBlock uint64         `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null;index"`
	CreatedAt time.Time      `gorm:"not null;index"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	Actor     string    `gorm:"size:64;index"`
	Action    string    `gorm:"size:64;index"`
	Details   string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"not null;index"`
}
