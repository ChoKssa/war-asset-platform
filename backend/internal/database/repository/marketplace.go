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

type MarketplaceEventInsertResult struct {
	Inserted bool
}

func (r *Repository) InsertMarketplaceEventDoNothing(ctx context.Context, evt *models.MarketplaceEvent) (MarketplaceEventInsertResult, error) {
	var insertResult MarketplaceEventInsertResult
	err := r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "chain_id"}, {Name: "tx_hash"}, {Name: "log_index"}},
			DoNothing: true,
		}).Create(evt)
		if res.Error != nil {
			return res.Error
		}
		insertResult = MarketplaceEventInsertResult{Inserted: res.RowsAffected > 0}
		return nil
	})
	if err != nil {
		return MarketplaceEventInsertResult{}, err
	}
	return insertResult, nil
}

func (r *Repository) UpsertMarketplaceListingCreated(ctx context.Context, listing *models.MarketplaceListing) error {
	now := time.Now().UTC()
	listing.UpdatedAt = now
	if listing.CreatedAt.IsZero() {
		listing.CreatedAt = now
	}

	return r.WithTransaction(func(tx *gorm.DB) error {
		return tx.WithContext(ctx).Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "chain_id"},
				{Name: "marketplace"},
				{Name: "listing_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"seller", "nft", "token_id", "price_wat",
				"active", "buyer",
				"created_block", "updated_block",
				"updated_at",
			}),
			Where: clause.Where{
				Exprs: []clause.Expression{
					clause.Expr{SQL: "EXCLUDED.updated_block >= marketplace_listings.updated_block"},
				},
			},
		}).Create(listing).Error
	})
}

func (r *Repository) SetMarketplaceListingInactive(ctx context.Context, chainID uint64, marketplace string, listingID string, updatedBlock uint64, buyer *string) error {
	now := time.Now().UTC()
	updates := map[string]any{
		"active":        false,
		"updated_block": updatedBlock,
		"updated_at":    now,
	}
	if buyer != nil {
		updates["buyer"] = *buyer
	}

	return r.WithTransaction(func(tx *gorm.DB) error {
		return tx.WithContext(ctx).
			Model(&models.MarketplaceListing{}).
			Where("chain_id = ? AND LOWER(marketplace) = ? AND listing_id = ? AND updated_block < ?", chainID, strings.ToLower(marketplace), listingID, updatedBlock).
			Updates(updates).Error
	})
}

func (r *Repository) GetMarketplaceListing(ctx context.Context, chainID uint64, marketplace string, listingID string) (*models.MarketplaceListing, error) {
	var l models.MarketplaceListing
	err := r.DB.WithContext(ctx).
		Where("chain_id = ? AND LOWER(marketplace) = ? AND listing_id = ?", chainID, strings.ToLower(marketplace), listingID).
		First(&l).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, xerrors.New(xerrors.NotFound, "listing_not_found")
		}
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed_to_get_listing", err)
	}
	return &l, nil
}

func (r *Repository) ListMarketplaceListings(
	ctx context.Context,
	chainID uint64,
	marketplace string,
	status string,
	limit int,
	cursor string,
	sort string,
) (items []models.MarketplaceListing, nextCursor *string, err error) {
	query := r.DB.WithContext(ctx).Model(&models.MarketplaceListing{}).
		Where("chain_id = ? AND LOWER(marketplace) = ?", chainID, strings.ToLower(marketplace))

	switch status {
	case "active":
		query = query.Where("active = ?", true)
	case "inactive":
		query = query.Where("active = ?", false)
	}

	switch sort {
	case "created_desc":
		query = query.Order("created_at DESC")
	case "price_asc":
		query = query.Order("price_wat ASC")
	case "price_desc":
		query = query.Order("price_wat DESC")
	default:
		query = query.Order("created_at DESC")
	}

	if cursor != "" {
		query = query.Where("created_at < ?", cursor)
	}

	err = query.Limit(limit + 1).Find(&items).Error
	if err != nil {
		return nil, nil, xerrors.Wrap(xerrors.ServerErr, "failed_to_list_listings", err)
	}

	if len(items) > limit {
		nextCursorVal := items[limit].CreatedAt.Format(time.RFC3339Nano)
		nextCursor = &nextCursorVal
		items = items[:limit]
	}

	return items, nextCursor, nil
}

func (r *Repository) ListMyMarketplaceListings(
	ctx context.Context,
	userID uint,
	chainID uint64,
	marketplace string,
	status string,
	limit int,
	cursor string,
	sort string,
) ([]models.MarketplaceListing, *string, error) {
	var wallets []models.UserWallet
	err := r.DB.WithContext(ctx).
		Model(&models.UserWallet{}).
		Where("user_id = ? AND chain_id = ?", userID, chainID).
		Find(&wallets).Error
	if err != nil {
		return nil, nil, xerrors.Wrap(xerrors.ServerErr, "failed_to_get_user_wallets", err)
	}
	if len(wallets) == 0 {
		return []models.MarketplaceListing{}, nil, nil // no wallets, return empty list
	}

	walletAddrs := make([]string, len(wallets))
	for i, w := range wallets {
		walletAddrs[i] = strings.ToLower(w.Address)
	}

	query := r.DB.WithContext(ctx).Model(&models.MarketplaceListing{}).
		Where("chain_id = ? AND LOWER(marketplace) = ? AND (LOWER(seller) IN ? OR LOWER(buyer) IN ?)", chainID, strings.ToLower(marketplace), walletAddrs, walletAddrs)

	switch status {
	case "active":
		query = query.Where("active = ?", true)
	case "inactive":
		query = query.Where("active = ?", false)
	}

	switch sort {
	case "created_desc":
		query = query.Order("created_at DESC")
	case "price_asc":
		query = query.Order("price_wat ASC")
	case "price_desc":
		query = query.Order("price_wat DESC")
	default:
		query = query.Order("created_at DESC")
	}

	if cursor != "" {
		query = query.Where("created_at < ?", cursor)
	}

	var listings []models.MarketplaceListing
	err = query.Limit(limit + 1).Find(&listings).Error
	if err != nil {
		return nil, nil, xerrors.Wrap(xerrors.ServerErr, "failed_to_list_my_listings", err)
	}

	var nextCursor *string
	if len(listings) > limit {
		nextCursorVal := listings[limit].CreatedAt.Format(time.RFC3339Nano)
		nextCursor = &nextCursorVal
		listings = listings[:limit]
	}

	return listings, nextCursor, nil
}
