package authrequest

import (
    authsvc "github.com/hafidluqman50/keplerai-backend/src/service/auth"

    "github.com/gin-gonic/gin"
)

type RegisterRequest struct {
    Username string `json:"username" binding:"required"`
    Email string `json:"email" binding:"required"`
    Password string `json:"password" binding:"required"`
    IsAdult bool `json:"is_adult"`
}

func NewRegisterRequest(ginContext *gin.Context) (RegisterRequest, error) {
    var body RegisterRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body RegisterRequest) Input() authsvc.RegisterInput {
    return authsvc.RegisterInput(body)
}
