package handlers

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/ChoKssa/war-asset/internal/api/utils"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

type NFTHandler struct {
	Svc *services.Services
}

func NewNFTHandler(svc *services.Services) *NFTHandler {
	return &NFTHandler{Svc: svc}
}

func (h *NFTHandler) GetMyNFT(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	var id uint
	err = utils.ParseUintParam(c, "id", &id)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	chainID, err := utils.ParseUint64(c.Query("chain_id"))
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	contract := c.Query("contract")
	tokenID := c.Query("token_id")
	if contract == "" || tokenID == "" {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "contract and token_id are required"))
		return
	}

	nft, err := h.Svc.Repo.GetMyNFT(c.Request.Context(), repository.GetMyNFTParams{
		UserID:   userID,
		ChainID:  chainID,
		Contract: contract,
		TokenID:  tokenID,
	})
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, nft)
}

func (h *NFTHandler) ListMyNFTs(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	chainID, err := utils.ParseUint64(c.Query("chain_id"))
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	nfts, err := h.Svc.Repo.ListMyNFTs(c.Request.Context(), repository.ListMyNFTsParams{
		UserID:  userID,
		ChainID: chainID,
		Limit:   50,
	})
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, nfts)
}

func (h *NFTHandler) GetNFTMetadata(c *gin.Context) {
	chainID, err := utils.ParseUint64(c.Query("chain_id"))
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	contract := strings.TrimSpace(c.Query("contract"))
	tokenIDStr := strings.TrimSpace(c.Query("token_id"))
	if contract == "" || tokenIDStr == "" {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "contract and token_id are required"))
		return
	}
	// Seul le contrat MiniatureNFT est supporté pour tokenURI
	if !strings.EqualFold(contract, h.Svc.Evm.Contracts.MiniatureNFT.Hex()) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "metadata only available for the app NFT contract"))
		return
	}
	tokenID, ok := new(big.Int).SetString(tokenIDStr, 10)
	if !ok || tokenID.Sign() < 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid token_id"))
		return
	}
	_ = chainID // utilisé si on supporte plusieurs chaînes plus tard
	tokenURI, err := h.Svc.Evm.CallTokenURI(c.Request.Context(), tokenID)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token_uri": tokenURI})
}
