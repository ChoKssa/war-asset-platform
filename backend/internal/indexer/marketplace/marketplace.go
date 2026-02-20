package marketplace

import (
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ethereum/go-ethereum/common"
)

type MarketplaceIndexer struct {
	ChainID     uint64
	EVM         *evm.Client
	Repo        *repository.Repository
	Marketplace common.Address
}

const (
	evtListingCreated         = "listing_created"
	evtListingCancelled       = "listing_cancelled"
	evtSale                   = "sale"
	evtMinListingValueUpdated = "min_listing_value_updated"
)
