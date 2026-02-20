package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/api/middleware"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerMarketplaceRoutes(r *gin.RouterGroup, svc *services.Services) {
	marketplaceHandler := handlers.NewMarketplaceHandlers(svc)
	jwtMiddleware := middleware.JWTVerifier{
		Secret: []byte(svc.Auth.JWTSecret),
		Issuer: svc.Auth.JWTIssuer,
	}

	marketplaceGrp := r.Group("/marketplace")
	marketplaceGrp.Use(jwtMiddleware.JWTMiddleware())
	{
		marketplaceGrp.POST("/listing", marketplaceHandler.CreateListing)
		marketplaceGrp.POST("/listing/", marketplaceHandler.CreateListing)
		marketplaceGrp.DELETE("/listing", marketplaceHandler.CancelListing)
		marketplaceGrp.GET("/listing", marketplaceHandler.GetListings)
		marketplaceGrp.GET("/listing/:listing_id", marketplaceHandler.GetListing)
		marketplaceGrp.POST("/listing/buy", marketplaceHandler.BuyListing)
	}
}
