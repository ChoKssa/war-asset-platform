package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Pagination struct {
	Limit  int
	Offset int
}

func (p Pagination) normalized() (limit, offset int) {
	limit = p.Limit
	offset = p.Offset
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

type CreateTokenizationRequestParams struct {
	ChainID        uint64
	UserID         uint
	WalletAddress  string
	UserWalletID   *uint
	Name           string
	Description    string
	ImagesIpfsCIDs []string
}

func (r *Repository) CreateTokenizationRequest(ctx context.Context, p CreateTokenizationRequestParams) (*models.TokenizationRequest, error) {
	now := time.Now().UTC()

	req := &models.TokenizationRequest{
		ChainID:         p.ChainID,
		UserID:          p.UserID,
		UserWalletID:    *p.UserWalletID,
		Name:            p.Name,
		Description:     p.Description,
		Status:          models.TokenizationSubmitted,
		CreatedAt:       now,
		UpdatedAt:       now,
		ReviewedAt:      nil,
		ReviewedBy:      nil,
		RejectionReason: nil,
	}

	var images []models.TokenizationImage
	for i, cid := range p.ImagesIpfsCIDs {
		images = append(images, models.TokenizationImage{
			SortIndex: uint(i),
			Cid:       cid,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	err := r.WithTransaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(req).Error; err != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to create tokenization request", err)
		}
		if len(images) > 0 {
			for i := range images {
				images[i].RequestID = req.ID
			}
			if err := tx.WithContext(ctx).Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "request_id"}, {Name: "sort_index"}},
				DoUpdates: clause.AssignmentColumns([]string{"cid", "updated_at"}),
			}).Create(&images).Error; err != nil {
				return xerrors.Wrap(xerrors.ServerErr, "failed to create tokenization images", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.GetTokenizationRequestByID(ctx, req.ID)
}

func (r *Repository) GetTokenizationRequestByID(ctx context.Context, id uint) (*models.TokenizationRequest, error) {
	var req models.TokenizationRequest
	err := r.DB.WithContext(ctx).
		Preload("User").
		Preload("UserWallet").
		Preload("TokenizationImages", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_index asc")
		}).
		First(&req, "id = ?", id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, xerrors.New(xerrors.NotFound, "tokenization request not found")
	}
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *Repository) ListTokenizationRequestsByUser(ctx context.Context, userID uint, pag Pagination) ([]models.TokenizationRequest, error) {
	limit, offset := pag.normalized()

	var out []models.TokenizationRequest
	err := r.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		Preload("User").
		Preload("UserWallet").
		Preload("ReviewedBy").
		Preload("TokenizationImages", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_index asc")
		}).
		Order("id desc").
		Limit(limit).Offset(offset).
		Find(&out).Error
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to list tokenization requests by user", err)
	}
	return out, nil
}

type ListTokenizationAdminFilters struct {
	ChainID *uint64
	Status  *models.TokenizationStatus
}

func (r *Repository) ListTokenizationRequestsAdmin(ctx context.Context, f ListTokenizationAdminFilters, pag Pagination) ([]models.TokenizationRequest, error) {
	limit, offset := pag.normalized()

	q := r.DB.WithContext(ctx).Model(&models.TokenizationRequest{})
	if f.ChainID != nil {
		q = q.Where("chain_id = ?", *f.ChainID)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	q = q.Preload("TokenizationImages", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_index asc")
	})

	var out []models.TokenizationRequest
	err := q.Order("id desc").Limit(limit).Offset(offset).Find(&out).Error
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to list tokenization requests admin", err)
	}
	return out, nil
}

type ReviewDecisionParams struct {
	RequestID   uint
	AdminUserID uint

	Accept          bool
	RejectionReason *string
}

func (r *Repository) ReviewTokenizationRequest(ctx context.Context, p ReviewDecisionParams) error {
	now := time.Now().UTC()

	return r.WithTransaction(func(tx *gorm.DB) error {
		var req models.TokenizationRequest
		if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&req, "id = ?", p.RequestID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return xerrors.New(xerrors.NotFound, "tokenization request not found")
			}
			return xerrors.Wrap(xerrors.ServerErr, "failed to fetch tokenization request for review", err)
		}

		if req.Status != models.TokenizationSubmitted {
			return xerrors.New(xerrors.InvalidRequest, "tokenization request is not in a reviewable state")
		}

		updates := map[string]any{
			"reviewed_at":         now,
			"updated_at":          now,
			"reviewed_by_user_id": p.AdminUserID,
		}

		if p.Accept {
			updates["status"] = models.TokenizationProcessing
			updates["rejection_reason"] = nil
		} else {
			updates["status"] = models.TokenizationRejected
			updates["rejection_reason"] = p.RejectionReason
		}

		if err := tx.WithContext(ctx).Model(&models.TokenizationRequest{}).
			Where("id = ?", p.RequestID).
			Updates(updates).Error; err != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to update tokenization request review status", err)
		}
		return nil
	})
}

func (r *Repository) MarkTokenizationProcessing(ctx context.Context, requestID uint) error {
	now := time.Now().UTC()
	var rowsAffected int64
	err := r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Model(&models.TokenizationRequest{}).
			Where("id = ? AND status = ?", requestID, models.TokenizationSubmitted).
			Updates(map[string]any{
				"status":     models.TokenizationProcessing,
				"updated_at": now,
			})
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to mark tokenization processing", res.Error)
		}
		rowsAffected = res.RowsAffected
		return nil
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return xerrors.New(xerrors.InvalidRequest, "tokenization request is not in a valid state to be marked as processing")
	}
	return nil
}

func (r *Repository) SetTokenizationMetadata(ctx context.Context, requestID uint, metadataCID string, tokenURI string) error {
	now := time.Now().UTC()
	return r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Model(&models.TokenizationRequest{}).
			Where("id = ? AND ipfs_metadata_cid IS NULL", requestID).
			Updates(map[string]any{
				"ipfs_metadata_cid": metadataCID,
				"token_uri":         tokenURI,
				"updated_at":        now,
			})
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to set tokenization metadata", res.Error)
		}
		return nil
	})
}

func (r *Repository) MarkTokenizationMintSubmitted(ctx context.Context, requestID uint, txHash string) error {
	now := time.Now().UTC()
	return r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Model(&models.TokenizationRequest{}).
			Where("id = ? AND mint_tx_hash IS NULL", requestID).
			Updates(map[string]any{
				"status":            models.TokenizationMintSubmitted,
				"mint_tx_hash":      txHash,
				"mint_submitted_at": now,
				"updated_at":        now,
			})
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to mark tokenization mint submitted", res.Error)
		}
		return nil
	})
}

func (r *Repository) MarkTokenizationFailed(ctx context.Context, requestID uint, reason string) error {
	now := time.Now().UTC()
	var rowsAffected int64
	err := r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Model(&models.TokenizationRequest{}).
			Where("id = ? AND status IN ?", requestID, []models.TokenizationStatus{
				models.TokenizationProcessing,
				models.TokenizationMintSubmitted,
			}).
			Updates(map[string]any{
				"status":         models.TokenizationFailed,
				"failure_reason": reason,
				"failed_at":      now,
				"updated_at":     now,
			})
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to mark tokenization failed", res.Error)
		}
		rowsAffected = res.RowsAffected
		return nil
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return xerrors.New(xerrors.InvalidRequest, "tokenization request is not in a valid state to be marked as failed")
	}
	return nil
}
