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

type TransferIndexer struct {
	ChainID     uint64
	EVM         *evm.Client
	Repo        *repository.Repository
	WAT         common.Address
	NFT         common.Address
	BatchBlocks uint64
}

func (ti *TransferIndexer) ProcessRange(ctx context.Context, fromBlock, toBlock uint64) error {
	contracts := []common.Address{ti.WAT, ti.NFT}
	logs, err := ti.EVM.FilterTransferLogs(ctx, fromBlock, toBlock, contracts)

	if err != nil {
		return err
	}
	logging.LogSystemEvent(logging.LevelInfo, "Processing blocks for transfers", "transfer_indexer", logging.Fields{
		"from_block": fromBlock,
		"to_block":   toBlock,
		"log_count":  len(logs),
	})

	// group logs by block to fetch timestamps
	blockTimes := map[uint64]time.Time{}

	for _, l := range logs {
		p, ok := evm.ParseTransferLog(l)
		if !ok {
			continue
		}

		bt, ok := blockTimes[p.BlockNumber]
		if !ok {
			// header time
			h, err := ti.EVM.HeaderByNumber(ctx, p.BlockNumber)
			if err != nil {
				return err
			}
			bt = time.Unix(int64(h.Time), 0).UTC()
			blockTimes[p.BlockNumber] = bt
		}

		standard := "erc20"
		var amountStr *string
		var tokenIDStr *string

		if p.Contract == ti.NFT {
			standard = "erc721"
			s := p.ValueOrID.String()
			tokenIDStr = &s
		} else {
			s := p.ValueOrID.String()
			amountStr = &s
		}

		tt := models.TokenTransfer{
			ChainID:     ti.ChainID,
			BlockNumber: p.BlockNumber,
			BlockTime:   bt,
			TxHash:      p.TxHash.Hex(),
			LogIndex:    p.LogIndex,
			Contract:    p.Contract.Hex(),
			Standard:    standard,
			From:        p.From.Hex(),
			To:          p.To.Hex(),
			CreatedAt:   time.Now().UTC(),
		}
		if amountStr != nil {
			tt.Amount = amountStr
		}
		if tokenIDStr != nil {
			tt.TokenID = tokenIDStr
		}

		if err := ti.Repo.UpsertTransfer(ctx, &tt); err != nil {
			return err
		}

		if standard == "erc20" {
			if err := ti.Repo.ApplyWatDelta(ctx, ti.ChainID, p.From, p.To, p.ValueOrID); err != nil {
				return err
			}
		} else {
			if err := ti.Repo.ApplyNftOwner(ctx, ti.ChainID, ti.NFT, p.ValueOrID, p.To); err != nil {
				return err
			}
		}
	}

	return nil
}
