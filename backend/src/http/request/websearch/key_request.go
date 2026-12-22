package websearchrequest

import (
    "github.com/gin-gonic/gin"
)

type KeyRequest struct {
    APIKey string `json:"api_key"`
}

func NewKeyRequest(ginContext *gin.Context) (KeyRequest, error) {
    var body KeyRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
