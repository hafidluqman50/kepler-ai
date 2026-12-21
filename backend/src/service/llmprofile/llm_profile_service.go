package llmprofilesvc

// Owns: proxy profiles, the encrypted API key, the active profile, connection tests.
// Does not own: the HTTP calls themselves (service/external).

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/url"
    "strings"
    "time"
    "unicode/utf8"

    "github.com/cloudwego/eino-ext/components/model/openai"
)

const maxProfiles = 20

type LLMProfileService struct {
    Profiles *repository.LLMProfileRepository
    Transactions *repository.Transactions
    Box *secret.Box
    AllowPrivate bool
}

type View struct {
    model.LLMProfile
    HasAPIKey bool `json:"has_api_key"`
}

func view(profile model.LLMProfile) View { return View{LLMProfile: profile, HasAPIKey: profile.HasAPIKey()} }

func (service *LLMProfileService) List(ctx context.Context, userID int64) ([]View, error) {
    list, err := service.Profiles.ListByUser(ctx, userID)
    if err != nil {
        return nil, err
    }

    output := make([]View, len(list))
    for profileIndex, profile := range list {
        output[profileIndex] = view(profile)
    }

    return output, nil
}

type SaveInput struct {
    Name string
    BaseURL string
    APIKey *string
    Model string
    IsActive bool
}

func (service *LLMProfileService) Save(ctx context.Context, userID, id int64, input SaveInput) (View, error) {
    name := strings.TrimSpace(input.Name)
    if name == "" || utf8.RuneCountInString(name) > 60 {
        return View{}, &apperr.AppError{Message: "llm_profile: name must be 1-60 characters", StatusCode: http.StatusBadRequest}
    }

    base, err := service.normalizeURL(input.BaseURL)
    if err != nil {
        return View{}, err
    }

    modelName := strings.TrimSpace(input.Model)
    if modelName == "" || len(modelName) > 200 {
        return View{}, &apperr.AppError{Message: "llm_profile: model must be 1-200 characters", StatusCode: http.StatusBadRequest}
    }

    profile := model.LLMProfile{UserID: userID}
    if id != 0 {
        existing, ok, err := service.Profiles.FindOwned(ctx, userID, id)
        if err != nil {
            return View{}, err
        }

        if !ok {
            return View{}, &apperr.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
        }

        profile = existing
    } else {
        count, err := service.Profiles.Count(ctx, userID)
        if err != nil {
            return View{}, err
        }

        if count >= maxProfiles {
            return View{}, &apperr.AppError{Message: "llm_profile: you can keep at most 20 LLM profiles", StatusCode: http.StatusBadRequest}
        }

        if count == 0 {
            input.IsActive = true
        }
    }

    if input.APIKey != nil {
        key := strings.TrimSpace(*input.APIKey)
        if len(key) > 1000 {
            return View{}, &apperr.AppError{Message: "llm_profile: API key is too long", StatusCode: http.StatusBadRequest}
        }

        if key == "" {
            profile.APIKeyEnc, profile.APIKeyHint = nil, ""
        } else {
            sealed, err := service.Box.Seal(key)
            if err != nil {
                return View{}, err
            }

            profile.APIKeyEnc, profile.APIKeyHint = sealed, hint(key)
        }
    }

    profile.Name, profile.BaseURL, profile.Model = name, base, modelName
    profile.IsActive = profile.IsActive || input.IsActive
    if err := service.saveProfile(ctx, &profile); err != nil {
        return View{}, err
    }

    return view(profile), nil
}

func (service *LLMProfileService) Activate(ctx context.Context, userID, id int64) (View, error) {
    profile, ok, err := service.Profiles.FindOwned(ctx, userID, id)
    if err != nil {
        return View{}, err
    }

    if !ok {
        return View{}, &apperr.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
    }

    profile.IsActive = true
    if err := service.saveProfile(ctx, &profile); err != nil {
        return View{}, err
    }

    return view(profile), nil
}

func (service *LLMProfileService) Delete(ctx context.Context, userID, id int64) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        profile, ok, err := repositories.LLM.FindOwned(ctx, userID, id)
        if err != nil || !ok {
            return err
        }

        if err := repositories.LLM.Delete(ctx, &profile); err != nil {
            return err
        }

        if !profile.IsActive {
            return nil
        }

        next, ok, err := repositories.LLM.FindOldest(ctx, userID)
        if err != nil || !ok {
            return err
        }

        return repositories.LLM.SetActive(ctx, &next)
    })
}

func (service *LLMProfileService) saveProfile(ctx context.Context, profile *model.LLMProfile) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if profile.IsActive {
            if err := repositories.LLM.ClearActive(ctx, profile.UserID, profile.ID); err != nil {
                return err
            }
        }

        return repositories.LLM.Save(ctx, profile)
    })
}

func (service *LLMProfileService) Active(ctx context.Context, userID int64) (chat.ReplyModel, error) {
    profile, ok, err := service.Profiles.FindActive(ctx, userID)
    if err != nil {
        return chat.ReplyModel{}, err
    }

    if !ok {
        return chat.ReplyModel{}, &apperr.AppError{Message: "llm_profile: set up a proxy in Settings first", StatusCode: http.StatusPreconditionFailed}
    }

    key, err := service.openKey(profile.APIKeyEnc, "")
    if err != nil {
        return chat.ReplyModel{}, err
    }

    chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
        APIKey: key, BaseURL: profile.BaseURL, Model: profile.Model,
        HTTPClient: external.SafeHTTPClient(service.AllowPrivate, 5*time.Minute),
    })
    if err != nil {
        return chat.ReplyModel{}, fmt.Errorf("llm_profile: build model: %w", err)
    }

    return chat.ReplyModel{Model: chatModel, OpenRouter: strings.Contains(profile.BaseURL, "openrouter.ai")}, nil
}

