package llmprofilesvc

// Owns: proxy profiles, the encrypted API key, the active profile.
// Does not own: trying a connection (llm_profile_connection_service.go), the provider itself (service/external/llm_service.go).

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "strings"
    "unicode/utf8"
)

const maxProfiles = 20

type LLMProfileService struct {
    Profiles *repository.LLMProfileRepository
    Transactions *repository.Transactions
    Box *secret.Box
    LLM *external.LLMService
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
        return View{}, &core.AppError{Message: "llm_profile: name must be 1-60 characters", StatusCode: http.StatusBadRequest}
    }

    base, err := normalizeURL(service.LLM.AllowPrivate, input.BaseURL)
    if err != nil {
        return View{}, err
    }

    modelName := strings.TrimSpace(input.Model)
    if modelName == "" || len(modelName) > 200 {
        return View{}, &core.AppError{Message: "llm_profile: model must be 1-200 characters", StatusCode: http.StatusBadRequest}
    }

    profile := model.LLMProfile{UserID: userID}
    if id != 0 {
        existing, ok, err := service.Profiles.FindOwned(ctx, userID, id)
        if err != nil {
            return View{}, err
        }

        if !ok {
            return View{}, &core.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
        }

        profile = existing
    } else {
        count, err := service.Profiles.Count(ctx, userID)
        if err != nil {
            return View{}, err
        }

        if count >= maxProfiles {
            return View{}, &core.AppError{Message: "llm_profile: you can keep at most 20 LLM profiles", StatusCode: http.StatusBadRequest}
        }

        if count == 0 {
            input.IsActive = true
        }
    }

    if input.APIKey != nil {
        key := strings.TrimSpace(*input.APIKey)
        if len(key) > 1000 {
            return View{}, &core.AppError{Message: "llm_profile: API key is too long", StatusCode: http.StatusBadRequest}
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
        return View{}, &core.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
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

func (service *LLMProfileService) Active(ctx context.Context, userID int64, sessionID string) (external.ReplyModel, error) {
    profile, ok, err := service.Profiles.FindActive(ctx, userID)
    if err != nil {
        return external.ReplyModel{}, err
    }

    if !ok {
        return external.ReplyModel{}, &core.AppError{Message: "llm_profile: set up a proxy in Settings first", StatusCode: http.StatusPreconditionFailed}
    }

    key, err := openKey(service.Box, profile.APIKeyEnc, "")
    if err != nil {
        return external.ReplyModel{}, err
    }

    return service.LLM.ReplyModel(ctx, external.LLMConnection{BaseURL: profile.BaseURL, APIKey: key, Model: profile.Model, SessionID: sessionID})
}

func openKey(box *secret.Box, sealed []byte, plain string) (string, error) {
    if len(sealed) == 0 {
        return plain, nil
    }

    return box.Open(sealed)
}

func hint(key string) string {
    runes := []rune(key)
    if len(runes) < 10 {
        return "••••"
    }

    return string(runes[:3]) + "…" + string(runes[len(runes)-4:])
}
