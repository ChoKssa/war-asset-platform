package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/api/middleware"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerAdminRoutes(r *gin.RouterGroup, svc *services.Services) {
	tokenHandler := handlers.NewTokenizationHandler(svc)
	walletHandler := handlers.NewWalletHandler(svc)
	jwtMiddleware := middleware.JWTVerifier{
		Secret: []byte(svc.Auth.JWTSecret),
		Issuer: svc.Auth.JWTIssuer,
	}

	tokenGrp := r.Group("/admin")
	tokenGrp.Use(jwtMiddleware.JWTMiddleware())
	tokenGrp.Use(middleware.OnlyAdminMiddleware())
	{
		tokenGrp.GET("/tokenizations", tokenHandler.AdminListTokenizations)
		tokenGrp.GET("/tokenizations/:id", tokenHandler.AdminGetTokenization)
		tokenGrp.POST("/tokenizations/:id/review", tokenHandler.AdminReviewTokenization)
		tokenGrp.POST("/wallets/blacklist", walletHandler.BlacklistWallet)
	}
}
