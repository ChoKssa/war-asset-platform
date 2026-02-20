package services

import (
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ethereum/go-ethereum/common"
)

type Services struct {
	Repo            *repository.Repository
	Evm             *evm.Client
	Auth            *AuthService
	Tokenisation    *TokenizationService
	DeployerAddress common.Address // optional, from config DEPLOYER_ADDRESS
}
