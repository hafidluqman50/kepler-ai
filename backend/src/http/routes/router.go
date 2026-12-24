package routes

import (
    "github.com/hafidluqman50/keplerai-backend/src/auth"
    authhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/auth"
    characterhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/character"
    chathandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/chat"
    cronhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/cron"
    llmprofilehandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/llmprofile"
    personahandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/persona"
    prompthandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/prompt"
    scripthandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/script"
    uploadhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/upload"
    websearchhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/websearch"
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, jwtConfig auth.Config) *gin.Engine {
    router := gin.New()
    router.Use(gin.Recovery())
    router.Use(middleware.Logger())
    router.Use(middleware.CORS())

    router.GET("/healthz", func(ginContext *gin.Context) {
        sqlDB, err := db.DB()
        if err != nil || sqlDB.PingContext(ginContext.Request.Context()) != nil {
            ginContext.JSON(503, gin.H{"status_code": 503, "message": "unhealthy", "data": nil})
            return
        }

        ginContext.JSON(200, gin.H{"status_code": 200, "message": "ok", "data": nil})
    })

    api := router.Group("/api/v1")

    api.POST("/auth/register", authhandler.Register)
    api.POST("/auth/login", authhandler.Login)

    api.GET("/cron/nudges", cronhandler.Nudges)

    public := api.Group("/public", middleware.OptionalUser(jwtConfig))
    public.GET("/characters", characterhandler.ListPublic)
    public.GET("/tags", characterhandler.Tags)
    public.GET("/characters/:id", characterhandler.Get)
    public.GET("/scripts", scripthandler.ListPublic)
    public.GET("/scripts/:id", scripthandler.Get)

    user := api.Group("", middleware.RequireUser(jwtConfig))
    user.GET("/me", authhandler.Me)

    user.GET("/characters/mine", characterhandler.Mine)
    user.POST("/characters", characterhandler.Create)
    user.PUT("/characters/:id", characterhandler.Update)
    user.DELETE("/characters/:id", characterhandler.Delete)

    user.POST("/uploads", uploadhandler.Image)

    user.GET("/scripts/mine", scripthandler.Mine)
    user.POST("/scripts", scripthandler.Create)
    user.PUT("/scripts/:id", scripthandler.Update)
    user.DELETE("/scripts/:id", scripthandler.Delete)
    user.POST("/scripts/run", scripthandler.Run)

    user.GET("/personas", personahandler.List)
    user.POST("/personas", personahandler.Create)
    user.PUT("/personas/:id", personahandler.Update)
    user.DELETE("/personas/:id", personahandler.Delete)
    user.GET("/settings/web-search", websearchhandler.Status)
    user.PUT("/settings/web-search", websearchhandler.Save)
    user.DELETE("/settings/web-search", websearchhandler.Remove)
    user.POST("/settings/web-search/test", websearchhandler.Test)
    user.GET("/prompts", prompthandler.List)
    user.POST("/prompts", prompthandler.Create)
    user.PUT("/prompts/active", prompthandler.SetActive)
    user.PUT("/prompts/:id", prompthandler.Update)
    user.DELETE("/prompts/:id", prompthandler.Delete)

    user.GET("/llm-profiles", llmprofilehandler.List)
    user.POST("/llm-profiles", llmprofilehandler.Create)
    user.PUT("/llm-profiles/:id", llmprofilehandler.Update)
    user.DELETE("/llm-profiles/:id", llmprofilehandler.Delete)
    user.POST("/llm-profiles/:id/activate", llmprofilehandler.Activate)
    user.GET("/llm-profiles/:id/balance", llmprofilehandler.Balance)
    user.POST("/llm-profiles/test", llmprofilehandler.Test)
    user.POST("/llm-profiles/models", llmprofilehandler.Models)

    user.GET("/chats", chathandler.List)
    user.GET("/chats/characters", chathandler.Characters)
    user.POST("/chats", chathandler.Start)
    user.GET("/chats/:id", chathandler.Get)
    user.DELETE("/chats/:id", chathandler.Delete)
    user.PATCH("/chats/:id/settings", chathandler.UpdateSettings)
    user.PUT("/chats/:id/memory", chathandler.SaveMemory)
    user.POST("/chats/:id/memory/compact", chathandler.CompactMemory)
    user.GET("/chats/:id/prompt-preview", chathandler.Preview)
    user.POST("/chats/:id/messages", chathandler.SendMessage)
    user.POST("/chats/:id/regenerate", chathandler.Regenerate)
    user.POST("/chats/:id/continue", chathandler.Continue)
    user.POST("/chats/:id/stop", chathandler.Stop)
    user.POST("/chats/:id/scene", chathandler.RefreshScene)
    user.DELETE("/chats/:id/off-screen", chathandler.ClearOffScreen)
    user.POST("/chats/:id/fork", chathandler.Fork)
    user.PATCH("/chats/:id/messages/:mid", chathandler.EditMessage)
    user.DELETE("/chats/:id/messages/:mid", chathandler.DeleteMessage)
    user.PUT("/chats/:id/messages/:mid/swipe", chathandler.SelectSwipe)

    return router
}
