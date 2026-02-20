package marketplace

import (
	"context"
	"math/big"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ethereum/go-ethereum/core/types"
)

func (mi *MarketplaceIndexer) handleMinListingValueUpdated(ctx context.Context, lg types.Log) error {
	// data: uint256 minValue
	if len(lg.Data) < 32 {
		return nil
	}
	minVal := new(big.Int).SetBytes(lg.Data[0:32]).String()
	now := time.Now().UTC()

	evt := &models.MarketplaceEvent{
		ChainID:               mi.ChainID,
		TxHash:                lg.TxHash.Hex(),
		LogIndex:              lg.Index,
		BlockNumber:           lg.BlockNumber,
		Marketplace:           mi.Marketplace.Hex(),
		EventType:             evtMinListingValueUpdated,
		MinListingValueUsdcE6: &minVal,
		CreatedAt:             now,
	}

	_, err := mi.Repo.InsertMarketplaceEventDoNothing(ctx, evt)
	return err
}
