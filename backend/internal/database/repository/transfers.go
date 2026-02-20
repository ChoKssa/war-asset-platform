package repository

import (
	"context"
	"math/big"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) UpsertTransfer(ctx context.Context, tt *models.TokenTransfer) error {
	return r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "chain_id"}, {Name: "tx_hash"}, {Name: "log_index"}},
		DoNothing: true,
	}).Create(tt).Error
}

func (r *Repository) ApplyWatDelta(ctx context.Context, chainID uint64, from, to common.Address, amount *big.Int) error {
	zero := common.Address{}
	now := time.Now().UTC()

	// debit from (except mint)
	if from != zero {
		if err := r.addBalanceDelta(ctx, chainID, from.Hex(), new(big.Int).Neg(amount), now); err != nil {
			return err
		}
	}
	// credit to (except burn)
	if to != zero {
		if err := r.addBalanceDelta(ctx, chainID, to.Hex(), amount, now); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) addBalanceDelta(ctx context.Context, chainID uint64, addr string, delta *big.Int, now time.Time) error {
	var row models.WatBalance
	err := r.DB.WithContext(ctx).
		Where("chain_id = ? AND address = ?", chainID, addr).
		First(&row).Error

	cur := big.NewInt(0)
	if err == nil {
		cur.SetString(row.Balance, 10)
	} else if err != gorm.ErrRecordNotFound {
		return err
	}

	newBal := new(big.Int).Add(cur, delta)
	if newBal.Sign() < 0 {
		newBal = big.NewInt(0)
	}

	up := models.WatBalance{
		ChainID:   chainID,
		Address:   addr,
		Balance:   newBal.String(),
		UpdatedAt: now,
		CreatedAt: now,
	}

	return r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "chain_id"}, {Name: "address"}},
		DoUpdates: clause.AssignmentColumns([]string{"balance", "updated_at"}),
	}).Create(&up).Error
}

func (r *Repository) ApplyNftOwner(ctx context.Context, chainID uint64, contract common.Address, tokenID *big.Int, owner common.Address) error {
	now := time.Now().UTC()
	up := models.NFTOwnership{
		ChainID:   chainID,
		Contract:  contract.Hex(),
		TokenID:   tokenID.String(),
		Owner:     owner.Hex(),
		UpdatedAt: now,
		CreatedAt: now,
	}
	return r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "chain_id"}, {Name: "contract"}, {Name: "token_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"owner", "updated_at"}),
	}).Create(&up).Error
}
