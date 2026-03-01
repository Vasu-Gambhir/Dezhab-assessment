package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/yourusername/go-blog/internal/apperror"
)

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			apperror.HandleError(c, apperror.NewUnauthorized("missing authorization header"))
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			apperror.HandleError(c, apperror.NewUnauthorized("invalid authorization format"))
			c.Abort()
			return
		}

		token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, apperror.NewUnauthorized("unexpected signing method")
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			apperror.HandleError(c, apperror.NewUnauthorized("invalid or expired token"))
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			apperror.HandleError(c, apperror.NewUnauthorized("invalid token claims"))
			c.Abort()
			return
		}

		// Check token type — only allow access tokens
		tokenType, _ := claims["type"].(string)
		if tokenType != "access" {
			apperror.HandleError(c, apperror.NewUnauthorized("invalid token type"))
			c.Abort()
			return
		}

		userID, err := uuid.Parse(claims["sub"].(string))
		if err != nil {
			apperror.HandleError(c, apperror.NewUnauthorized("invalid user ID in token"))
			c.Abort()
			return
		}

		role, _ := claims["role"].(string)

		c.Set("userID", userID)
		c.Set("userRole", role)
		c.Next()
	}
}
