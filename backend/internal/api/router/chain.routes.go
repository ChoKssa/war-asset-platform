package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerChainRoutes(r *gin.RouterGroup, svc *services.Services) {
	r.GET("/debug/chain", handlers.DebugChainHandler(svc))
	r.GET("/chain", handlers.GetChainHandler(svc))
}
