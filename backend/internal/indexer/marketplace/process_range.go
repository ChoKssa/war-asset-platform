package marketplace

import (
	"context"

	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ChoKssa/war-asset/internal/logging"
)

func (mi *MarketplaceIndexer) ProcessRange(ctx context.Context, fromBlock, toBlock uint64) error {
	topics := evm.MarketplaceEventTopics()

	logs, err := mi.EVM.FilterMarketplaceLogs(ctx, fromBlock, toBlock, topics)
	if err != nil {
		return err
	}
	logging.LogSystemEvent(logging.LevelDebug, "Processing blocks", "marketplace_indexer", logging.Fields{
		"from_block": fromBlock,
		"to_block":   toBlock,
		"num_logs":   len(logs),
	})
	for _, lg := range logs {
		if len(lg.Topics) == 0 {
			continue
		}
		switch lg.Topics[0] {
		case topics.ListingCreated:
			if err := mi.handleListingCreated(ctx, lg); err != nil {
				return err
			}
		case topics.ListingCancelled:
			if err := mi.handleListingCancelled(ctx, lg); err != nil {
				return err
			}
		case topics.Sale:
			if err := mi.handleSale(ctx, lg); err != nil {
				return err
			}
		case topics.MinListingValueUpdated:
			if err := mi.handleMinListingValueUpdated(ctx, lg); err != nil {
				return err
			}
		}
	}
	return nil
}
