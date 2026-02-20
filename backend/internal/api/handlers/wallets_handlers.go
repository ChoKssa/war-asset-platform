package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/ChoKssa/war-asset/internal/api/dto"
	"github.com/ChoKssa/war-asset/internal/api/utils"
	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	Svc          *services.Services
	ChallengeTTL time.Duration
	AppName      string
}

func NewWalletHandler(svc *services.Services) *WalletHandler {
	return &WalletHandler{
		Svc:          svc,
		ChallengeTTL: 10 * time.Minute,
		AppName:      "War-Asset",
	}
}

func (h *WalletHandler) ListMyWallets(c *gin.Context) {
	uid, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	ws, err := h.Svc.Repo.ListUserWallets(c.Request.Context(), uid)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	out := make([]dto.WalletDTO, 0, len(ws))
	for _, w := range ws {
		out = append(out, dto.WalletDTO{
			ID:       w.ID,
			ChainID:  w.ChainID,
			Address:  w.Address,
			Verified: w.Verified,
		})
	}

	c.JSON(http.StatusOK, gin.H{"wallets": out})
}

func (h *WalletHandler) CreateWalletChallenge(c *gin.Context) {
	uid, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	var req dto.CreateChallengeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid input", err))
		return
	}

	addr := strings.ToLower(req.Address)
	if !common.IsHexAddress(addr) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid address format"))
		return
	}

	nonce, err := utils.RandomHex(32)
	if err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.ServerErr, "nonce_error"))
		return
	}

	expiresAt := time.Now().UTC().Add(h.ChallengeTTL)

	msg := utils.BuildWalletLinkMessage(h.AppName, req.ChainID, addr, nonce, expiresAt)

	ch := &models.WalletLinkChallenge{
		UserID:    uid,
		ChainID:   req.ChainID,
		Address:   addr,
		Nonce:     nonce,
		Message:   msg,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}

	if err := h.Svc.Repo.CreateWalletChallenge(c.Request.Context(), ch); err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.CreateChallengeResponse{
		Nonce:     nonce,
		Message:   msg,
		ExpiresAt: expiresAt,
	})
}

func (h *WalletHandler) VerifyWallet(c *gin.Context) {
	uid, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	var req dto.VerifyWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid body", err))
		return
	}

	addr := strings.ToLower(req.Address)
	if !common.IsHexAddress(addr) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid address format"))
		return
	}

	ch, err := h.Svc.Repo.GetWalletChallengeByNonce(c.Request.Context(), req.Nonce)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	if ch.UserID != uid {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "forbidden"))
		return
	}

	if ch.ChainID != req.ChainID || strings.ToLower(ch.Address) != addr {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "challenge_mismatch"))
		return
	}

	now := time.Now().UTC()
	if now.After(ch.ExpiresAt) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "challenge_expired"))
		return
	}
	if ch.UsedAt != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "challenge_used"))
		return
	}

	ok, err := evm.VerifyPersonalSign(addr, ch.Message, req.Signature)
	if err != nil || !ok {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid_signature"))
		return
	}

	if err := h.Svc.Repo.MarkWalletChallengeUsed(c.Request.Context(), ch.ID, now); err != nil {
		xerrors.RespondError(c, err)
		return
	}

	w, err := h.Svc.Repo.UpsertUserWalletVerified(c.Request.Context(), uid, req.ChainID, addr)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	// Add address to ComplianceRegistry whitelist
	if _, err := h.Svc.Evm.SetWhitelisted(c.Request.Context(), common.HexToAddress(addr), true); err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.VerifyWalletResponse{
		WalletID: w.ID,
		ChainID:  w.ChainID,
		Address:  w.Address,
		Verified: w.Verified,
	})
}

func (h *WalletHandler) DeleteMyWallet(c *gin.Context) {
	uid, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	var walletID uint
	if err := utils.ParseUintParam(c, "wallet_id", &walletID); err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid_wallet_id"))
		return
	}

	// Get wallet before deletion to get address
	ws, err := h.Svc.Repo.ListUserWallets(c.Request.Context(), uid)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	var walletAddress string
	for _, w := range ws {
		if w.ID == walletID {
			walletAddress = w.Address
			break
		}
	}

	if walletAddress == "" {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "wallet_not_found"))
		return
	}

	// Remove address from ComplianceRegistry whitelist
	if _, err := h.Svc.Evm.SetWhitelisted(c.Request.Context(), common.HexToAddress(walletAddress), false); err != nil {
		xerrors.RespondError(c, err)
		return
	}

	if err := h.Svc.Repo.DeleteUserWallet(c.Request.Context(), uid, walletID); err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *WalletHandler) BlacklistWallet(c *gin.Context) {
	var req dto.BlacklistWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid body", err))
		return
	}

	addr := strings.ToLower(req.Address)
	if !common.IsHexAddress(addr) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid address format"))
		return
	}

	_, err := h.Svc.Evm.SetBlacklisted(c.Request.Context(), common.HexToAddress(addr), true)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	if err := h.Svc.Repo.RevokeWallet(c.Request.Context(), req.ChainID, addr); err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.Status(http.StatusOK)
}
