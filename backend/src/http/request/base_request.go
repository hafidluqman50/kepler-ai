package request

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

func UUIDParam(ginContext *gin.Context, name string) (string, bool) {
    id := strings.ToLower(ginContext.Param(name))
    if !model.ValidUUID(id) {
        response.BadRequest(ginContext, name+" must be a UUID")
        return "", false
    }

    return id, true
}

// name: path parameter.
// label: what the error calls it.
func NumberParam(ginContext *gin.Context, name, label string) (int64, bool) {
    id, err := strconv.ParseInt(ginContext.Param(name), 10, 64)
    if err != nil || id <= 0 {
        response.BadRequest(ginContext, label+" must be a positive integer")
        return 0, false
    }

    return id, true
}

func QueryNumber(ginContext *gin.Context, name string) int {
    number, _ := strconv.Atoi(ginContext.Query(name))
    return number
}
