package app

import (
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/auth"
    "github.com/hafidluqman50/keplerai-backend/src/config"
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
    "github.com/hafidluqman50/keplerai-backend/src/http/routes"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    "github.com/hafidluqman50/keplerai-backend/src/service"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func buildHandler() (*gin.Engine, func(), error) {
    if err := godotenv.Load(); err != nil {
        slog.Info("app: no .env file, using environment variables")
    }

    databaseURL, err := config.RequireEnv("DATABASE_URL")
    if err != nil {
        return nil, nil, err
    }

    jwtSecret, err := config.RequireEnv("JWT_SECRET")
    if err != nil {
        return nil, nil, err
    }

    db, err := config.NewDatabase(databaseURL)
    if err != nil {
        return nil, nil, fmt.Errorf("database: %w", err)
    }

    cleanup := func() {
        if sqlDB, err := db.DB(); err == nil {
            sqlDB.Close()
        }
    }

    jwtConfig := auth.Config{
        Issuer: "keplerai",
        AccessSecret: []byte(jwtSecret),
        AccessTTL: 7 * 24 * time.Hour,
    }

    encKey := config.GetEnv("ENCRYPTION_KEY")
    if encKey == "" {
        slog.Warn("app: ENCRYPTION_KEY not set, deriving it from JWT_SECRET")
        encKey = jwtSecret
    }

    box, err := secret.NewBox(encKey)
    if err != nil {
        return nil, nil, fmt.Errorf("encryption key: %w", err)
    }

    storage, err := external.NewStorageService(external.StorageConfig{
        Endpoint: config.GetEnv("STORAGE_ENDPOINT"),
        Region: config.GetEnv("STORAGE_REGION"),
        Bucket: config.GetEnv("STORAGE_BUCKET"),
        AccessKeyID: config.GetEnv("STORAGE_ACCESS_KEY_ID"),
        SecretAccessKey: config.GetEnv("STORAGE_SECRET_ACCESS_KEY"),
    })

    if errors.Is(err, external.ErrStorageNotConfigured) {
        slog.Warn("app: STORAGE_* not set, image uploads disabled")
        storage, err = nil, nil
    }

    if err != nil {
        return nil, nil, fmt.Errorf("object storage: %w", err)
    }

    registry := repository.NewRegistry(db)
    svcs := service.NewRegistry(service.Config{
        Repos: registry,
        JwtConfig: jwtConfig,
        SecretBox: box,
        AllowPrivateLLM: config.GetEnv("APP_ENV") == "development",
        Storage: storage,
        TavilyBaseURL: developmentTavilyURL(),
    })

    authhandler.Configure(svcs.Auth)
    characterhandler.Configure(svcs.Character)
    personahandler.Configure(svcs.Persona)
    prompthandler.Configure(svcs.Prompt)
    chathandler.Configure(svcs.Chat)
    cronhandler.Configure(svcs.Chat.Nudges, config.GetEnv("CRON_SECRET"))
    llmprofilehandler.Configure(svcs.LLM, svcs.LLMConnection)
    scripthandler.Configure(svcs.Script)
    uploadhandler.Configure(svcs.Upload)
    websearchhandler.Configure(svcs.WebSearch)

    return routes.SetupRouter(db, jwtConfig), cleanup, nil
}

func developmentTavilyURL() string {
    if config.GetEnv("APP_ENV") != "development" {
        return ""
    }

    return config.GetEnv("TAVILY_BASE_URL")
}
