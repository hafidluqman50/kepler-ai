package promptsvc

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "strings"
    "unicode/utf8"
)

const (
    MaxTitle = 80
    MaxContent = 20000
)

type PromptService struct {
    Prompts *repository.PromptRepository
    Transactions *repository.Transactions
}

type SaveInput struct {
    Title string
    Content string
    IsActive bool
}

func (service *PromptService) List(ctx context.Context, userID int64) ([]model.Prompt, error) {
    return service.Prompts.ListByUser(ctx, userID)
}

func Validate(input SaveInput) (title, content string, err error) {
    title, content = strings.TrimSpace(input.Title), strings.TrimSpace(input.Content)
    if count := utf8.RuneCountInString(title); count == 0 || count > MaxTitle {
        return "", "", &apperr.AppError{StatusCode: http.StatusBadRequest, Message: fmt.Sprintf("prompt: title must be 1-%d characters", MaxTitle)}
    }

    if count := utf8.RuneCountInString(content); count == 0 || count > MaxContent {
        return "", "", &apperr.AppError{StatusCode: http.StatusBadRequest, Message: fmt.Sprintf("prompt: content must be 1-%d characters", MaxContent)}
    }

    return title, content, nil
}

func (service *PromptService) Save(ctx context.Context, userID, id int64, input SaveInput) (model.Prompt, error) {
    title, content, err := Validate(input)
    if err != nil {
        return model.Prompt{}, err
    }

    prompt := model.Prompt{UserID: userID}
    if id != 0 {
        existing, ok, err := service.Prompts.FindOwned(ctx, userID, id)
        if err != nil {
            return model.Prompt{}, err
        }

        if !ok {
            return model.Prompt{}, &apperr.AppError{Message: "prompt: not found", StatusCode: http.StatusNotFound}
        }

        prompt = existing
    }

    prompt.Title, prompt.Content, prompt.IsActive = title, content, input.IsActive
    err = service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if prompt.IsActive {
            if err := repositories.Prompt.ClearActive(ctx, userID, prompt.ID); err != nil {
                return err
            }
        }

        return repositories.Prompt.Save(ctx, &prompt)
    })

    if err != nil {
        return model.Prompt{}, err
    }

    return prompt, nil
}

func (service *PromptService) SetActive(ctx context.Context, userID int64, id *int64) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Prompt.ClearActive(ctx, userID, 0); err != nil {
            return err
        }

        if id == nil {
            return nil
        }

        activated, err := repositories.Prompt.Activate(ctx, userID, *id)
        if err != nil {
            return err
        }

        if !activated {
            return &apperr.AppError{Message: "prompt: not found", StatusCode: http.StatusNotFound}
        }

        return nil
    })
}

func (service *PromptService) Delete(ctx context.Context, userID, id int64) error {
    return service.Prompts.Delete(ctx, userID, id)
}

func (service *PromptService) Active(ctx context.Context, userID int64) (title, content string, ok bool, err error) {
    prompt, ok, err := service.Prompts.FindActive(ctx, userID)
    if err != nil || !ok {
        return "", "", false, err
    }

    return prompt.Title, prompt.Content, true, nil
}
