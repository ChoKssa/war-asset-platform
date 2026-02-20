package router

import (
	"github.com/ChoKssa/war-asset/internal/api/handlers"
	"github.com/ChoKssa/war-asset/internal/api/middleware"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/gin-gonic/gin"
)

func registerTokenRoutes(r *gin.RouterGroup, svc *services.Services) {
	tokenHandler := handlers.NewTokenizationHandler(svc)
	jwtMiddleware := middleware.JWTVerifier{
		Secret: []byte(svc.Auth.JWTSecret),
		Issuer: svc.Auth.JWTIssuer,
	}

	tokenGrp := r.Group("/tokenization")
	tokenGrp.Use(jwtMiddleware.JWTMiddleware())
	{
		tokenGrp.POST("/", tokenHandler.CreateTokenization)
		tokenGrp.GET("/", tokenHandler.ListMyTokenizations)
		tokenGrp.GET("/:id", tokenHandler.GetMyTokenization)
	}
}
