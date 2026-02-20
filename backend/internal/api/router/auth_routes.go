package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(r *gin.RouterGroup, svc *services.Services) {
	authHandler := handlers.NewAuthHandlers(svc)

	authGrp := r.Group("/auth")
	{
		authGrp.POST("/otp/request", authHandler.RequestOTP)
		authGrp.POST("/otp/verify", authHandler.VerifyOTP)
	}
}
