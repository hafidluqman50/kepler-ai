package authsvc

import (
	"context"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"github.com/hafidluqman50/keplerai-backend/src/auth"
	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.]{3,32}$`)

type AuthService struct {
	Users     *repository.UserRepository
	Personas  *repository.PersonaRepository
	JwtConfig auth.Config
}

type RegisterInput struct {
	Username string
	Email    string
	Password string
	IsAdult  bool
}

type Session struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (Session, error) {
	in.Username, in.Email = strings.TrimSpace(in.Username), strings.TrimSpace(in.Email)
	if !usernamePattern.MatchString(in.Username) {
		return Session{}, apperr.Invalidf("username must be 3-32 letters, digits, dot or underscore")
	}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		return Session{}, apperr.Invalidf("email is not valid")
	}
	if len(in.Password) < 8 {
		return Session{}, apperr.Invalidf("password must be at least 8 characters")
	}
	if !in.IsAdult {
		return Session{}, apperr.Invalidf("you must confirm you are 18 or older")
	}
	taken, err := s.Users.ExistsByUsernameOrEmail(ctx, in.Username, in.Email)
	if err != nil {
		return Session{}, fmt.Errorf("check user: %w", err)
	}
	if taken {
		return Session{}, apperr.ErrConflict
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return Session{}, fmt.Errorf("hash password: %w", err)
	}
	user := model.User{Username: in.Username, Email: strings.ToLower(in.Email), PasswordHash: hash, IsAdult: in.IsAdult}
	if err := s.Users.Create(ctx, &user); err != nil {
		return Session{}, fmt.Errorf("create user: %w", err)
	}
	// Every account starts with one default persona named after the user.
	persona := model.Persona{UserID: user.ID, Name: user.Username, IsDefault: true}
	if err := s.Personas.Save(ctx, &persona); err != nil {
		return Session{}, fmt.Errorf("create default persona: %w", err)
	}
	return s.session(user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (Session, error) {
	user, ok, err := s.Users.FindByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return Session{}, fmt.Errorf("find user: %w", err)
	}
	if !ok || !auth.CheckPassword(user.PasswordHash, password) {
		return Session{}, apperr.Invalidf("email or password is incorrect")
	}
	return s.session(user)
}

func (s *AuthService) Me(ctx context.Context, userID int64) (model.User, error) {
	user, ok, err := s.Users.FindByID(ctx, userID)
	if err != nil {
		return model.User{}, err
	}
	if !ok {
		return model.User{}, apperr.ErrNotFound
	}
	return user, nil
}

func (s *AuthService) session(user model.User) (Session, error) {
	token, err := auth.NewAccessToken(s.JwtConfig, user.ID, user.Username)
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, User: user}, nil
}
