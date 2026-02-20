package models

import (
	"time"
)

type UserWallet struct {
	ID       uint   `gorm:"primaryKey"`
	ChainID  uint64 `gorm:"not null;uniqueIndex:uniq_wallet_chain_addr"`
	Address  string `gorm:"size:42;not null;uniqueIndex:uniq_wallet_chain_addr"`
	UserID   uint   `gorm:"not null;index;uniqueIndex:uniq_user_chain_addr"`
	Verified bool   `gorm:"not null;default:false;index"`

	CreatedAt time.Time `gorm:"not null;index"`
	UpdatedAt time.Time `gorm:"not null;index"`

	User User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type WalletLinkChallenge struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index"`
	ChainID   uint64    `gorm:"not null;index"`
	Address   string    `gorm:"size:42;not null;index"`
	Nonce     string    `gorm:"size:64;not null;uniqueIndex"`
	Message   string    `gorm:"type:text;not null"`
	ExpiresAt time.Time `gorm:"not null;index"`
	UsedAt    *time.Time

	UpdatedAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"not null;index"`
}
