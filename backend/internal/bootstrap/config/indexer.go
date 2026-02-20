package config

import (
	"errors"
	"strconv"
	"time"

	"github.com/ChoKssa/war-asset/internal/bootstrap"
	"github.com/ethereum/go-ethereum/common"
)

type IndexerConfig struct {
	Env         string
	DatabaseURL string

	ChainID uint64

	PollEvery     time.Duration
	Confirmations uint64

	RpcURL             string
	DeployerAddress    common.Address // optional, for log/debug
	ComplianceRegistry common.Address
	Oracle             common.Address
	WAT                common.Address
	USDC               common.Address
	MiniatureNFT       common.Address
	Marketplace        common.Address
}

func LoadIndexerConfig() (IndexerConfig, error) {
	var c IndexerConfig
	c.Env = bootstrap.OptionalEnv("ENV", "dev")
	c.DatabaseURL = bootstrap.MustEnv("DATABASE_URL")

	chainIDStr := bootstrap.OptionalEnv("CHAIN_ID", "84532")
	chainID, err := strconv.ParseUint(chainIDStr, 10, 64)
	if err != nil {
		return c, errors.New("invalid CHAIN_ID")
	}
	c.ChainID = chainID

	pollStr := bootstrap.OptionalEnv("POLL_EVERY_SECONDS", "10")
	pollSec, err := strconv.ParseInt(pollStr, 10, 64)
	if err != nil || pollSec <= 0 {
		return c, errors.New("invalid POLL_EVERY_SECONDS")
	}
	c.PollEvery = time.Duration(pollSec) * time.Second

	confirmationsStr := bootstrap.OptionalEnv("CONFIRMATIONS", "5")
	confirmations, err := strconv.ParseUint(confirmationsStr, 10, 64)
	if err != nil {
		return c, errors.New("invalid CONFIRMATIONS")
	}
	c.Confirmations = confirmations

	c.RpcURL = bootstrap.MustEnv("RPC_URL")
	c.DeployerAddress = bootstrap.OptionalAddr("DEPLOYER_ADDRESS")
	c.ComplianceRegistry = bootstrap.MustAddr("COMPLIANCE_REGISTRY")
	c.Oracle = bootstrap.MustAddr("ORACLE")
	c.WAT = bootstrap.MustAddr("WAT")
	c.USDC = bootstrap.MustAddr("USDC")
	c.MiniatureNFT = bootstrap.MustAddr("MINIATURE_NFT")
	c.Marketplace = bootstrap.MustAddr("MARKETPLACE")

	return c, nil
}
