package evm

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

func (c *Client) HeaderByNumber(ctx context.Context, block uint64) (*types.Header, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return c.rpc.HeaderByNumber(ctx, new(big.Int).SetUint64(block))
}
