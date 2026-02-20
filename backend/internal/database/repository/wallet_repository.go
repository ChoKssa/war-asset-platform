package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) ListUserWallets(ctx context.Context, userID uint) ([]models.UserWallet, error) {
	var ws []models.UserWallet
	if err := r.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("id asc").
		Find(&ws).Error; err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to list user wallets", err)
	}
	return ws, nil
}

func (r *Repository) ListVerifiedUserWallets(ctx context.Context, userID, chainID uint) ([]models.UserWallet, error) {
	var ws []models.UserWallet
	if err := r.DB.WithContext(ctx).
		Where("user_id = ? AND chain_id = ? AND verified = ?", userID, chainID, true).
		Order("id asc").
		Find(&ws).Error; err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to list verified user wallets", err)
	}
	return ws, nil
}

func (r *Repository) IsVerifiedWalletOfUser(ctx context.Context, userID uint, chainID uint64, address string) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).
		Model(&models.UserWallet{}).
		Where("user_id = ? AND chain_id = ? AND LOWER(address) = ? AND verified = ?", userID, chainID, strings.ToLower(address), true).
		Count(&count).Error
	if err != nil {
		return false, xerrors.Wrap(xerrors.ServerErr, "failed to check if wallet is verified for user", err)
	}
	return count > 0, nil
}

func (r *Repository) GetUserWalletByAddress(ctx context.Context, chainID uint64, userID uint, address string) (*models.UserWallet, error) {
	var w models.UserWallet
	err := r.DB.WithContext(ctx).
		Where("chain_id = ? AND user_id = ? AND LOWER(address) = ?", chainID, userID, strings.ToLower(address)).
		First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, xerrors.Wrap(xerrors.NotFound, "wallet not found", err)
	}
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to get user wallet", err)
	}
	return &w, nil
}

func (r *Repository) CreateWalletChallenge(ctx context.Context, ch *models.WalletLinkChallenge) error {
	err := r.WithTransaction(func(tx *gorm.DB) error {
		return tx.WithContext(ctx).
			Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "nonce"}},
				DoUpdates: clause.Assignments(map[string]interface{}{
					"address":    ch.Address,
					"chain_id":   ch.ChainID,
					"expires_at": ch.ExpiresAt,
					"message":    ch.Message,
					"updated_at": time.Now().UTC(),
				}),
			}).
			Create(ch).Error
	})
	if err != nil {
		return xerrors.Wrap(xerrors.ServerErr, "failed to create wallet challenge", err)
	}
	return nil
}

func (r *Repository) GetWalletChallengeByNonce(ctx context.Context, nonce string) (*models.WalletLinkChallenge, error) {
	var ch models.WalletLinkChallenge
	err := r.DB.WithContext(ctx).Where("nonce = ?", nonce).First(&ch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, xerrors.Wrap(xerrors.NotFound, "wallet challenge not found", err)
	}
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to get wallet challenge", err)
	}
	return &ch, nil
}

func (r *Repository) MarkWalletChallengeUsed(ctx context.Context, id uint, usedAt time.Time) error {
	var rowsAffected int64
	err := r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).
			Model(&models.WalletLinkChallenge{}).
			Where("id = ? AND used_at IS NULL", id).
			Update("used_at", usedAt)
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to mark wallet challenge used", res.Error)
		}
		rowsAffected = res.RowsAffected
		return nil
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return xerrors.New(xerrors.Conflict, "wallet challenge already used")
	}
	return nil
}

// UpsertUserWalletVerified:
// - refuse si (chain_id,address) existe déjà pour un autre user
// - sinon crée ou update Verified=true
func (r *Repository) UpsertUserWalletVerified(ctx context.Context, userID uint, chainID uint64, address string) (*models.UserWallet, error) {
	addr := strings.ToLower(address)
	returnWallet := &models.UserWallet{}

	err := r.WithTransaction(func(tx *gorm.DB) error {
		// Vérifier si le wallet existe déjà pour un autre utilisateur
		var existing models.UserWallet
		err := tx.WithContext(ctx).Where("chain_id = ? AND address = ?", chainID, addr).First(&existing).Error
		if err == nil && existing.UserID != userID {
			return xerrors.New(xerrors.Conflict, "wallet already linked to another user")
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return xerrors.Wrap(xerrors.ServerErr, "failed to query existing wallet", err)
		}

		// Utiliser UPSERT avec ON CONFLICT pour créer ou mettre à jour
		now := time.Now().UTC()
		w := models.UserWallet{
			UserID:    userID,
			ChainID:   chainID,
			Address:   addr,
			Verified:  true,
			CreatedAt: now,
			UpdatedAt: now,
		}

		err = tx.WithContext(ctx).
			Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: "chain_id"},
					{Name: "address"},
				},
				DoUpdates: clause.Assignments(map[string]interface{}{
					"verified":   true,
					"updated_at": now,
				}),
			}).
			Create(&w).Error

		if err != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to upsert wallet", err)
		}

		// Récupérer le wallet final après l'upsert
		if err := tx.WithContext(ctx).
			Where("chain_id = ? AND address = ?", chainID, addr).
			First(returnWallet).Error; err != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to fetch wallet after upsert", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return returnWallet, nil
}

func (r *Repository) DeleteUserWallet(ctx context.Context, userID uint, walletID uint) error {
	var rowsAffected int64
	err := r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).
			Where("id = ? AND user_id = ?", walletID, userID).
			Delete(&models.UserWallet{})
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to delete user wallet", res.Error)
		}
		rowsAffected = res.RowsAffected
		return nil
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return xerrors.New(xerrors.NotFound, "wallet not found")
	}
	return nil
}

func (r *Repository) RevokeWallet(ctx context.Context, chainID uint64, address string) error {
	addr := strings.ToLower(address)
	var rowsAffected int64
	err := r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).
			Model(&models.UserWallet{}).
			Where("chain_id = ? AND address = ?", chainID, addr).
			Update("verified", false)
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to revoke wallet", res.Error)
		}
		rowsAffected = res.RowsAffected
		return nil
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return xerrors.New(xerrors.NotFound, "wallet not found")
	}
	return nil
}
