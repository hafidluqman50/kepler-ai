package promptrequest

import (
    "github.com/gin-gonic/gin"
)

type ActiveRequest struct {
    ID *int64 `json:"id"`
}

func NewActiveRequest(ginContext *gin.Context) (ActiveRequest, error) {
    var body ActiveRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}
