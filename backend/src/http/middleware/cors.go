package middleware

import (
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "strings"

    "github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
    allowed := map[string]bool{}
    raw := config.GetEnv("CORS_ALLOWED_ORIGINS")
    if raw == "" {
        raw = "http://localhost:3000"
    }

    for _, origin := range strings.Split(raw, ",") {
        if origin = strings.TrimSpace(origin); origin != "" {
            allowed[origin] = true
        }
    }

    return func(ginContext *gin.Context) {
        origin := ginContext.GetHeader("Origin")
        if allowed[origin] {
            headers := ginContext.Writer.Header()
            headers.Set("Access-Control-Allow-Origin", origin)
            headers.Set("Vary", "Origin")
            headers.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
            headers.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        }

        if ginContext.Request.Method == "OPTIONS" {
            ginContext.AbortWithStatus(204)
            return
        }

        ginContext.Next()
    }
}
