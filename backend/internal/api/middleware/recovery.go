package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				requestID, _ := c.Get("request_id")
				userID, _ := c.Get("userId")

				log.WithFields(log.Fields{
					"type":       "panic",
					"request_id": requestID,
					"user_id":    userID,
					"method":     c.Request.Method,
					"path":       c.Request.URL.Path,
					"full_path":  c.FullPath(),
					"ip":         c.ClientIP(),
					"proxy_ip":   c.Request.RemoteAddr,
					"user_agent": c.Request.UserAgent(),
					"status":     http.StatusInternalServerError,
					"error":      fmt.Sprintf("%v", err),
					"stacktrace": string(debug.Stack()),
				}).Error("PANIC RECOVERED")

				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Internal Server Error",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}
