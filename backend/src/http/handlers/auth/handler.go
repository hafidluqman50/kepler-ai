package authhandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    authrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/auth"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    authsvc "github.com/hafidluqman50/keplerai-backend/src/service/auth"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var authService *authsvc.AuthService

func Configure(configured *authsvc.AuthService) { authService = configured }

func Register(ginContext *gin.Context) {
    body, err := authrequest.NewRegisterRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    session, err := authService.Register(ginContext.Request.Context(), body.Input())
    if err != nil {
        response.FromError(ginContext, "register", err)
        return
    }

    response.Created(ginContext, "registered", session)
}

func Login(ginContext *gin.Context) {
    body, err := authrequest.NewLoginRequest(ginContext)
    if err != nil {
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
