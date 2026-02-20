package evm

import (
	"context"
	"errors"
	"math/big"
	"time"

	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

var (
	complianceRegistryABIParsed = mustParseABI(complianceRegistryABI)
	oracleABIParsed             = mustParseABI(oracleABI)
	erc721ABIParsed             = mustParseABI(erc721ABI)
	erc20ABIParsed              = mustParseABI(erc20ABI)
)

func (c *Client) callContract(ctx context.Context, msg ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return c.rpc.CallContract(ctx, msg, blockNumber)
}

func (c *Client) CallIsAllowed(ctx context.Context, account common.Address) (bool, error) {
	data, err := complianceRegistryABIParsed.Pack("isAllowed", account)
	if err != nil {
		return false, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack isAllowed call", err)
	}

	msg := ethereum.CallMsg{
		To:   &c.Contracts.ComplianceRegistry,
		Data: data,
	}

	out, err := c.callContract(ctx, msg, nil)
	if err != nil {
		return false, xerrors.Wrap(xerrors.ServerErr, "Failed to call isAllowed", err)
	}

	decoded, err := complianceRegistryABIParsed.Unpack("isAllowed", out)
	if err != nil {
		return false, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack isAllowed result", err)
	}
	if len(decoded) != 1 {
		return false, errors.New("unexpected isAllowed() decode length")
	}
	return decoded[0].(bool), nil
}

func (c *Client) CallOwnerOf(ctx context.Context, tokenId *big.Int) (common.Address, error) {
	data, err := erc721ABIParsed.Pack("ownerOf", tokenId)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack ownerOf call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.MiniatureNFT,
		Data: data,
	}, nil)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.ServerErr, "Failed to call ownerOf", err)
	}
	out, err := erc721ABIParsed.Unpack("ownerOf", res)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack ownerOf result", err)
	}
	return out[0].(common.Address), nil
}

func (c *Client) CallTokenURI(ctx context.Context, tokenId *big.Int) (string, error) {
	data, err := erc721ABIParsed.Pack("tokenURI", tokenId)
	if err != nil {
		return "", xerrors.Wrap(xerrors.InvalidInput, "Failed to pack tokenURI call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.MiniatureNFT,
		Data: data,
	}, nil)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to call tokenURI", err)
	}
	out, err := erc721ABIParsed.Unpack("tokenURI", res)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to unpack tokenURI result", err)
	}
	return out[0].(string), nil
}

func (c *Client) LatestBlockNumber(ctx context.Context) (uint64, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return c.rpc.BlockNumber(ctx)
}

func (c *Client) SetWhitelisted(ctx context.Context, account common.Address, allowed bool) (string, error) {
	if c.privateKey == nil {
		return "", xerrors.New(xerrors.ServerErr, "private key not configured")
	}

	data, err := complianceRegistryABIParsed.Pack("setWhitelisted", account, allowed)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to pack setWhitelisted call", err)
	}

	txHash, err := c.sendTransaction(ctx, c.Contracts.ComplianceRegistry, data)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to send setWhitelisted transaction", err)
	}

	return txHash, nil
}

func (c *Client) SetBlacklisted(ctx context.Context, account common.Address, allowed bool) (string, error) {
	if c.privateKey == nil {
		return "", xerrors.New(xerrors.ServerErr, "private key not configured")
	}

	data, err := complianceRegistryABIParsed.Pack("setBlacklisted", account, allowed)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to pack setBlacklisted call", err)
	}

	txHash, err := c.sendTransaction(ctx, c.Contracts.ComplianceRegistry, data)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to send setBlacklisted transaction", err)
	}

	return txHash, nil
}

func (c *Client) MintMiniatureNFT(ctx context.Context, to common.Address, tokenURI string) (string, error) {
	if c.privateKey == nil {
		return "", xerrors.New(xerrors.ServerErr, "private key not configured")
	}

	data, err := erc721ABIParsed.Pack("mint", to, tokenURI)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to pack mint call", err)
	}

	txHash, err := c.sendTransaction(ctx, c.Contracts.MiniatureNFT, data)
	if err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "Failed to send mint transaction", err)
	}

	return txHash, nil
}

func (c *Client) CallERC721OwnerOf(ctx context.Context, tokenId *big.Int) (common.Address, error) {
	data, err := erc721ABIParsed.Pack("ownerOf", tokenId)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack ownerOf call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.MiniatureNFT,
		Data: data,
	}, nil)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.ServerErr, "Failed to call ownerOf", err)
	}
	out, err := erc721ABIParsed.Unpack("ownerOf", res)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack ownerOf result", err)
	}
	return out[0].(common.Address), nil
}

func (c *Client) CallERC721IsApprovedForAll(ctx context.Context, owner common.Address) (bool, error) {
	data, err := erc721ABIParsed.Pack("isApprovedForAll", owner, c.Contracts.Marketplace)
	if err != nil {
		return false, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack isApprovedForAll call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.MiniatureNFT,
		Data: data,
	}, nil)
	if err != nil {
		return false, xerrors.Wrap(xerrors.ServerErr, "Failed to call isApprovedForAll", err)
	}
	out, err := erc721ABIParsed.Unpack("isApprovedForAll", res)
	if err != nil {
		return false, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack isApprovedForAll result", err)
	}
	return out[0].(bool), nil
}

func (c *Client) CallERC721GetApproved(ctx context.Context, tokenId *big.Int) (common.Address, error) {
	data, err := erc721ABIParsed.Pack("getApproved", tokenId)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack getApproved call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.MiniatureNFT,
		Data: data,
	}, nil)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.ServerErr, "Failed to call getApproved", err)
	}
	out, err := erc721ABIParsed.Unpack("getApproved", res)
	if err != nil {
		return common.Address{}, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack getApproved result", err)
	}
	return out[0].(common.Address), nil
}

func (c *Client) EncodeERC721SetApprovalForAll(approved bool) ([]byte, error) {
	return erc721ABIParsed.Pack("setApprovalForAll", c.Contracts.Marketplace, approved)
}

func (c *Client) CallERC20Allowance(ctx context.Context, owner common.Address) (*big.Int, error) {
	data, err := erc20ABIParsed.Pack("allowance", owner, c.Contracts.Marketplace)
	if err != nil {
		return nil, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack allowance call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.WAT,
		Data: data,
	}, nil)
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "Failed to call allowance", err)
	}
	out, err := erc20ABIParsed.Unpack("allowance", res)
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack allowance result", err)
	}
	return out[0].(*big.Int), nil
}

func (c *Client) EncodeERC20Approve(spender common.Address, amount *big.Int) ([]byte, error) {
	return erc20ABIParsed.Pack("approve", spender, amount)
}

func (c *Client) CallERC20BalanceOf(ctx context.Context, owner common.Address) (*big.Int, error) {
	data, err := erc20ABIParsed.Pack("balanceOf", owner)
	if err != nil {
		return nil, xerrors.Wrap(xerrors.InvalidInput, "Failed to pack balanceOf call", err)
	}
	res, err := c.rpc.CallContract(ctx, ethereum.CallMsg{
		To:   &c.Contracts.WAT,
		Data: data,
	}, nil)
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "Failed to call balanceOf", err)
	}
	out, err := erc20ABIParsed.Unpack("balanceOf", res)
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "Failed to unpack balanceOf result", err)
	}
	return out[0].(*big.Int), nil
}
