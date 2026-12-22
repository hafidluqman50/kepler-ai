package authrequest

import (
    "github.com/gin-gonic/gin"
)

type LoginRequest struct {
    Email string `json:"email" binding:"required"`
    Password string `json:"password" binding:"required"`
}

func NewLoginRequest(ginContext *gin.Context) (LoginRequest, error) {
    var body LoginRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
