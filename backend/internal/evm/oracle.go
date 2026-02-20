package evm

import (
	"context"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func (c *Client) CallOraclePoolAt(ctx context.Context, oracle common.Address, blockNumber *big.Int) (common.Address, error) {
	data, err := oracleABIParsed.Pack("pool")
	if err != nil {
		return common.Address{}, err
	}

	msg := ethereum.CallMsg{To: &oracle, Data: data}
	out, err := c.callContract(ctx, msg, blockNumber)
	if err != nil {
		return common.Address{}, err
	}

	decoded, err := oracleABIParsed.Unpack("pool", out)
	if err != nil {
		return common.Address{}, err
	}
	if len(decoded) != 1 {
		return common.Address{}, errors.New("unexpected pool() decode length")
	}
	return decoded[0].(common.Address), nil
}

func (c *Client) CallOracleToken0At(ctx context.Context, oracle common.Address, blockNumber *big.Int) (common.Address, error) {
	data, err := oracleABIParsed.Pack("token0")
	if err != nil {
		return common.Address{}, err
	}

	msg := ethereum.CallMsg{To: &oracle, Data: data}
	out, err := c.callContract(ctx, msg, blockNumber)
	if err != nil {
		return common.Address{}, err
	}

	decoded, err := oracleABIParsed.Unpack("token0", out)
	if err != nil {
		return common.Address{}, err
	}
	if len(decoded) != 1 {
		return common.Address{}, errors.New("unexpected token0() decode length")
	}
	return decoded[0].(common.Address), nil
}

func (c *Client) CallOracleToken1At(ctx context.Context, oracle common.Address, blockNumber *big.Int) (common.Address, error) {
	data, err := oracleABIParsed.Pack("token1")
	if err != nil {
		return common.Address{}, err
	}

	msg := ethereum.CallMsg{To: &oracle, Data: data}
	out, err := c.callContract(ctx, msg, blockNumber)
	if err != nil {
		return common.Address{}, err
	}

	decoded, err := oracleABIParsed.Unpack("token1", out)
	if err != nil {
		return common.Address{}, err
	}
	if len(decoded) != 1 {
		return common.Address{}, errors.New("unexpected token1() decode length")
	}
	return decoded[0].(common.Address), nil
}

func (c *Client) CallOracleTwapWindowAt(ctx context.Context, oracle common.Address, blockNumber *big.Int) (uint32, error) {
	data, err := oracleABIParsed.Pack("twapWindow")
	if err != nil {
		return 0, err
	}

	msg := ethereum.CallMsg{To: &oracle, Data: data}
	out, err := c.callContract(ctx, msg, blockNumber)
	if err != nil {
		return 0, err
	}

	decoded, err := oracleABIParsed.Unpack("twapWindow", out)
	if err != nil {
		return 0, err
	}
	if len(decoded) != 1 {
		return 0, errors.New("unexpected twapWindow() decode length")
	}

	// ABI decode -> uint32 peut revenir en uint32 directement ou uint256 selon impl/ABI.
	switch v := decoded[0].(type) {
	case uint32:
		return v, nil
	case *big.Int:
		return uint32(v.Uint64()), nil
	case uint64:
		return uint32(v), nil
	default:
		return 0, errors.New("unexpected twapWindow() type")
	}
}

func (c *Client) CallWatPriceUsdcE6At(ctx context.Context, oracle common.Address, wat common.Address, usdc common.Address, blockNumber *big.Int) (*big.Int, error) {
	data, err := oracleABIParsed.Pack("watPriceUsdcE6", wat, usdc)
	if err != nil {
		return nil, err
	}

	msg := ethereum.CallMsg{To: &oracle, Data: data}
	out, err := c.callContract(ctx, msg, blockNumber)
	if err != nil {
		return nil, err
	}

	decoded, err := oracleABIParsed.Unpack("watPriceUsdcE6", out)
	if err != nil {
		return nil, err
	}
	if len(decoded) != 1 {
		return nil, errors.New("unexpected watPriceUsdcE6() decode length")
	}

	return decoded[0].(*big.Int), nil
}

func (c *Client) CallOraclePool(ctx context.Context) (common.Address, error) {
	return c.CallOraclePoolAt(ctx, c.Contracts.Oracle, nil)
}

func (c *Client) CallOracleToken0(ctx context.Context) (common.Address, error) {
	return c.CallOracleToken0At(ctx, c.Contracts.Oracle, nil)
}

func (c *Client) CallOracleToken1(ctx context.Context) (common.Address, error) {
	return c.CallOracleToken1At(ctx, c.Contracts.Oracle, nil)
}

func (c *Client) CallOracleTwapWindow(ctx context.Context) (uint32, error) {
	return c.CallOracleTwapWindowAt(ctx, c.Contracts.Oracle, nil)
}

func (c *Client) CallWatPriceUsdcE6(ctx context.Context) (*big.Int, error) {
	return c.CallWatPriceUsdcE6At(ctx, c.Contracts.Oracle, c.Contracts.WAT, c.Contracts.USDC, nil)
}
