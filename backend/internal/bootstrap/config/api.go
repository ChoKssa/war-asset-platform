package config

import (
	"github.com/ChoKssa/war-asset/internal/bootstrap"
	"github.com/ethereum/go-ethereum/common"
)

type APIConfig struct {
	Env         string
	DatabaseURL string

	APIPort    string
	HTTPSecret string
	JWTIssuer  string
	OTPSecret  string

	MailgunAPIKey string
	MailgunDomain string
	MailgunFrom   string

	PinataAPIKey  string
	PinataSecret  string
	PinataJWT     string
	PinataGateway string

	RpcURL             string
	BackendPrivateKey  string
	DeployerAddress    common.Address // optional, for debug/chain handler
	ComplianceRegistry common.Address
	Oracle             common.Address
	WAT                common.Address
	USDC               common.Address
	MiniatureNFT       common.Address
	Marketplace        common.Address
}

func LoadAPIConfig() (APIConfig, error) {
	var c APIConfig

	c.Env = bootstrap.OptionalEnv("ENV", "dev")
	c.DatabaseURL = bootstrap.MustEnv("DATABASE_URL")

	c.APIPort = bootstrap.OptionalEnv("API_PORT", "8080")
	c.HTTPSecret = bootstrap.MustEnv("HTTP_SECRET")
	c.JWTIssuer = bootstrap.OptionalEnv("JWT_ISSUER", "war-asset-api")
	c.OTPSecret = bootstrap.MustEnv("OTP_SECRET")

	c.MailgunAPIKey = bootstrap.MustEnv("MAILGUN_API_KEY")
	c.MailgunDomain = bootstrap.MustEnv("MAILGUN_DOMAIN")
	c.MailgunFrom = bootstrap.MustEnv("MAILGUN_FROM")

	c.PinataAPIKey = bootstrap.MustEnv("PINATA_API_KEY")
	c.PinataSecret = bootstrap.MustEnv("PINATA_API_SECRET")
	c.PinataJWT = bootstrap.MustEnv("PINATA_JWT")
	c.PinataGateway = bootstrap.MustEnv("PINATA_GATEWAY_BASE")

	c.RpcURL = bootstrap.MustEnv("RPC_URL")
	c.BackendPrivateKey = bootstrap.MustEnv("BACKEND_PRIVATE_KEY")
	c.DeployerAddress = bootstrap.OptionalAddr("DEPLOYER_ADDRESS")
	c.ComplianceRegistry = bootstrap.MustAddr("COMPLIANCE_REGISTRY")
	c.Oracle = bootstrap.MustAddr("ORACLE")
	c.WAT = bootstrap.MustAddr("WAT")
	c.USDC = bootstrap.MustAddr("USDC")
	c.MiniatureNFT = bootstrap.MustAddr("MINIATURE_NFT")
	c.Marketplace = bootstrap.MustAddr("MARKETPLACE")
	return c, nil
}
