package router

import (
	"net/http"
	"os"
	"strings"

	"github.com/ChoKssa/war-asset/internal/api/middleware"
	"github.com/ChoKssa/war-asset/internal/api/utils"
	"github.com/ChoKssa/war-asset/internal/logging"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, HEAD, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Header("Access-Control-Max-Age", "86400")
		c.Header("Access-Control-Allow-Credentials", "true")

		if strings.ToUpper(c.Request.Method) == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	}
}

func setTrustedProxies(router *gin.Engine) {
	ip, err := utils.GetGatewayIP()
	if err != nil {
		logging.LogSystemEvent(logging.LevelError, "Error retrieving host IP", "network", logging.Fields{
			"error": err.Error(),
		})
		logging.LogSystemEvent(logging.LevelFatal, "Unable to start server", "network", nil)
		return
	}

	logging.LogSystemEvent(logging.LevelInfo, "Retrieved host IP", "network", logging.Fields{
		"gateway_ip": ip,
	})

	router.SetTrustedProxies([]string{ip})
}

func setupRouter() *gin.Engine {
	env := os.Getenv("ENV")

	if env == "" {
		env = "local"
	} else if env != "local" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	if env == "local" {
		r.Use(gin.Logger())
		r.Use(gin.Recovery())
	} else {
		r.Use(middleware.Logger())
		r.Use(middleware.Recovery())
	}
	setTrustedProxies(r)
	r.Use(corsMiddleware())
	r.Use(middleware.JsonContentTypeMiddleware())

	// Handler for undefined routes (and OPTIONS preflight when no route matches)
	r.NoRoute(func(c *gin.Context) {
		if strings.ToUpper(c.Request.Method) == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		xerrors.RespondError(c, xerrors.New(xerrors.NotFound, "The requested resource was not found"))
	})
	return r
}
