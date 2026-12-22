package cronhandler

import (
    "crypto/subtle"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "log/slog"
    "time"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var (
    nudgeService *chat.ChatNudgeService
    cronSecret string
)

func Configure(configured *chat.ChatNudgeService, secret string) {
    nudgeService, cronSecret = configured, secret
}

func Nudges(ginContext *gin.Context) {
    sent := ginContext.GetHeader("Authorization")
    if cronSecret == "" || subtle.ConstantTimeCompare([]byte(sent), []byte("Bearer "+cronSecret)) != 1 {
        response.Unauthorized(ginContext, "cron: unauthorized")
        return
    }

    started := time.Now()
    ctx := ginContext.Request.Context()
    report, err := nudgeService.Send(ctx, started)
    if err != nil {
        response.FromError(ginContext, "cron: nudges", err)
        return
    }

    slog.InfoContext(ctx, "cron: nudges sent", "written", report.Written, "skipped", report.Skipped, "failed", report.Failed, "duration_ms", time.Since(started).Milliseconds())
    response.OK(ginContext, "ok", report)
}
