package personasvc

import (
	"context"
	"strings"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
)

type PersonaService struct {
	Personas *repository.PersonaRepository
}

type SaveInput struct {
	Name        string
	Description string
	AvatarURL   *string
	IsDefault   bool
}

func (s *PersonaService) List(ctx context.Context, userID int64) ([]model.Persona, error) {
	return s.Personas.ListByUser(ctx, userID)
}

// Save creates a persona when id is 0, otherwise updates the user's own one.
func (s *PersonaService) Save(ctx context.Context, userID, id int64, in SaveInput) (model.Persona, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 60 {
		return model.Persona{}, apperr.Invalidf("name must be 1-60 characters")
	}
	persona := model.Persona{UserID: userID}
	if id != 0 {
		existing, ok, err := s.Personas.FindOwned(ctx, userID, id)
		if err != nil {
			return model.Persona{}, err
		}
		if !ok {
			return model.Persona{}, apperr.ErrNotFound
		}
		persona = existing
	}
	persona.Name, persona.Description, persona.AvatarURL, persona.IsDefault = name, strings.TrimSpace(in.Description), in.AvatarURL, in.IsDefault
	if err := s.Personas.Save(ctx, &persona); err != nil {
		return model.Persona{}, err
	}
	return persona, nil
}

func (s *PersonaService) Delete(ctx context.Context, userID, id int64) error {
	return s.Personas.Delete(ctx, userID, id)
}
