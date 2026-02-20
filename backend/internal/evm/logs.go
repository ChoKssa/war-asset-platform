package evm

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	// Transfer(address indexed from, address indexed to, uint256 valueOrTokenId)
	transferTopic = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))
)

func (c *Client) FilterTransferLogs(ctx context.Context, fromBlock, toBlock uint64, contracts []common.Address) ([]types.Log, error) {
	q := ethereum.FilterQuery{
		FromBlock: big.NewInt(0).SetUint64(fromBlock),
		ToBlock:   big.NewInt(0).SetUint64(toBlock),
		Addresses: contracts,
		Topics:    [][]common.Hash{{transferTopic}},
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	return c.rpc.FilterLogs(ctx, q)
}
