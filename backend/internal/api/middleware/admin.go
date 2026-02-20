package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OnlyAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		admin := c.GetBool("user_admin")
		if !admin {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "admin only",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
