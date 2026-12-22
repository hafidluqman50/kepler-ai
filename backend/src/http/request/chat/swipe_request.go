package chatrequest

import (
    "github.com/gin-gonic/gin"
)

type SwipeRequest struct {
    Index *int `json:"index" binding:"required"`
}

func NewSwipeRequest(ginContext *gin.Context) (SwipeRequest, error) {
    var body SwipeRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
