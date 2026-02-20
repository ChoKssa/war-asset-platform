package models

import "time"

type TokenizationStatus string

const (
	TokenizationSubmitted     TokenizationStatus = "submitted"
	TokenizationProcessing    TokenizationStatus = "processing"
	TokenizationMintSubmitted TokenizationStatus = "mint_submitted"
	TokenizationRejected      TokenizationStatus = "rejected"
	TokenizationFailed        TokenizationStatus = "failed"
)

type TokenizationRequest struct {
	ID uint `gorm:"primaryKey"`

	ChainID uint64 `gorm:"not null;index"`

	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	UserWalletID uint       `gorm:"not null;index"`
	UserWallet   UserWallet `gorm:"foreignKey:UserWalletID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	Name        string `gorm:"type:varchar(200);not null"`
	Description string `gorm:"type:text;not null"`

	TokenizationImages []TokenizationImage `gorm:"foreignKey:RequestID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	Status TokenizationStatus `gorm:"type:varchar(32);not null;index"`

	ReviewedAt       *time.Time `gorm:"index"`
	ReviewedByUserID *uint      `gorm:"index"`
	ReviewedBy       *User      `gorm:"foreignKey:ReviewedByUserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	RejectionReason  *string    `gorm:"type:text"`

	IpfsMetadataCid *string `gorm:"type:varchar(128);index"`
	TokenURI        *string `gorm:"type:text"`

	MintTxHash      *string    `gorm:"size:66;index"`
	MintSubmittedAt *time.Time `gorm:"index"`
	TokenID         *string    `gorm:"type:numeric;index"`
	MintedAt        *time.Time `gorm:"index"`

	FailureReason *string    `gorm:"type:text"`
	FailedAt      *time.Time `gorm:"index"`

	CreatedAt time.Time `gorm:"not null;index"`
	UpdatedAt time.Time `gorm:"not null;index"`
}

type TokenizationImage struct {
	ID uint `gorm:"primaryKey"`

	RequestID uint                `gorm:"not null;index;uniqueIndex:uniq_req_sort"`
	Request   TokenizationRequest `gorm:"foreignKey:RequestID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	SortIndex uint `gorm:"not null;uniqueIndex:uniq_req_sort"`

	Cid string `gorm:"type:varchar(128);not null;index"`

	CreatedAt time.Time `gorm:"not null;index"`
	UpdatedAt time.Time `gorm:"not null;index"`
}
