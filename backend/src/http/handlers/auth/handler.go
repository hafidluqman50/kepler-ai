package authhandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    authsvc "github.com/hafidluqman50/keplerai-backend/src/service/auth"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var authService *authsvc.AuthService

func Configure(configured *authsvc.AuthService) { authService = configured }

type registerRequest struct {
    Username string `json:"username" binding:"required"`
    Email string `json:"email"    binding:"required"`
    Password string `json:"password" binding:"required"`
    IsAdult bool `json:"is_adult"`
}

func Register(ginContext *gin.Context) {
    var body registerRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    session, err := authService.Register(ginContext.Request.Context(), authsvc.RegisterInput{
        Username: body.Username, Email: body.Email, Password: body.Password, IsAdult: body.IsAdult,
    })

    if err != nil {
        response.FromError(ginContext, "register", err)
        return
    }

    response.Created(ginContext, "registered", session)
}

type loginRequest struct {
    Email string `json:"email"    binding:"required"`
    Password string `json:"password" binding:"required"`
}

func Login(ginContext *gin.Context) {
    var body loginRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    session, err := authService.Login(ginContext.Request.Context(), body.Email, body.Password)
    if err != nil {
        response.FromError(ginContext, "login", err)
        return
    }

    response.OK(ginContext, "signed in", session)
}

func Me(ginContext *gin.Context) {
    user, err := authService.Me(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "me", err)
        return
    }

    response.OK(ginContext, "ok", user)
}
