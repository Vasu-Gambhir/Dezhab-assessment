package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-blog/internal/apperror"
)

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			apperror.HandleError(c, apperror.NewUnauthorized("authentication required"))
			c.Abort()
			return
		}

		role := userRole.(string)
		for _, allowed := range roles {
			if role == allowed {
				c.Next()
				return
			}
		}

		apperror.HandleError(c, apperror.NewForbidden("insufficient permissions"))
		c.Abort()
	}
}
