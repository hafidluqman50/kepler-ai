package chatrequest

import (
    "github.com/gin-gonic/gin"
)

type EditRequest struct {
    Content *string `json:"content"`
}

func NewEditRequest(ginContext *gin.Context) (EditRequest, error) {
    var body EditRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
