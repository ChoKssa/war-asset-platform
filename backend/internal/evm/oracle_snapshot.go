package evm

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type OracleSnapshot struct {
	Pool           common.Address
	Token0         common.Address
	Token1         common.Address
	TwapWindow     uint32
	WatPriceUsdcE6 *big.Int
}

func (c *Client) ReadOracleSnapshotAtBlock(
	ctx context.Context,
	oracle common.Address,
	wat common.Address,
	usdc common.Address,
	blockNumber uint64,
) (OracleSnapshot, error) {
	bn := new(big.Int).SetUint64(blockNumber)

	pool, err := c.CallOraclePoolAt(ctx, oracle, bn)
	if err != nil {
		return OracleSnapshot{}, fmt.Errorf("call oracle pool at block %d: %w", blockNumber, err)
	}
	token0, err := c.CallOracleToken0At(ctx, oracle, bn)
	if err != nil {
		return OracleSnapshot{}, fmt.Errorf("call oracle token0 at block %d: %w", blockNumber, err)
	}
	token1, err := c.CallOracleToken1At(ctx, oracle, bn)
	if err != nil {
		return OracleSnapshot{}, fmt.Errorf("call oracle token1 at block %d: %w", blockNumber, err)
	}
	twap, err := c.CallOracleTwapWindowAt(ctx, oracle, bn)
	if err != nil {
		return OracleSnapshot{}, fmt.Errorf("call oracle twapWindow at block %d: %w", blockNumber, err)
	}
	price, err := c.CallWatPriceUsdcE6At(ctx, oracle, wat, usdc, bn)
	if err != nil {
		return OracleSnapshot{}, fmt.Errorf("call oracle watPriceUsdcE6 at block %d: %w", blockNumber, err)
	}

	return OracleSnapshot{
		Pool:           pool,
		Token0:         token0,
		Token1:         token1,
		TwapWindow:     twap,
		WatPriceUsdcE6: price,
	}, nil
}
