package repository

import (
	"errors"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) GetOrCreateCursor(name string, chainID uint64, defaultBlock uint64) (models.IndexerCursor, error) {
	var cur models.IndexerCursor
	err := r.DB.Where("name = ? AND chain_id = ?", name, chainID).First(&cur).Error
	if err == nil {
		return cur, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.IndexerCursor{}, xerrors.Wrap(xerrors.ServerErr, "failed to get cursor", err)
	}

	cur = models.IndexerCursor{
		Name:      name,
		ChainID:   chainID,
		LastBlock: defaultBlock,
	}
	if err := r.WithTransaction(func(tx *gorm.DB) error {
		return tx.Create(&cur).Error
	}); err != nil {
		return models.IndexerCursor{}, xerrors.Wrap(xerrors.ServerErr, "failed to create cursor", err)
	}
	return cur, nil
}

func (r *Repository) UpdateCursorIfGreater(id uint, newBlock uint64) error {
	return r.WithTransaction(func(tx *gorm.DB) error {
		return tx.Model(&models.IndexerCursor{}).
			Where("id = ? AND last_block < ?", id, newBlock).
			Clauses(clause.Returning{}).
			Update("last_block", newBlock).Error
	})
}
