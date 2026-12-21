package promptsvc

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
)

const (
	MaxTitle   = 80
	MaxContent = 20000
)

// Store is what PromptService needs from the database.
type Store interface {
	ListByUser(ctx context.Context, userID int64) ([]model.Prompt, error)
	FindOwned(ctx context.Context, userID, id int64) (model.Prompt, bool, error)
	FindActive(ctx context.Context, userID int64) (model.Prompt, bool, error)
	Save(ctx context.Context, p *model.Prompt) error
	SetActive(ctx context.Context, userID int64, id *int64) (bool, error)
	Delete(ctx context.Context, userID, id int64) error
}

var _ Store = (*repository.PromptRepository)(nil)

type PromptService struct {
	Prompts Store
}

type SaveInput struct {
	Title    string
	Content  string
	IsActive bool
}

func (s *PromptService) List(ctx context.Context, userID int64) ([]model.Prompt, error) {
	return s.Prompts.ListByUser(ctx, userID)
}

// Validate trims and checks a prompt's title and content.
func Validate(in SaveInput) (title, content string, err error) {
	title, content = strings.TrimSpace(in.Title), strings.TrimSpace(in.Content)
	if n := utf8.RuneCountInString(title); n == 0 || n > MaxTitle {
		return "", "", apperr.Invalidf(fmt.Sprintf("title must be 1-%d characters", MaxTitle))
	}
	if n := utf8.RuneCountInString(content); n == 0 || n > MaxContent {
		return "", "", apperr.Invalidf(fmt.Sprintf("content must be 1-%d characters", MaxContent))
	}
	return title, content, nil
}

// Save creates a prompt when id is 0, otherwise updates the user's own one.
func (s *PromptService) Save(ctx context.Context, userID, id int64, in SaveInput) (model.Prompt, error) {
	title, content, err := Validate(in)
	if err != nil {
		return model.Prompt{}, err
	}
	p := model.Prompt{UserID: userID}
	if id != 0 {
		existing, ok, err := s.Prompts.FindOwned(ctx, userID, id)
		if err != nil {
			return model.Prompt{}, err
		}
		if !ok {
			return model.Prompt{}, apperr.ErrNotFound
		}
		p = existing
	}
	p.Title, p.Content, p.IsActive = title, content, in.IsActive
	if err := s.Prompts.Save(ctx, &p); err != nil {
		return model.Prompt{}, err
	}
	return p, nil
}

// SetActive picks the prompt every chat uses; nil goes back to Kepler's default.
func (s *PromptService) SetActive(ctx context.Context, userID int64, id *int64) error {
	ok, err := s.Prompts.SetActive(ctx, userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.ErrNotFound
	}
	return nil
}

func (s *PromptService) Delete(ctx context.Context, userID, id int64) error {
	return s.Prompts.Delete(ctx, userID, id)
}

// Active returns the user's active prompt (implements chat.PromptSource).
func (s *PromptService) Active(ctx context.Context, userID int64) (title, content string, ok bool, err error) {
	p, ok, err := s.Prompts.FindActive(ctx, userID)
	if err != nil || !ok {
		return "", "", false, err
	}
	return p.Title, p.Content, true, nil
}
