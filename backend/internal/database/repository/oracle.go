package repository

import (
	"context"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"gorm.io/gorm/clause"
)

func (r *Repository) InsertOracleSnapshotDoNothing(ctx context.Context, snap *models.OracleSnapshot) (bool, error) {
	res := r.DB.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "chain_id"},
				{Name: "oracle"},
				{Name: "block_number"},
			},
			DoNothing: true,
		}).
		Create(snap)

	if res.Error != nil {
		return false, res.Error
	}
	// RowsAffected == 1 => insert, 0 => conflict/do nothing
	return res.RowsAffected == 1, nil
}
