package middleware

import (
    "github.com/hafidluqman50/keplerai-backend/src/auth"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "strings"

    "github.com/gin-gonic/gin"
)

const userKey = "user_id"

func bearer(ginContext *gin.Context) string {
    parts := strings.SplitN(ginContext.GetHeader("Authorization"), " ", 2)
    if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
        return ""
    }

    return parts[1]
}

func RequireUser(config auth.Config) gin.HandlerFunc {
    return func(ginContext *gin.Context) {
        token := bearer(ginContext)
        if token == "" {
            response.Unauthorized(ginContext, "missing or invalid authorization header")
            return
        }

        claims, err := auth.ParseAccessToken(config, token)
        if err != nil {
            response.Unauthorized(ginContext, "invalid or expired token")
            return
        }

        ginContext.Set(userKey, claims.UserID)
        ginContext.Next()
    }
}

func OptionalUser(config auth.Config) gin.HandlerFunc {
    return func(ginContext *gin.Context) {
        if token := bearer(ginContext); token != "" {
            if claims, err := auth.ParseAccessToken(config, token); err == nil {
                ginContext.Set(userKey, claims.UserID)
            }
        }

        ginContext.Next()
    }
}

func UserID(ginContext *gin.Context) int64 {
    if value, ok := ginContext.Get(userKey); ok {
        if id, ok := value.(int64); ok {
            return id
        }
    }

    return 0
}
