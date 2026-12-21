package app

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/auth"
	"github.com/hafidluqman50/keplerai-backend/src/config"
	authhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/auth"
	characterhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/character"
	chathandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/chat"
	llmprofilehandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/llmprofile"
	personahandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/persona"
	prompthandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/prompt"
	scripthandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/script"
	uploadhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/upload"
	"github.com/hafidluqman50/keplerai-backend/src/http/routes"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/secret"
	"github.com/hafidluqman50/keplerai-backend/src/service"
	"github.com/hafidluqman50/keplerai-backend/src/service/external"
	"github.com/joho/godotenv"
)

func buildHandler() (*gin.Engine, func(), error) {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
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
		Issuer:       "keplerai",
		AccessSecret: []byte(jwtSecret),
		AccessTTL:    7 * 24 * time.Hour,
	}

	// Users' LLM API keys are encrypted with ENCRYPTION_KEY. It falls back to
	// JWT_SECRET so a fresh setup works, but set it separately: rotating
	// JWT_SECRET would otherwise make every stored key unreadable.
	encKey := config.GetEnv("ENCRYPTION_KEY")
	if encKey == "" {
		log.Println("ENCRYPTION_KEY not set, deriving it from JWT_SECRET")
		encKey = jwtSecret
	}
	box, err := secret.NewBox(encKey)
	if err != nil {
		return nil, nil, fmt.Errorf("encryption key: %w", err)
	}

	// Object storage (Neon) for user images. Optional: without it the
	// upload endpoint answers 503 and the UI falls back to pasted URLs.
	storage, err := external.NewObjectStorage(external.StorageConfig{
		Endpoint:        config.GetEnv("STORAGE_ENDPOINT"),
		Region:          config.GetEnv("STORAGE_REGION"),
		Bucket:          config.GetEnv("STORAGE_BUCKET"),
		AccessKeyID:     config.GetEnv("STORAGE_ACCESS_KEY_ID"),
		SecretAccessKey: config.GetEnv("STORAGE_SECRET_ACCESS_KEY"),
	})
	if errors.Is(err, external.ErrStorageNotConfigured) {
		log.Println("STORAGE_* not set, image uploads are disabled")
		storage, err = nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("object storage: %w", err)
	}

	repos := repository.NewRegistry(db)
	svcs := service.NewRegistry(service.Config{
		Repos:           repos,
		JwtConfig:       jwtConfig,
		SecretBox:       box,
		AllowPrivateLLM: config.GetEnv("APP_ENV") == "development",
		Storage:         storage,
	})

	authhandler.Configure(svcs.Auth)
	characterhandler.Configure(svcs.Character)
	personahandler.Configure(svcs.Persona)
	prompthandler.Configure(svcs.Prompt)
	chathandler.Configure(svcs.Chat)
	llmprofilehandler.Configure(svcs.LLM)
	scripthandler.Configure(svcs.Script)
	uploadhandler.Configure(svcs.Upload)

	return routes.SetupRouter(db, jwtConfig), cleanup, nil
}
