package evm

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Contracts struct {
	ComplianceRegistry common.Address
	Oracle             common.Address
	WAT                common.Address
	USDC               common.Address
	MiniatureNFT       common.Address
	Marketplace        common.Address
}

type Client struct {
	rpc         *ethclient.Client
	Contracts   Contracts
	timeout     time.Duration
	privateKey  *ecdsa.PrivateKey
	fromAddress common.Address
}

func New(rpcURL string, c Contracts) (*Client, error) {
	if rpcURL == "" {
		return nil, errors.New("RPC_URL is required")
	}
	rpc, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, err
	}
	return &Client{
		rpc:       rpc,
		Contracts: c,
		timeout:   10 * time.Second,
	}, nil
}

func (c *Client) SetPrivateKey(privateKeyHex string) error {
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return errors.New("invalid private key format")
	}
	c.privateKey = privateKey
	c.fromAddress = crypto.PubkeyToAddress(privateKey.PublicKey)
	return nil
}

func (c *Client) ChainID(ctx context.Context) (*big.Int, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.rpc.ChainID(ctx)
}

func (c *Client) sendTransaction(ctx context.Context, to common.Address, data []byte) (string, error) {
	if c.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Get nonce
	nonce, err := c.rpc.PendingNonceAt(ctx, c.fromAddress)
	if err != nil {
		return "", errors.New("failed to get nonce")
	}

	// Get gas price
	gasPrice, err := c.rpc.SuggestGasPrice(ctx)
	if err != nil {
		return "", errors.New("failed to get gas price")
	}

	// Estimate gas
	callMsg := ethereum.CallMsg{
		From:     c.fromAddress,
		To:       &to,
		GasPrice: gasPrice,
		Data:     data,
	}

	gas, err := c.rpc.EstimateGas(ctx, callMsg)
	if err != nil {
		return "", errors.New("failed to estimate gas")
	}

	// Create transaction
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		GasPrice: gasPrice,
		Gas:      gas,
		To:       &to,
		Data:     data,
	})

	// Sign transaction
	chainID, err := c.ChainID(ctx)
	if err != nil {
		return "", errors.New("failed to get chain id")
	}

	signer := types.NewEIP155Signer(chainID)
	signedTx, err := types.SignTx(tx, signer, c.privateKey)
	if err != nil {
		return "", errors.New("failed to sign transaction")
	}

	// Send transaction
	err = c.rpc.SendTransaction(ctx, signedTx)
	if err != nil {
		return "", errors.New("failed to send transaction")
	}

	return signedTx.Hash().Hex(), nil
}
