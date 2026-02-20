package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/ChoKssa/war-asset/internal/api/dto"
	"github.com/ChoKssa/war-asset/internal/api/utils"
	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

type TokenizationHandler struct {
	Svc *services.Services
}

func NewTokenizationHandler(svc *services.Services) *TokenizationHandler {
	return &TokenizationHandler{Svc: svc}
}

func (h *TokenizationHandler) CreateTokenization(c *gin.Context) {
	userID, err := utils.UserID(c)

	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	var req dto.CreateTokenizationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid body", err))
		return
	}

	wallet, err := h.Svc.Repo.GetUserWalletByAddress(c.Request.Context(), req.ChainID, userID, strings.ToLower(req.WalletAddress))

	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	out, err := h.Svc.Repo.CreateTokenizationRequest(c.Request.Context(), repository.CreateTokenizationRequestParams{
		ChainID:        req.ChainID,
		UserID:         userID,
		WalletAddress:  wallet.Address,
		UserWalletID:   &wallet.ID,
		Name:           req.Name,
		Description:    req.Description,
		ImagesIpfsCIDs: req.ImageCIDs,
	})
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": out.ID, "status": out.Status})
}

func (h *TokenizationHandler) ListMyTokenizations(c *gin.Context) {
	userID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	limit, offset := utils.ParsePagination(c)

	items, err := h.Svc.Repo.ListTokenizationRequestsByUser(c.Request.Context(), userID, repository.Pagination{
		Limit: limit, Offset: offset,
	})
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *TokenizationHandler) GetMyTokenization(c *gin.Context) {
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

	req, err := h.Svc.Repo.GetTokenizationRequestByID(c.Request.Context(), id)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	if req.UserID != userID {
		xerrors.RespondError(c, xerrors.New(xerrors.Forbidden, "forbidden"))
		return
	}

	c.JSON(http.StatusOK, req)
}

func (h *TokenizationHandler) AdminGetTokenization(c *gin.Context) {
	var id uint
	if err := utils.ParseUintParam(c, "id", &id); err != nil {
		xerrors.RespondError(c, err)
		return
	}
	req, err := h.Svc.Repo.GetTokenizationRequestByID(c.Request.Context(), id)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, req)
}

func (h *TokenizationHandler) AdminListTokenizations(c *gin.Context) {
	limit, offset := utils.ParsePagination(c)

	var f repository.ListTokenizationAdminFilters
	if v := c.Query("chain_id"); v != "" {
		x, _ := strconv.ParseUint(v, 10, 64)
		f.ChainID = &x
	}
	if v := c.Query("status"); v != "" {
		s := models.TokenizationStatus(v)
		f.Status = &s
	}

	items, err := h.Svc.Repo.ListTokenizationRequestsAdmin(c.Request.Context(), f, repository.Pagination{
		Limit: limit, Offset: offset,
	})
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *TokenizationHandler) AdminReviewTokenization(c *gin.Context) {
	var id uint
	err := utils.ParseUintParam(c, "id", &id)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	var body dto.ReviewTokenizationReq
	if err := c.ShouldBindJSON(&body); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid body", err))
		return
	}

	adminUserID, err := utils.UserID(c)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	err = h.Svc.Repo.ReviewTokenizationRequest(c.Request.Context(), repository.ReviewDecisionParams{
		RequestID:       uint(id),
		AdminUserID:     adminUserID,
		Accept:          body.Accept,
		RejectionReason: body.RejectionReason,
	})
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	if !body.Accept {
		c.JSON(http.StatusOK, gin.H{"ok": true, "status": models.TokenizationRejected})
		return
	}

	go func() {
		ctx := context.Background()
		_ = h.Svc.Tokenisation.ProcessAccepted(ctx, uint(id))
	}()

	c.JSON(http.StatusOK, gin.H{"ok": true, "status": models.TokenizationProcessing})
}
