package handlers

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/ChoKssa/war-asset/internal/api/dto"
	"github.com/ChoKssa/war-asset/internal/api/utils"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
)

type MarketplaceHandlers struct {
	Svc *services.Services
}

func NewMarketplaceHandlers(svc *services.Services) *MarketplaceHandlers {
	return &MarketplaceHandlers{Svc: svc}
}

func (h *MarketplaceHandlers) CreateListing(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "unauthenticated"))
		return
	}

	var req dto.CreateListingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_body"))
		return
	}

	wallet := common.HexToAddress(req.WalletAddress)
	if wallet == (common.Address{}) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_wallet"))
		return
	}

	verified, err := h.Svc.Repo.IsVerifiedWalletOfUser(c, userID, req.ChainID, strings.ToLower(wallet.Hex()))
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !verified {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "wallet not verified"))
		return
	}

	tokenID, ok := new(big.Int).SetString(req.TokenID, 10)
	priceWat, ok2 := new(big.Int).SetString(req.PriceWat, 10)
	if !ok || !ok2 || priceWat.Sign() <= 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_token_id_or_price"))
		return
	}

	owner, err := h.Svc.Evm.CallERC721OwnerOf(c, tokenID)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !strings.EqualFold(owner.Hex(), wallet.Hex()) {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "not owner of token"))
		return
	}

	approvals := []dto.ApprovalStep{}

	isAll, err := h.Svc.Evm.CallERC721IsApprovedForAll(c, wallet)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !isAll {
		ga, err := h.Svc.Evm.CallERC721GetApproved(c, tokenID)
		if err != nil {
			xerrors.RespondError(c, err)
			return
		}
		if !strings.EqualFold(ga.Hex(), h.Svc.Evm.Contracts.Marketplace.Hex()) {
			data, err := h.Svc.Evm.EncodeERC721SetApprovalForAll(true)
			if err != nil {
				xerrors.RespondError(c, err)
				return
			}
			approvals = append(approvals, dto.ApprovalStep{
				Kind:     "erc721_setApprovalForAll",
				Contract: h.Svc.Evm.Contracts.MiniatureNFT.Hex(),
				Operator: h.Svc.Evm.Contracts.Marketplace.Hex(),
				Tx: dto.TxPayload{
					To:    h.Svc.Evm.Contracts.MiniatureNFT.Hex(),
					Data:  "0x" + common.Bytes2Hex(data),
					Value: "0",
				},
			})
		}
	}

	callData, err := h.Svc.Evm.EncodeMarketplaceCreateListing(tokenID, priceWat)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.CreateListingResp{
		Approvals: approvals,
		CreateTx: dto.TxPayload{
			To:    h.Svc.Evm.Contracts.Marketplace.Hex(),
			Data:  "0x" + common.Bytes2Hex(callData),
			Value: "0",
		},
	})
}

func (h *MarketplaceHandlers) CancelListing(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "unauthenticated"))
		return
	}

	var req dto.CancelListingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_body"))
		return
	}

	wallet := common.HexToAddress(req.WalletAddress)
	if wallet == (common.Address{}) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_wallet"))
		return
	}

	ok, err := h.Svc.Repo.IsVerifiedWalletOfUser(c, userID, req.ChainID, strings.ToLower(wallet.Hex()))
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !ok {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "wallet_not_verified"))
		return
	}

	listingID, ok2 := new(big.Int).SetString(req.ListingID, 10)
	if !ok2 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_listing_id"))
		return
	}

	l, err := h.Svc.Repo.GetMarketplaceListing(c, req.ChainID, strings.ToLower(h.Svc.Evm.Contracts.Marketplace.Hex()), listingID.String())
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !l.Active {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "listing_not_active"))
		return
	}
	if !strings.EqualFold(l.Seller, wallet.Hex()) {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "not_seller"))
		return
	}

	on, err := h.Svc.Evm.CallMarketplaceListing(c, listingID)
	if err == nil && !on.Active {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "listing_not_active_on_chain"))
		return
	}

	data, err := h.Svc.Evm.EncodeMarketplaceCancelListing(listingID)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.CancelListingResp{
		CancelTx: dto.TxPayload{
			To:    h.Svc.Evm.Contracts.Marketplace.Hex(),
			Data:  "0x" + common.Bytes2Hex(data),
			Value: "0",
		},
	})
}

