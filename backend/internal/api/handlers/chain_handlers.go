package handlers

import (
	"net/http"

	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
)

func DebugChainHandler(svc *services.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		chainID, err := svc.Evm.ChainID(ctx)
		if err != nil {
			xerrors.RespondError(c, err)
			return
		}

		latest, err := svc.Evm.LatestBlockNumber(ctx)
		if err != nil {
			xerrors.RespondError(c, err)
			return
		}

		var deployerAllowed bool
		if svc.DeployerAddress != (common.Address{}) {
			var err error
			deployerAllowed, err = svc.Evm.CallIsAllowed(ctx, svc.DeployerAddress)
			if err != nil {
				xerrors.RespondError(c, err)
				return
			}
		}

		pool, poolErr := svc.Evm.CallOraclePool(ctx)
		token0, token0Err := svc.Evm.CallOracleToken0(ctx)
		token1, token1Err := svc.Evm.CallOracleToken1(ctx)
		twapWindow, twapErr := svc.Evm.CallOracleTwapWindow(ctx)

		price, priceErr := svc.Evm.CallWatPriceUsdcE6(ctx)

		c.Header("Content-Type", "application/json")
		resp := gin.H{
			"chain_id":         chainID.String(),
			"latest_block":     latest,
			"deployer_allowed": deployerAllowed,
		}

		if poolErr != nil {
			resp["oracle_pool_error"] = poolErr.Error()
		} else {
			resp["oracle_pool"] = pool.Hex()
		}

		if token0Err != nil {
			resp["oracle_token0_error"] = token0Err.Error()
		} else {
			resp["oracle_token0"] = token0.Hex()
		}

		if token1Err != nil {
			resp["oracle_token1_error"] = token1Err.Error()
		} else {
			resp["oracle_token1"] = token1.Hex()
		}

		if twapErr != nil {
			resp["oracle_twap_window_error"] = twapErr.Error()
		} else {
			resp["oracle_twap_window"] = twapWindow
		}

		if priceErr != nil {
			resp["wat_price_error"] = priceErr.Error()
		} else {
			resp["wat_price_usdc_e6"] = price.String()
		}

		c.JSON(http.StatusOK, resp)
	}
}

func GetChainHandler(svc *services.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		chainID, err := svc.Evm.ChainID(ctx)
		if err != nil {
			xerrors.RespondError(c, err)
			return
		}
		latestBlock, err := svc.Evm.LatestBlockNumber(ctx)
		if err != nil {
			xerrors.RespondError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"chain_id":     chainID.String(),
			"latest_block": latestBlock,
			"contracts": gin.H{
				"compliance_registry": svc.Evm.Contracts.ComplianceRegistry.Hex(),
				"miniature_nft":       svc.Evm.Contracts.MiniatureNFT.Hex(),
				"wat":                 svc.Evm.Contracts.WAT.Hex(),
				"marketplace":         svc.Evm.Contracts.Marketplace.Hex(),
				"usdc":                svc.Evm.Contracts.USDC.Hex(),
				"oracle":              svc.Evm.Contracts.Oracle.Hex(),
			},
		})
	}
}
