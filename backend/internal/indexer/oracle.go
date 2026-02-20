package indexer

import (
	"context"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ChoKssa/war-asset/internal/logging"
	"github.com/ethereum/go-ethereum/common"
)

type OracleIndexer struct {
	ChainID uint64
	EVM     *evm.Client
	Repo    *repository.Repository

	Oracle common.Address
	WAT    common.Address
	USDC   common.Address
}

func (oi *OracleIndexer) ProcessBlock(ctx context.Context, blockNumber uint64, blockTime time.Time) error {
	snap, err := oi.EVM.ReadOracleSnapshotAtBlock(ctx, oi.Oracle, oi.WAT, oi.USDC, blockNumber)
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	row := &models.OracleSnapshot{
		ChainID:     oi.ChainID,
		BlockNumber: blockNumber,
		BlockTime:   blockTime,

		Oracle:         oi.Oracle.Hex(),
		Pool:           snap.Pool.Hex(),
		Token0:         snap.Token0.Hex(),
		Token1:         snap.Token1.Hex(),
		TwapWindow:     snap.TwapWindow,
		WatPriceUsdcE6: snap.WatPriceUsdcE6.String(),

		CreatedAt: now,
	}

	ins, err := oi.Repo.InsertOracleSnapshotDoNothing(ctx, row)
	if err != nil {
		return err
	}

	logging.LogSystemEvent(logging.LevelDebug, "Inserted oracle snapshot", "oracle_indexer", logging.Fields{
		"block_number":      blockNumber,
		"block_time":        blockTime.UTC().Format(time.RFC3339),
		"pool":              row.Pool,
		"wat_price_usdc_e6": row.WatPriceUsdcE6,
		"inserted":          ins,
	})
	return nil
}
