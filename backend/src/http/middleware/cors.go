package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/config"
)

// CORS allows the origins listed in CORS_ALLOWED_ORIGINS (comma-separated).
// Unset means http://localhost:3000 only, for local Next.js development.
func CORS() gin.HandlerFunc {
	allowed := map[string]bool{}
	raw := config.GetEnv("CORS_ALLOWED_ORIGINS")
	if raw == "" {
		raw = "http://localhost:3000"
	}
	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimSpace(o); o != "" {
			allowed[o] = true
		}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if allowed[origin] {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
