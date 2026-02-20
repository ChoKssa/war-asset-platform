package dto

import "time"

type WalletDTO struct {
	ID       uint   `json:"id"`
	ChainID  uint64 `json:"chain_id"`
	Address  string `json:"address"`
	Verified bool   `json:"verified"`
}

type CreateChallengeRequest struct {
	ChainID uint64 `json:"chain_id" binding:"required"`
	Address string `json:"address" binding:"required"`
}

type CreateChallengeResponse struct {
	Nonce     string    `json:"nonce"`
	Message   string    `json:"message"`
	ExpiresAt time.Time `json:"expires_at"`
}

type VerifyWalletRequest struct {
	ChainID   uint64 `json:"chain_id" binding:"required"`
	Address   string `json:"address" binding:"required"`
	Nonce     string `json:"nonce" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

type VerifyWalletResponse struct {
	WalletID uint   `json:"wallet_id"`
	ChainID  uint64 `json:"chain_id"`
	Address  string `json:"address"`
	Verified bool   `json:"verified"`
}

type BlacklistWalletRequest struct {
	ChainID uint64 `json:"chain_id" binding:"required"`
	Address string `json:"address" binding:"required"`
}
