package chatrequest

import (
    "github.com/gin-gonic/gin"
)

type ForkRequest struct {
    MessageID int64 `json:"message_id" binding:"required,min=1"`
}

func NewForkRequest(ginContext *gin.Context) (ForkRequest, error) {
    var body ForkRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
