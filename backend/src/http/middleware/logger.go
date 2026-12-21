package middleware

import (
    "log/slog"
    "time"

    "github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
    return func(ginContext *gin.Context) {
        start := time.Now()
        ginContext.Next()
        slog.InfoContext(ginContext.Request.Context(), "http: request served", "method", ginContext.Request.Method, "path", ginContext.FullPath(), "status", ginContext.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
    }
}
