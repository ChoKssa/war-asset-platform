package models

import "time"

type MarketplaceEvent struct {
	ID          uint   `gorm:"primaryKey"`
	ChainID     uint64 `gorm:"not null;uniqueIndex:idx_mkt_evt_uniq"`
	TxHash      string `gorm:"size:66;not null;uniqueIndex:idx_mkt_evt_uniq"`
	LogIndex    uint   `gorm:"not null;uniqueIndex:idx_mkt_evt_uniq"`
	BlockNumber uint64 `gorm:"not null;index"`
	Marketplace string `gorm:"size:42;not null;index"`

	EventType string `gorm:"size:32;not null;index"` // listing_created|listing_cancelled|sale|min_listing_value_updated

	// Common
	ListingID *string `gorm:"type:numeric;index"`

	// ListingCreated fields
	Seller   *string `gorm:"size:42;index"`
	NFT      *string `gorm:"size:42;index"`
	TokenID  *string `gorm:"type:numeric;index"`
	PriceWat *string `gorm:"type:numeric"`

	// Sale fields
	Buyer *string `gorm:"size:42;index"`

	// MinListingValueUpdated fields
	MinListingValueUsdcE6 *string `gorm:"type:numeric"`

	CreatedAt time.Time `gorm:"not null;index"`
}

func (MarketplaceEvent) TableName() string { return "marketplace_events" }

type MarketplaceListing struct {
	ID          uint   `gorm:"primaryKey"`
	ChainID     uint64 `gorm:"not null;uniqueIndex:idx_mkt_listing_uniq"`
	Marketplace string `gorm:"size:42;not null;uniqueIndex:idx_mkt_listing_uniq"`
	ListingID   string `gorm:"type:numeric;not null;uniqueIndex:idx_mkt_listing_uniq"`

	Seller   string `gorm:"size:42;not null;index"`
	NFT      string `gorm:"size:42;not null;index"`
	TokenID  string `gorm:"type:numeric;not null;index"`
	PriceWat string `gorm:"type:numeric;not null"`

	Active bool    `gorm:"not null;index"`
	Buyer  *string `gorm:"size:42;index"`

	CreatedBlock uint64    `gorm:"not null;index"`
	UpdatedBlock uint64    `gorm:"not null;index"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null;index"`
}

func (MarketplaceListing) TableName() string { return "marketplace_listings" }
