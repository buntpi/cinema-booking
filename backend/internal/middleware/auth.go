package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetHeader("X-Role")

		if role != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "admin only",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
