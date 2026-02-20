package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/api/middleware"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerUserRoutes(r *gin.RouterGroup, svc *services.Services) {
	authHandler := handlers.NewAuthHandlers(svc)
	walletHandler := handlers.NewWalletHandler(svc)
	marketplaceHandler := handlers.NewMarketplaceHandlers(svc)
	jwtMiddleware := middleware.JWTVerifier{
		Secret: []byte(svc.Auth.JWTSecret),
		Issuer: svc.Auth.JWTIssuer,
	}

	userGrp := r.Group("/me")
	userGrp.Use(jwtMiddleware.JWTMiddleware())
	{
		userGrp.GET("/", authHandler.AuthMe)
		userGrp.GET("/wallets", walletHandler.ListMyWallets)
		userGrp.POST("/wallets/challenge", walletHandler.CreateWalletChallenge)
		userGrp.POST("/wallets/verify", walletHandler.VerifyWallet)
		userGrp.DELETE("/wallets/:wallet_id", walletHandler.DeleteMyWallet)
		userGrp.GET("/marketplace/listings", marketplaceHandler.GetMyListings)
		userGrp.POST("/upload", handlers.UploadImages(svc))
	}
}
