package main

import (
	"context"
	"log"
	"strconv"
	"time"

	"github.com/ChoKssa/war-asset/internal/bootstrap"
	"github.com/ChoKssa/war-asset/internal/bootstrap/config"
	"github.com/ChoKssa/war-asset/internal/database"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ChoKssa/war-asset/internal/indexer"
	"github.com/ChoKssa/war-asset/internal/indexer/marketplace"
	"github.com/ethereum/go-ethereum/common"
)

func main() {
	cfg, err := config.LoadIndexerConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.NewConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	repo := repository.New(db)

	ec, err := evm.New(cfg.RpcURL, evm.Contracts{
		ComplianceRegistry: cfg.ComplianceRegistry,
		Oracle:             cfg.Oracle,
		WAT:                cfg.WAT,
		USDC:               cfg.USDC,
		MiniatureNFT:       cfg.MiniatureNFT,
		Marketplace:        cfg.Marketplace,
	})
	if err != nil {
		log.Fatalf("evm: %v", err)
	}

	// Create or load cursor (default: start at latest-confirmations on first run)
	ctx := context.Background()
	latest, err := ec.LatestBlockNumber(ctx)
	if err != nil {
		log.Fatalf("latest block: %v", err)
	}
	var defaultStart uint64
	if latest > cfg.Confirmations {
		defaultStart = latest - cfg.Confirmations
	}

	cursor, err := repo.GetOrCreateCursor("base_sepolia", cfg.ChainID, defaultStart)
	if err != nil {
		log.Fatalf("cursor: %v", err)
	}

	log.Printf("indexer started chain=%d confirmations=%d cursor_last_block=%d", cfg.ChainID, cfg.Confirmations, cursor.LastBlock)

	ticker := time.NewTicker(cfg.PollEvery)
	defer ticker.Stop()

	batchBlocks := uint64(2000)
	if v := bootstrap.OptionalEnv("INDEX_BATCH_BLOCKS", ""); v != "" {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil && n > 0 {
			batchBlocks = n
		}
	}

	transferIndexer := &indexer.TransferIndexer{
		ChainID:     cfg.ChainID,
		EVM:         ec,
		Repo:        repo,
		WAT:         cfg.WAT,
		NFT:         cfg.MiniatureNFT,
		BatchBlocks: batchBlocks,
	}

	marketplaceIndexer := &marketplace.MarketplaceIndexer{
		ChainID:     cfg.ChainID,
		EVM:         ec,
		Repo:        repo,
		Marketplace: cfg.Marketplace,
	}

	oracleIndexer := &indexer.OracleIndexer{
		ChainID: cfg.ChainID,
		EVM:     ec,
		Repo:    repo,
		Oracle:  cfg.Oracle,
		WAT:     cfg.WAT,
		USDC:    cfg.USDC,
	}

	for range ticker.C {
		latest, err := ec.LatestBlockNumber(ctx)
		if err != nil {
			log.Printf("warn: latest block: %v", err)
			continue
		}

		target := uint64(0)
		if latest > cfg.Confirmations {
			target = latest - cfg.Confirmations
		}

		var deployerAllowed bool
		if cfg.DeployerAddress != (common.Address{}) {
			deployerAllowed, _ = ec.CallIsAllowed(ctx, cfg.DeployerAddress)
		}
		if target <= cursor.LastBlock {
			log.Printf("tick latest=%d target=%d cursor=%d deployer_allowed=%v", latest, target, cursor.LastBlock, deployerAllowed)
			continue
		}

		from := cursor.LastBlock + 1
		for from <= target {
			to := min(from+batchBlocks-1, target)

			if err := transferIndexer.ProcessRange(ctx, from, to); err != nil {
				log.Printf("warn: process range from=%d to=%d: %v", from, to, err)
			}

			if err := marketplaceIndexer.ProcessRange(ctx, from, to); err != nil {
				log.Printf("warn: process range from=%d to=%d: %v", from, to, err)
			}

			// Oracle snapshot at the end of the processed batch (at block `to`).
			// Uses the block timestamp to store an accurate snapshot time.
			h, err := ec.HeaderByNumber(ctx, to)
			if err != nil {
				log.Printf("warn: header by number block=%d: %v", to, err)
				break
			}
			bt := time.Unix(int64(h.Time), 0).UTC()

			if err := oracleIndexer.ProcessBlock(ctx, to, bt); err != nil {
				log.Printf("warn: oracle snapshot block=%d: %v", to, err)
			}

			if err := repo.UpdateCursorIfGreater(cursor.ID, to); err != nil {
				log.Printf("warn: cursor update: %v", err)
				break
			}
			cursor.LastBlock = to

			log.Printf("indexed from=%d to=%d (cursor=%d, target=%d)", from, to, cursor.LastBlock, target)
			from = to + 1
		}

		log.Printf("tick latest=%d target=%d cursor=%d deployer_allowed=%v", latest, target, cursor.LastBlock, deployerAllowed)
	}
}
