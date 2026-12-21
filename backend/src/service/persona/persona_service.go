package personasvc

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "strings"
)

type PersonaService struct {
    Personas *repository.PersonaRepository
    Transactions *repository.Transactions
}

type SaveInput struct {
    Name string
    Description string
    AvatarURL *string
    IsDefault bool
}

func (service *PersonaService) List(ctx context.Context, userID int64) ([]model.Persona, error) {
    return service.Personas.ListByUser(ctx, userID)
}

func (service *PersonaService) Save(ctx context.Context, userID, id int64, input SaveInput) (model.Persona, error) {
    name := strings.TrimSpace(input.Name)
    if name == "" || len([]rune(name)) > 60 {
        return model.Persona{}, &apperr.AppError{Message: "persona: name must be 1-60 characters", StatusCode: http.StatusBadRequest}
    }

    persona := model.Persona{UserID: userID}
    if id != 0 {
        existing, ok, err := service.Personas.FindOwned(ctx, userID, id)
        if err != nil {
            return model.Persona{}, err
        }

        if !ok {
            return model.Persona{}, &apperr.AppError{Message: "persona: not found", StatusCode: http.StatusNotFound}
        }

        persona = existing
    }

    persona.Name, persona.Description, persona.AvatarURL, persona.IsDefault = name, strings.TrimSpace(input.Description), input.AvatarURL, input.IsDefault
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if persona.IsDefault {
            if err := repositories.Persona.ClearDefault(ctx, userID, persona.ID); err != nil {
                return err
            }
        }

        return repositories.Persona.Save(ctx, &persona)
    })

    if err != nil {
        return model.Persona{}, err
    }

    return persona, nil
}

func (service *PersonaService) Delete(ctx context.Context, userID, id int64) error {
    return service.Personas.Delete(ctx, userID, id)
}
