package models

import "time"

// Raw events (idempotent by (chain_id, tx_hash, log_index))
type TokenTransfer struct {
	ID          uint      `gorm:"primaryKey"`
	ChainID     uint64    `gorm:"not null;uniqueIndex:idx_transfer_uniq"`
	BlockNumber uint64    `gorm:"not null;index"`
	BlockTime   time.Time `gorm:"not null;index"`

	TxHash   string `gorm:"size:66;not null;uniqueIndex:idx_transfer_uniq"`
	LogIndex uint   `gorm:"not null;uniqueIndex:idx_transfer_uniq"`

	Contract string `gorm:"size:42;not null;index"` // token address
	Standard string `gorm:"size:8;not null;index"`  // "erc20" or "erc721"

	From string `gorm:"size:42;not null;index"`
	To   string `gorm:"size:42;not null;index"`

	// ERC20
	Amount *string `gorm:"type:numeric;null"` // store as decimal string

	// ERC721
	TokenID *string `gorm:"type:numeric;null"`

	CreatedAt time.Time `gorm:"not null;index"`
}

func (TokenTransfer) TableName() string { return "token_transfers" }

// Current WAT balances (best-effort view; source of truth remains chain)
type WatBalance struct {
	ID        uint      `gorm:"primaryKey"`
	ChainID   uint64    `gorm:"not null;uniqueIndex:idx_wat_balance_uniq"`
	Address   string    `gorm:"size:42;not null;uniqueIndex:idx_wat_balance_uniq"`
	Balance   string    `gorm:"type:numeric;not null"` // decimal string
	UpdatedAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"not null"`
}

func (WatBalance) TableName() string { return "wat_balances" }

// Current NFT ownership
type NFTOwnership struct {
	ID        uint      `gorm:"primaryKey"`
	ChainID   uint64    `gorm:"not null;uniqueIndex:idx_nft_owner_uniq"`
	Contract  string    `gorm:"size:42;not null;uniqueIndex:idx_nft_owner_uniq"`
	TokenID   string    `gorm:"type:numeric;not null;uniqueIndex:idx_nft_owner_uniq"`
	Owner     string    `gorm:"size:42;not null;index"`
	UpdatedAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"not null"`
}

func (NFTOwnership) TableName() string { return "nft_ownerships" }
