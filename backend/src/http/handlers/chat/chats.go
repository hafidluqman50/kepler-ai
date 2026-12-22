package chathandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    chatrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/chat"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "strings"

    "github.com/gin-gonic/gin"
)

func Start(ginContext *gin.Context) {
    body, err := chatrequest.NewStartRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    input := body.Input()
    if !model.ValidUUID(input.CharacterID) {
        response.BadRequest(ginContext, "character_id must be a UUID")
        return
    }

    created, err := chatServices.Chats.Start(ginContext.Request.Context(), middleware.UserID(ginContext), input)
    if err != nil {
        response.FromError(ginContext, "chats.start", err)
        return
    }

    response.Created(ginContext, "chat started", created)
}

func Fork(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    body, err := chatrequest.NewForkRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, "message_id must be a positive integer")
        return
    }

    created, err := chatServices.Forks.Fork(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.MessageID)
    if err != nil {
        response.FromError(ginContext, "chats.fork", err)
        return
    }

    response.Created(ginContext, "chat forked", created)
}

func List(ginContext *gin.Context) {
    filter := repository.ChatFilter{
        CharacterID: strings.ToLower(ginContext.Query("character_id")), Query: ginContext.Query("q"),
        Limit: request.QueryNumber(ginContext, "limit"), Offset: request.QueryNumber(ginContext, "offset"),
    }

    if filter.CharacterID != "" && !model.ValidUUID(filter.CharacterID) {
        response.BadRequest(ginContext, "character_id must be a UUID")
        return
    }

    list, err := chatServices.Chats.List(ginContext.Request.Context(), middleware.UserID(ginContext), filter)
    if err != nil {
        response.FromError(ginContext, "chats.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Characters(ginContext *gin.Context) {
    list, err := chatServices.Chats.ChattedCharacters(ginContext.Request.Context(), middleware.UserID(ginContext), ginContext.Query("q"), ginContext.Query("sort"))
    if err != nil {
        response.FromError(ginContext, "chats.characters", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Get(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    detail, err := chatServices.Chats.Get(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "chats.get", err)
        return
    }

    response.OK(ginContext, "ok", detail)
}

func Delete(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    if err := chatServices.Chats.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "chats.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}

func UpdateSettings(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    body, err := chatrequest.NewSettingsRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    updated, err := chatServices.Settings.Update(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "chats.settings", err)
        return
    }

    response.OK(ginContext, "saved", updated)
}
