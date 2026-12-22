package chathandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    chatrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/chat"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"

    "github.com/gin-gonic/gin"
)

func SaveMemory(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    body, err := chatrequest.NewMemoryRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    state, err := chatServices.Memory.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "chats.memory", err)
        return
    }

    response.OK(ginContext, "saved", state)
}

func CompactMemory(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    body, err := chatrequest.NewCompactRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    state, err := chatServices.Memory.Compact(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Force)
    if err != nil {
        response.FromError(ginContext, "chats.compact", err)
        return
    }

    response.OK(ginContext, "ok", state)
}
