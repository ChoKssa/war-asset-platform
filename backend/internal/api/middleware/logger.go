package middleware

import (
	"time"

	"github.com/ChoKssa/war-asset/internal/api/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		platform := utils.DetectPlatform(c.Request.UserAgent())

		requestID := c.GetHeader("X-Request-Id")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-Id", requestID)

		log.WithFields(log.Fields{
			"type":       "request",
			"request_id": requestID,
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"full_path":  c.FullPath(),
			"ip":         c.ClientIP(),
			"proxy_ip":   c.RemoteIP(),
			"user_agent": c.Request.UserAgent(),
			"platform":   platform,
			"host":       c.Request.Host,
		}).Info("START REQUEST")

		c.Next()

		fields := log.Fields{
			"type":       "request",
			"request_id": requestID,
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"full_path":  c.FullPath(),
			"ip":         c.ClientIP(),
			"proxy_ip":   c.RemoteIP(),
			"user_agent": c.Request.UserAgent(),
			"platform":   platform,
			"host":       c.Request.Host,
			"status":     c.Writer.Status(),
			"latency":    time.Since(startTime).Milliseconds(),
		}

		if uid, ok := c.Get("userId"); ok {
			fields["user_id"] = uid
		}
		log.WithFields(fields).Info("END REQUEST")
	}
}
