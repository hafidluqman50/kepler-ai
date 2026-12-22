package chathandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    chatrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/chat"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"

    "github.com/gin-gonic/gin"
)

func EditMessage(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    messageID, ok := request.NumberParam(ginContext, "mid", "message id")
    if !ok {
        return
    }

    body, err := chatrequest.NewEditRequest(ginContext)
    if err != nil || body.Content == nil {
        response.BadRequest(ginContext, "content is required")
        return
    }

    message, err := chatServices.Messages.Edit(ginContext.Request.Context(), middleware.UserID(ginContext), id, messageID, *body.Content)
    if err != nil {
        response.FromError(ginContext, "chats.edit", err)
        return
    }

    response.OK(ginContext, "saved", message)
}

func SelectSwipe(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    messageID, ok := request.NumberParam(ginContext, "mid", "message id")
    if !ok {
        return
    }

    body, err := chatrequest.NewSwipeRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, "index is required")
        return
    }

    message, err := chatServices.Messages.SelectSwipe(ginContext.Request.Context(), middleware.UserID(ginContext), id, messageID, *body.Index)
    if err != nil {
        response.FromError(ginContext, "chats.swipe", err)
        return
    }

    response.OK(ginContext, "ok", message)
}

func DeleteMessage(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    messageID, ok := request.NumberParam(ginContext, "mid", "message id")
    if !ok {
        return
    }

    detail, err := chatServices.Messages.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id, messageID, ginContext.Query("following") == "true")
    if err != nil {
        response.FromError(ginContext, "chats.delete_message", err)
        return
    }

    response.OK(ginContext, "deleted", detail)
}
