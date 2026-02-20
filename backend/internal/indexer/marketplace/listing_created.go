package marketplace

import (
	"context"
	"math/big"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ethereum/go-ethereum/core/types"
)

func (mi *MarketplaceIndexer) handleListingCreated(ctx context.Context, lg types.Log) error {
	// topics: [sig, listingId, seller, nft]
	if len(lg.Topics) < 4 {
		return nil
	}
	listingID := evm.TopicUint256(lg.Topics[1]).String()
	seller := evm.TopicAddress(lg.Topics[2]).Hex()
	nft := evm.TopicAddress(lg.Topics[3]).Hex()

	// data: tokenId, priceWat (2x uint256)
	if len(lg.Data) < 64 {
		return nil
	}
	tokenID := new(big.Int).SetBytes(lg.Data[0:32]).String()
	priceWat := new(big.Int).SetBytes(lg.Data[32:64]).String()

	now := time.Now().UTC()

	evt := &models.MarketplaceEvent{
		ChainID:     mi.ChainID,
		TxHash:      lg.TxHash.Hex(),
		LogIndex:    lg.Index,
		BlockNumber: lg.BlockNumber,
		Marketplace: mi.Marketplace.Hex(),
		EventType:   evtListingCreated,
		ListingID:   &listingID,
		Seller:      &seller,
		NFT:         &nft,
		TokenID:     &tokenID,
		PriceWat:    &priceWat,
		CreatedAt:   now,
	}

	ins, err := mi.Repo.InsertMarketplaceEventDoNothing(ctx, evt)
	if err != nil {
		return err
	}
	if !ins.Inserted {
		return nil
	}

	listing := &models.MarketplaceListing{
		ChainID:      mi.ChainID,
		Marketplace:  mi.Marketplace.Hex(),
		ListingID:    listingID,
		Seller:       seller,
		NFT:          nft,
		TokenID:      tokenID,
		PriceWat:     priceWat,
		Active:       true,
		Buyer:        nil,
		CreatedBlock: lg.BlockNumber,
		UpdatedBlock: lg.BlockNumber,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return mi.Repo.UpsertMarketplaceListingCreated(ctx, listing)
}
