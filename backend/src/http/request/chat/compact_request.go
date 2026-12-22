package chatrequest

import (
    "github.com/gin-gonic/gin"
)

type CompactRequest struct {
    Force bool `json:"force"`
}

func NewCompactRequest(ginContext *gin.Context) (CompactRequest, error) {
    var body CompactRequest
    if ginContext.Request.ContentLength <= 0 {
        return body, nil
    }

    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
