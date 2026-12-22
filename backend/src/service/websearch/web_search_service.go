package websearchsvc

// Owns: the user's Tavily key: saving, testing, and a client that uses it.
// Does not own: the tools the model calls (service/agent/web_tools.go), Tavily itself (service/external/tavily_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "strings"
)

type WebSearchService struct {
    Keys *repository.WebSearchKeyRepository
    Box *secret.Box
    NewClient func(apiKey string) *external.TavilyService
}

type Status struct {
    HasKey bool `json:"has_key"`
    KeyHint string `json:"key_hint"`
}

func (service *WebSearchService) Status(ctx context.Context, userID int64) (Status, error) {
    key, ok, err := service.Keys.Find(ctx, userID)
    if err != nil || !ok {
        return Status{}, err
    }

    return Status{HasKey: true, KeyHint: key.KeyHint}, nil
}

func (service *WebSearchService) Save(ctx context.Context, userID int64, apiKey string) (Status, error) {
    apiKey = strings.TrimSpace(apiKey)
    if apiKey == "" || len(apiKey) > 200 {
        return Status{}, &apperr.AppError{Message: "web_search: enter a Tavily API key", StatusCode: http.StatusBadRequest}
    }

    sealed, err := service.Box.Seal(apiKey)
    if err != nil {
        return Status{}, fmt.Errorf("web_search: seal key: %w", err)
    }

    key := model.WebSearchKey{UserID: userID, KeyEnc: sealed, KeyHint: hint(apiKey)}
    if err := service.Keys.Save(ctx, &key); err != nil {
        return Status{}, err
    }

    return Status{HasKey: true, KeyHint: key.KeyHint}, nil
}

func (service *WebSearchService) Remove(ctx context.Context, userID int64) error {
    return service.Keys.Delete(ctx, userID)
}

// apiKey: a key to try before saving it; empty tests the stored key.
func (service *WebSearchService) Test(ctx context.Context, userID int64, apiKey string) error {
    apiKey = strings.TrimSpace(apiKey)
    if apiKey == "" {
        stored, ok, err := service.storedKey(ctx, userID)
        if err != nil {
            return err
        }

        if !ok {
            return &apperr.AppError{Message: "web_search: save a Tavily API key first", StatusCode: http.StatusBadRequest}
        }

        apiKey = stored
    }

    if _, err := service.NewClient(apiKey).Search(ctx, external.TavilySearch{Query: "Kepler connection test", MaxResults: 1}); err != nil {
        return &apperr.AppError{Message: "web_search: " + strings.TrimPrefix(err.Error(), "tavily: "), StatusCode: http.StatusBadRequest, Cause: err}
    }

    return nil
}

func (service *WebSearchService) Client(ctx context.Context, userID int64) (*external.TavilyService, bool, error) {
    apiKey, ok, err := service.storedKey(ctx, userID)
    if err != nil || !ok {
        return nil, false, err
    }

    return service.NewClient(apiKey), true, nil
}

func (service *WebSearchService) storedKey(ctx context.Context, userID int64) (string, bool, error) {
    key, ok, err := service.Keys.Find(ctx, userID)
    if err != nil || !ok {
        return "", false, err
    }

    apiKey, err := service.Box.Open(key.KeyEnc)
    if err != nil {
        return "", false, fmt.Errorf("web_search: open key: %w", err)
    }

    return apiKey, true, nil
}

func hint(key string) string {
    runes := []rune(key)
    if len(runes) < 10 {
        return "••••"
    }

    return string(runes[:5]) + "…" + string(runes[len(runes)-4:])
}
