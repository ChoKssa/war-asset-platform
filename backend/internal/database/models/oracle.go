package models

import "time"

type OracleSnapshot struct {
	ID          uint      `gorm:"primaryKey"`
	ChainID     uint64    `gorm:"not null;uniqueIndex:idx_oracle_snap_uniq"`
	BlockNumber uint64    `gorm:"not null;index;uniqueIndex:idx_oracle_snap_uniq"`
	BlockTime   time.Time `gorm:"not null;index"`

	Oracle string `gorm:"size:42;not null;uniqueIndex:idx_oracle_snap_uniq;index"`

	Pool       string `gorm:"size:42;not null;index"`
	Token0     string `gorm:"size:42;not null;index"`
	Token1     string `gorm:"size:42;not null;index"`
	TwapWindow uint32 `gorm:"not null"`

	WatPriceUsdcE6 string `gorm:"type:numeric;not null"`

	CreatedAt time.Time `gorm:"not null;index"`
}

func (OracleSnapshot) TableName() string { return "oracle_snapshots" }
