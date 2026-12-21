package repository_test

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    personasvc "github.com/hafidluqman50/keplerai-backend/src/service/persona"
    promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"
    "net/http"
    "os"
    "testing"
    "time"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func openTestDatabase(t *testing.T) (*repository.Registry, model.User) {
    t.Helper()
    databaseURL := os.Getenv("TEST_DATABASE_URL")
    if databaseURL == "" {
        t.Skip("TEST_DATABASE_URL not set")
    }

    database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
    if err != nil {
        t.Fatalf("expected a database connection, got %v", err)
    }

    repositories := repository.NewRegistry(database)
    user := model.User{Username: fmt.Sprintf("tx_%d", time.Now().UnixNano()%1_000_000_000), Email: fmt.Sprintf("tx%d@test.local", time.Now().UnixNano()), PasswordHash: "x", IsAdult: true}
    if err := repositories.User.Create(context.Background(), &user); err != nil {
        t.Fatalf("expected a test user, got %v", err)
    }

    t.Cleanup(func() {
        database.Exec("DELETE FROM users WHERE id = ?", user.ID)
    })

    return repositories, user
}

func TestPromptService_KeepsOneActivePrompt(t *testing.T) {
    repositories, user := openTestDatabase(t)
    ctx := context.Background()
    service := &promptsvc.PromptService{Prompts: repositories.Prompt, Transactions: &repository.Transactions{DB: repositories.DB}}

    first, err := service.Save(ctx, user.ID, 0, promptsvc.SaveInput{Title: "First", Content: "one", IsActive: true})
    if err != nil {
        t.Fatalf("expected first prompt saved, got %v", err)
    }

    second, err := service.Save(ctx, user.ID, 0, promptsvc.SaveInput{Title: "Second", Content: "two", IsActive: true})
    if err != nil {
        t.Fatalf("expected second prompt saved, got %v", err)
    }

    title, _, ok, _ := service.Active(ctx, user.ID)
    if !ok || title != "Second" {
        t.Fatalf("expected Second active, got %q (ok %v)", title, ok)
    }

    if err := service.SetActive(ctx, user.ID, &first.ID); err != nil {
        t.Fatalf("expected first activated, got %v", err)
    }

    title, _, _, _ = service.Active(ctx, user.ID)
    if title != "First" {
        t.Fatalf("expected First active, got %q", title)
    }

    missing := second.ID + 1_000_000
    err = service.SetActive(ctx, user.ID, &missing)
    var appError *apperr.AppError
    if !errors.As(err, &appError) || appError.StatusCode != http.StatusNotFound {
        t.Fatalf("expected a 404 AppError, got %v", err)
    }

    title, _, ok, _ = service.Active(ctx, user.ID)
    if !ok || title != "First" {
        t.Fatalf("expected the failed switch to roll back and keep First, got %q (ok %v)", title, ok)
    }

    if err := service.SetActive(ctx, user.ID, nil); err != nil {
        t.Fatalf("expected default restored, got %v", err)
    }

    if _, _, ok, _ := service.Active(ctx, user.ID); ok {
        t.Fatalf("expected no active prompt, got one")
    }
}

func TestPersonaService_MovesTheDefaultFlag(t *testing.T) {
    repositories, user := openTestDatabase(t)
    ctx := context.Background()
    service := &personasvc.PersonaService{Personas: repositories.Persona, Transactions: &repository.Transactions{DB: repositories.DB}}

    if _, err := service.Save(ctx, user.ID, 0, personasvc.SaveInput{Name: "A", IsDefault: true}); err != nil {
        t.Fatalf("expected persona A saved, got %v", err)
    }

    second, err := service.Save(ctx, user.ID, 0, personasvc.SaveInput{Name: "B", IsDefault: true})
    if err != nil {
        t.Fatalf("expected persona B saved, got %v", err)
    }

    persona, ok, err := repositories.Persona.FindDefault(ctx, user.ID)
    if err != nil || !ok || persona.ID != second.ID {
        t.Fatalf("expected B as the only default, got %+v (ok %v, err %v)", persona, ok, err)
    }
}
