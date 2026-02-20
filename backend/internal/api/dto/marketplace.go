package dto

import "time"

type TxPayload struct {
	To    string `json:"to"`              // 0x...
	Data  string `json:"data"`            // 0x...
	Value string `json:"value,omitempty"` // "0" by default
}

type ApprovalStep struct {
	Kind     string    `json:"kind"` // "erc20_approve" | "erc721_setApprovalForAll"
	Contract string    `json:"contract"`
	Spender  string    `json:"spender,omitempty"`
	Operator string    `json:"operator,omitempty"`
	Amount   string    `json:"amount,omitempty"` // for ERC20 approve
	Tx       TxPayload `json:"tx"`
}

type CreateListingReq struct {
	ChainID       uint64 `json:"chain_id" binding:"required"`
	WalletAddress string `json:"wallet_address" binding:"required"`
	TokenID       string `json:"token_id" binding:"required"`
	PriceWat      string `json:"price_wat" binding:"required"` // 18d integer string
}

type CreateListingResp struct {
	Approvals []ApprovalStep `json:"approvals"`
	CreateTx  TxPayload      `json:"create_tx"`
}

type CancelListingReq struct {
	ChainID       uint64 `json:"chain_id" binding:"required"`
	WalletAddress string `json:"wallet_address" binding:"required"`
	ListingID     string `json:"listing_id" binding:"required"`
}

type CancelListingResp struct {
	CancelTx TxPayload `json:"cancel_tx"`
}

type BuyListingReq struct {
	ChainID       uint64 `json:"chain_id" binding:"required"`
	WalletAddress string `json:"wallet_address" binding:"required"`
	ListingID     string `json:"listing_id" binding:"required"`
}

type BuyListingResp struct {
	Approvals []ApprovalStep `json:"approvals"`
	BuyTx     TxPayload      `json:"buy_tx"`
}

type ListingView struct {
	ChainID      uint64
	Marketplace  string
	ListingID    string
	Seller       string
	NFT          string
	TokenID      string
	PriceWat     string
	Active       bool
	Buyer        *string
	CreatedBlock uint64
	UpdatedBlock uint64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