type ProbeInput struct {
    ProfileID int64
    BaseURL string
    APIKey *string
    Model string
}

type TestResult struct {
    Reply string `json:"reply"`
    LatencyMS int64 `json:"latency_ms"`
}

func (service *LLMProfileService) Test(ctx context.Context, userID int64, input ProbeInput) (TestResult, error) {
    client, err := service.probeClient(ctx, userID, input, true)
    if err != nil {
        return TestResult{}, err
    }

    ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
    defer cancel()
    start := time.Now()
    reply, err := client.Complete(ctx, []external.Message{{Role: "user", Content: "Reply with the single word: OK"}},
        external.Params{Temperature: 0, MaxTokens: 8})
    if err != nil {
        return TestResult{}, providerError(err)
    }

    if runes := []rune(strings.TrimSpace(reply)); len(runes) > 80 {
        reply = string(runes[:80]) + "…"
    }

    return TestResult{Reply: strings.TrimSpace(reply), LatencyMS: time.Since(start).Milliseconds()}, nil
}

func (service *LLMProfileService) Models(ctx context.Context, userID int64, input ProbeInput) ([]string, error) {
    client, err := service.probeClient(ctx, userID, input, false)
    if err != nil {
        return nil, err
    }

    ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
    defer cancel()
    ids, err := client.ListModels(ctx)
    if err != nil {
        return nil, providerError(err)
    }

    return ids, nil
}

func (service *LLMProfileService) probeClient(ctx context.Context, userID int64, input ProbeInput, needModel bool) (*external.LLMClient, error) {
    base, err := service.normalizeURL(input.BaseURL)
    if err != nil {
        return nil, err
    }

    modelName := strings.TrimSpace(input.Model)
    if needModel && modelName == "" {
        return nil, &apperr.AppError{Message: "llm_profile: choose a model first", StatusCode: http.StatusBadRequest}
    }

    var sealed []byte
    plain := ""
    switch {
    case input.APIKey != nil:
        plain = strings.TrimSpace(*input.APIKey)
    case input.ProfileID != 0:
        profile, ok, err := service.Profiles.FindOwned(ctx, userID, input.ProfileID)
        if err != nil {
            return nil, err
        }

        if !ok {
            return nil, &apperr.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
        }

        sealed = profile.APIKeyEnc
    }

    return service.client(base, sealed, plain, modelName)
}

func (service *LLMProfileService) openKey(sealed []byte, plain string) (string, error) {
    if len(sealed) == 0 {
        return plain, nil
    }

    return service.Box.Open(sealed)
}

func (service *LLMProfileService) client(base string, sealed []byte, plain, modelName string) (*external.LLMClient, error) {
    key, err := service.openKey(sealed, plain)
    if err != nil {
        return nil, err
    }

    return external.NewLLMClientWith(
        external.LLMConfig{BaseURL: base, APIKey: key, Model: modelName},
        external.SafeHTTPClient(service.AllowPrivate, 5*time.Minute),
    ), nil
}

func (service *LLMProfileService) normalizeURL(raw string) (string, error) {
    raw = strings.TrimSpace(raw)
    raw = strings.TrimRight(raw, "/")
    raw = strings.TrimSuffix(raw, "/chat/completions")
    parsedURL, err := url.Parse(raw)
    if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") {
        return "", &apperr.AppError{Message: "llm_profile: base URL must look like https://api.example.com/v1", StatusCode: http.StatusBadRequest}
    }

    if parsedURL.Scheme == "http" && !service.AllowPrivate {
        return "", &apperr.AppError{Message: "llm_profile: base URL must use https", StatusCode: http.StatusBadRequest}
    }

    if parsedURL.User != nil {
        return "", &apperr.AppError{Message: "llm_profile: put the key in the API key field, not in the URL", StatusCode: http.StatusBadRequest}
    }

    if len(raw) > 500 {
        return "", &apperr.AppError{Message: "llm_profile: base URL is too long", StatusCode: http.StatusBadRequest}
    }

    parsedURL.RawQuery, parsedURL.Fragment = "", ""
    return parsedURL.String(), nil
}

func providerError(err error) error {
    var upstreamError *external.UpstreamError
    switch {
    case errors.As(err, &upstreamError):
        return &apperr.AppError{Message: "llm_profile: " + upstreamError.Error(), StatusCode: http.StatusBadRequest, Cause: err}
    case errors.Is(err, external.ErrBlockedAddress):
        return &apperr.AppError{Message: "llm_profile: " + external.ErrBlockedAddress.Error(), StatusCode: http.StatusBadRequest, Cause: err}
    case errors.Is(err, context.DeadlineExceeded):
        return &apperr.AppError{Message: "llm_profile: the provider did not answer in time", StatusCode: http.StatusBadRequest}
    default:
        return &apperr.AppError{Message: "llm_profile: could not reach the provider: check the base URL", StatusCode: http.StatusBadRequest}
    }
}

func ProviderError(err error) error { return providerError(err) }

func hint(key string) string {
    runes := []rune(key)
    if len(runes) < 10 {
        return "••••"
    }

    return string(runes[:3]) + "…" + string(runes[len(runes)-4:])
}
