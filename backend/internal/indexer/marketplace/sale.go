package marketplace

import (
	"context"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ethereum/go-ethereum/core/types"
)

func (mi *MarketplaceIndexer) handleSale(ctx context.Context, lg types.Log) error {
	if len(lg.Topics) < 3 {
		return nil
	}
	listingIDBI := evm.TopicUint256(lg.Topics[1])
	listingID := listingIDBI.String()
	buyer := evm.TopicAddress(lg.Topics[2]).Hex()

	now := time.Now().UTC()
	marketplaceHex := mi.Marketplace.Hex()

	evt := &models.MarketplaceEvent{
		ChainID:     mi.ChainID,
		TxHash:      lg.TxHash.Hex(),
		LogIndex:    lg.Index,
		BlockNumber: lg.BlockNumber,
		Marketplace: marketplaceHex,
		EventType:   evtSale,
		ListingID:   &listingID,
		Buyer:       &buyer,
		CreatedAt:   now,
	}

	ins, err := mi.Repo.InsertMarketplaceEventDoNothing(ctx, evt)
	if err != nil {
		return err
	}
	if !ins.Inserted {
		return nil
	}

	if err := mi.ensureListingExists(ctx, marketplaceHex, listingIDBI, lg.BlockNumber); err != nil {
		return err
	}

	return mi.Repo.SetMarketplaceListingInactive(ctx, mi.ChainID, marketplaceHex, listingID, lg.BlockNumber, &buyer)
}
