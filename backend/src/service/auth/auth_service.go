package authsvc

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/auth"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "net/mail"
    "regexp"
    "strings"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.]{3,32}$`)

type AuthService struct {
    Users *repository.UserRepository
    Personas *repository.PersonaRepository
    Transactions *repository.Transactions
    JwtConfig auth.Config
}

type RegisterInput struct {
    Username string
    Email string
    Password string
    IsAdult bool
}

type Session struct {
    Token string `json:"token"`
    User model.User `json:"user"`
}

func (service *AuthService) Register(ctx context.Context, registerInput RegisterInput) (Session, error) {
    registerInput.Username, registerInput.Email = strings.TrimSpace(registerInput.Username), strings.TrimSpace(registerInput.Email)
    if !usernamePattern.MatchString(registerInput.Username) {
        return Session{}, &apperr.AppError{Message: "auth: username must be 3-32 letters, digits, dot or underscore", StatusCode: http.StatusBadRequest}
    }

    if _, err := mail.ParseAddress(registerInput.Email); err != nil {
        return Session{}, &apperr.AppError{Message: "auth: email is not valid", StatusCode: http.StatusBadRequest}
    }

    if len(registerInput.Password) < 8 {
        return Session{}, &apperr.AppError{Message: "auth: password must be at least 8 characters", StatusCode: http.StatusBadRequest}
    }

    if !registerInput.IsAdult {
        return Session{}, &apperr.AppError{Message: "auth: you must confirm you are 18 or older", StatusCode: http.StatusBadRequest}
    }

    taken, err := service.Users.ExistsByUsernameOrEmail(ctx, registerInput.Username, registerInput.Email)
    if err != nil {
        return Session{}, fmt.Errorf("check user: %w", err)
    }

    if taken {
        return Session{}, &apperr.AppError{Message: "auth: already exists", StatusCode: http.StatusConflict}
    }

    hash, err := auth.HashPassword(registerInput.Password)
    if err != nil {
        return Session{}, fmt.Errorf("hash password: %w", err)
    }

    user := model.User{Username: registerInput.Username, Email: strings.ToLower(registerInput.Email), PasswordHash: hash, IsAdult: registerInput.IsAdult}
    err = service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.User.Create(ctx, &user); err != nil {
            return err
        }

        persona := model.Persona{UserID: user.ID, Name: user.Username, IsDefault: true}
        return repositories.Persona.Save(ctx, &persona)
    })

    if err != nil {
        return Session{}, fmt.Errorf("auth: create account: %w", err)
    }

    return service.session(user)
}

func (service *AuthService) Login(ctx context.Context, email, password string) (Session, error) {
    user, ok, err := service.Users.FindByEmail(ctx, strings.TrimSpace(email))
    if err != nil {
        return Session{}, fmt.Errorf("find user: %w", err)
    }

    if !ok || !auth.CheckPassword(user.PasswordHash, password) {
        return Session{}, &apperr.AppError{Message: "auth: email or password is incorrect", StatusCode: http.StatusBadRequest}
    }

    return service.session(user)
}

func (service *AuthService) Me(ctx context.Context, userID int64) (model.User, error) {
    user, ok, err := service.Users.FindByID(ctx, userID)
    if err != nil {
        return model.User{}, err
    }

    if !ok {
        return model.User{}, &apperr.AppError{Message: "auth: not found", StatusCode: http.StatusNotFound}
    }

    return user, nil
}

func (service *AuthService) session(user model.User) (Session, error) {
    token, err := auth.NewAccessToken(service.JwtConfig, user.ID, user.Username)
    if err != nil {
        return Session{}, err
    }

    return Session{Token: token, User: user}, nil
}
