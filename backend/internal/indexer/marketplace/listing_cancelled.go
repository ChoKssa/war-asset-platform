package marketplace

import (
	"context"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ethereum/go-ethereum/core/types"
)

func (mi *MarketplaceIndexer) handleListingCancelled(ctx context.Context, lg types.Log) error {
	if len(lg.Topics) < 2 {
		return nil
	}
	listingIDBI := evm.TopicUint256(lg.Topics[1])
	listingID := listingIDBI.String()
	now := time.Now().UTC()

	marketplace := mi.Marketplace
	evt := &models.MarketplaceEvent{
		ChainID:     mi.ChainID,
		TxHash:      lg.TxHash.Hex(),
		LogIndex:    lg.Index,
		BlockNumber: lg.BlockNumber,
		Marketplace: marketplace.Hex(),
		EventType:   evtListingCancelled,
		ListingID:   &listingID,
		CreatedAt:   now,
	}

	ins, err := mi.Repo.InsertMarketplaceEventDoNothing(ctx, evt)
	if err != nil {
		return err
	}
	if !ins.Inserted {
		return nil
	}

	// Ensure listing exists; fallback on-chain if missing
	if err := mi.ensureListingExists(ctx, marketplace.Hex(), listingIDBI, lg.BlockNumber); err != nil {
		return err
	}

	return mi.Repo.SetMarketplaceListingInactive(ctx, mi.ChainID, marketplace.Hex(), listingID, lg.BlockNumber, nil)
}
