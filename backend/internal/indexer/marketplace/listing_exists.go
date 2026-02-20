package marketplace

import (
	"context"
	"math/big"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
)

func (mi *MarketplaceIndexer) ensureListingExists(ctx context.Context, marketplaceHex string, listingID *big.Int, blockNumber uint64) error {
	// try DB first
	_, err := mi.Repo.GetMarketplaceListing(ctx, mi.ChainID, marketplaceHex, listingID.String())
	if err == nil {
		return nil
	}

	// fallback on-chain
	on, err := mi.EVM.CallMarketplaceListing(ctx, listingID)
	if err != nil {
		return nil // if call fails, just skip - we will have the event in DB and can fix listing later if needed
	}

	now := time.Now().UTC()
	l := &models.MarketplaceListing{
		ChainID:      mi.ChainID,
		Marketplace:  marketplaceHex,
		ListingID:    listingID.String(),
		Seller:       on.Seller.Hex(),
		NFT:          on.NFT.Hex(),
		TokenID:      on.TokenID.String(),
		PriceWat:     on.PriceWat.String(),
		Active:       on.Active,
		Buyer:        nil,
		CreatedBlock: blockNumber,
		UpdatedBlock: blockNumber,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return mi.Repo.UpsertMarketplaceListingCreated(ctx, l)
}
