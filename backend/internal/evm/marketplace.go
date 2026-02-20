package evm

import (
	"context"
	"errors"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var marketplaceABIParsed = mustParseABI(marketplaceABI)

type MarketplaceTopics struct {
	ListingCreated         common.Hash
	ListingCancelled       common.Hash
	Sale                   common.Hash
	MinListingValueUpdated common.Hash
}

func MarketplaceEventTopics() MarketplaceTopics {
	return MarketplaceTopics{
		ListingCreated:         crypto.Keccak256Hash([]byte("ListingCreated(uint256,address,address,uint256,uint256)")),
		ListingCancelled:       crypto.Keccak256Hash([]byte("ListingCancelled(uint256)")),
		Sale:                   crypto.Keccak256Hash([]byte("Sale(uint256,address)")),
		MinListingValueUpdated: crypto.Keccak256Hash([]byte("MinListingValueUpdated(uint256)")),
	}
}

func (c *Client) FilterMarketplaceLogs(ctx context.Context, fromBlock, toBlock uint64, topics MarketplaceTopics) ([]types.Log, error) {
	q := ethereum.FilterQuery{
		FromBlock: big.NewInt(0).SetUint64(fromBlock),
		ToBlock:   big.NewInt(0).SetUint64(toBlock),
		Addresses: []common.Address{c.Contracts.Marketplace},
		Topics: [][]common.Hash{{
			topics.ListingCreated,
			topics.ListingCancelled,
			topics.Sale,
			topics.MinListingValueUpdated,
		}},
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	return c.rpc.FilterLogs(ctx, q)
}

type OnchainListing struct {
	Seller   common.Address
	NFT      common.Address
	TokenID  *big.Int
	PriceWat *big.Int
	Active   bool
}

func (c *Client) CallMarketplaceListing(ctx context.Context, listingID *big.Int) (OnchainListing, error) {
	data, err := marketplaceABIParsed.Pack("listings", listingID)
	if err != nil {
		return OnchainListing{}, err
	}

	msg := ethereum.CallMsg{
		To:   &c.Contracts.Marketplace,
		Data: data,
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	out, err := c.rpc.CallContract(ctx, msg, nil)
	if err != nil {
		return OnchainListing{}, err
	}

	decoded, err := marketplaceABIParsed.Unpack("listings", out)
	if err != nil {
		return OnchainListing{}, err
	}
	if len(decoded) != 5 {
		return OnchainListing{}, errors.New("unexpected listings() decode length")
	}

	return OnchainListing{
		Seller:   decoded[0].(common.Address),
		NFT:      decoded[1].(common.Address),
		TokenID:  decoded[2].(*big.Int),
		PriceWat: decoded[3].(*big.Int),
		Active:   decoded[4].(bool),
	}, nil
}

func (c *Client) EncodeMarketplaceCreateListing(tokenID, priceWat *big.Int) ([]byte, error) {
	return marketplaceABIParsed.Pack("createListing", tokenID, priceWat)
}
func (c *Client) EncodeMarketplaceCancelListing(listingID *big.Int) ([]byte, error) {
	return marketplaceABIParsed.Pack("cancelListing", listingID)
}
func (c *Client) EncodeMarketplaceBuy(listingID *big.Int) ([]byte, error) {
	return marketplaceABIParsed.Pack("buy", listingID)
}
