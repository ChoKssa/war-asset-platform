package dto

type CreateTokenizationReq struct {
	ChainID       uint64   `json:"chain_id" binding:"required"`
	WalletAddress string   `json:"address" binding:"required"`
	Name          string   `json:"name" binding:"required"`
	Description   string   `json:"description" binding:"required"`
	ImageCIDs     []string `json:"image_cids" binding:"required,min=1"`
}

type ReviewTokenizationReq struct {
	Accept          bool    `json:"accept"`
	RejectionReason *string `json:"rejection_reason"`
}
