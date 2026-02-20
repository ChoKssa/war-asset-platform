package router

import (
	"net/http"

	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func New(svc *services.Services) *gin.Engine {
	r := setupRouter()

	// Health
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// Readiness
	r.GET("/ready", func(c *gin.Context) {
		if err := svc.Repo.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"ready": false})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ready": true})
	})

	api := r.Group("/api")
	{
		registerChainRoutes(api, svc)
		registerAuthRoutes(api, svc)
		registerUserRoutes(api, svc)
		registerTokenRoutes(api, svc)
		registerNFTRoutes(api, svc)
		registerMarketplaceRoutes(api, svc)
		registerAdminRoutes(api, svc)
	}

	// Fallback si un proxy enlève le préfixe /api (path reçu = /marketplace/...)
	registerMarketplaceRoutes(r.Group("/marketplace"), svc)

	return r
}
