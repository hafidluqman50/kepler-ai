package chathandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"

    "github.com/gin-gonic/gin"
)

func RefreshScene(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    message, err := chatServices.Scenes.Refresh(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "chats.scene", err)
        return
    }

    response.OK(ginContext, "ok", message)
}

func ClearOffScreen(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    message, err := chatServices.Scenes.ClearOffScreen(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "chats.off_screen.clear", err)
        return
    }

    response.OK(ginContext, "ok", message)
}
