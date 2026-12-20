package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/auth"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
)

const userKey = "user_id"

func bearer(c *gin.Context) string {
	parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

// RequireUser rejects requests without a valid access token.
func RequireUser(cfg auth.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearer(c)
		if token == "" {
			response.Unauthorized(c, "missing or invalid authorization header")
			return
		}
		claims, err := auth.ParseAccessToken(cfg, token)
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			return
		}
		c.Set(userKey, claims.UserID)
		c.Next()
	}
}

// OptionalUser reads the token when present, so public routes can tell the
// creator apart from other viewers. A bad token is treated as signed out.
func OptionalUser(cfg auth.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token := bearer(c); token != "" {
			if claims, err := auth.ParseAccessToken(cfg, token); err == nil {
				c.Set(userKey, claims.UserID)
			}
		}
		c.Next()
	}
}

// UserID returns the signed-in user's id, or 0 when signed out.
func UserID(c *gin.Context) int64 {
	if v, ok := c.Get(userKey); ok {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}