func (h *MarketplaceHandlers) BuyListing(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "unauthenticated"))
		return
	}

	var req dto.BuyListingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_body"))
		return
	}

	buyer := common.HexToAddress(req.WalletAddress)
	if buyer == (common.Address{}) {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_wallet"))
		return
	}

	ok, err := h.Svc.Repo.IsVerifiedWalletOfUser(c, userID, req.ChainID, strings.ToLower(buyer.Hex()))
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !ok {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "wallet_not_verified"))
		return
	}

	listingID, ok2 := new(big.Int).SetString(req.ListingID, 10)
	if !ok2 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_listing_id"))
		return
	}

	// Read listing from DB
	l, err := h.Svc.Repo.GetMarketplaceListing(c, req.ChainID, strings.ToLower(h.Svc.Evm.Contracts.Marketplace.Hex()), listingID.String())
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if !l.Active {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "listing_not_active"))
		return
	}

	priceWat, ok3 := new(big.Int).SetString(l.PriceWat, 10)
	if !ok3 || priceWat.Sign() <= 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.ServerErr, "bad_listing_price"))
		return
	}

	on, err := h.Svc.Evm.CallMarketplaceListing(c, listingID)
	if err == nil {
		if !on.Active {
			xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "listing_not_active_on_chain"))
			return
		}
	}

	approvals := []dto.ApprovalStep{}

	allow, err := h.Svc.Evm.CallERC20Allowance(c, buyer)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if allow.Cmp(priceWat) < 0 {
		data, err := h.Svc.Evm.EncodeERC20Approve(h.Svc.Evm.Contracts.Marketplace, priceWat)
		if err != nil {
			xerrors.RespondError(c, err)
			return
		}
		approvals = append(approvals, dto.ApprovalStep{
			Kind:     "erc20_approve",
			Contract: h.Svc.Evm.Contracts.WAT.Hex(),
			Spender:  h.Svc.Evm.Contracts.Marketplace.Hex(),
			Amount:   priceWat.String(),
			Tx: dto.TxPayload{
				To:    h.Svc.Evm.Contracts.WAT.Hex(),
				Data:  "0x" + common.Bytes2Hex(data),
				Value: "0",
			},
		})
	}

	bal, err := h.Svc.Evm.CallERC20BalanceOf(c, buyer)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	if bal.Cmp(priceWat) < 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "insufficient_balance"))
		return
	}

	buyData, err := h.Svc.Evm.EncodeMarketplaceBuy(listingID)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.BuyListingResp{
		Approvals: approvals,
		BuyTx: dto.TxPayload{
			To:    h.Svc.Evm.Contracts.Marketplace.Hex(),
			Data:  "0x" + common.Bytes2Hex(buyData),
			Value: "0",
		},
	})
}

func (h *MarketplaceHandlers) GetListings(c *gin.Context) {
	chainIDStr := c.Query("chain_id")
	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "50")
	cursor := c.Query("cursor")
	sort := c.DefaultQuery("sort", "created_desc")

	chainID, ok := new(big.Int).SetString(chainIDStr, 10)
	if !ok {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_chain_id"))
		return
	}

	limit, ok2 := new(big.Int).SetString(limitStr, 10)
	if !ok2 || limit.Sign() <= 0 || limit.Cmp(big.NewInt(100)) > 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_limit"))
		return
	}

	items, nextCursor, err := h.Svc.Repo.ListMarketplaceListings(c, chainID.Uint64(), h.Svc.Evm.Contracts.Marketplace.Hex(), status, int(limit.Int64()), cursor, sort)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"listings":    items,
		"next_cursor": nextCursor,
	})
}

func (h *MarketplaceHandlers) GetListing(c *gin.Context) {
	chainIDStr := c.Query("chain_id")
	listingID := c.Param("listing_id")

	chainID, ok := new(big.Int).SetString(chainIDStr, 10)
	if !ok {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_chain_id"))
		return
	}

	l, err := h.Svc.Repo.GetMarketplaceListing(c, chainID.Uint64(), h.Svc.Evm.Contracts.Marketplace.Hex(), listingID)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, l)
}

func (h *MarketplaceHandlers) GetMyListings(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "unauthenticated"))
		return
	}
	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "50")
	cursor := c.Query("cursor")
	sort := c.DefaultQuery("sort", "created_desc")

	chainIDStr := c.Query("chain_id")

	chainID, ok := new(big.Int).SetString(chainIDStr, 10)
	if !ok {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_chain_id"))
		return
	}

	limit, ok2 := new(big.Int).SetString(limitStr, 10)
	if !ok2 || limit.Sign() <= 0 || limit.Cmp(big.NewInt(100)) > 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidRequest, "invalid_limit"))
		return
	}

	items, nextCursor, err := h.Svc.Repo.ListMyMarketplaceListings(c, userID, chainID.Uint64(), h.Svc.Evm.Contracts.Marketplace.Hex(), status, int(limit.Int64()), cursor, sort)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"listings":    items,
		"next_cursor": nextCursor,
	})
}
