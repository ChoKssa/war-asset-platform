package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/api/middleware"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerNFTRoutes(r *gin.RouterGroup, svc *services.Services) {
	nftHandler := handlers.NewNFTHandler(svc)
	jwtMiddleware := middleware.JWTVerifier{
		Secret: []byte(svc.Auth.JWTSecret),
		Issuer: svc.Auth.JWTIssuer,
	}

	nftGrp := r.Group("/nfts")
	nftGrp.Use(jwtMiddleware.JWTMiddleware())
	{
		nftGrp.GET("/", nftHandler.ListMyNFTs)
		nftGrp.GET("/metadata", nftHandler.GetNFTMetadata) // avant /:id pour éviter que "metadata" soit pris pour id
		nftGrp.GET("/:id", nftHandler.GetMyNFT)
	}
}
