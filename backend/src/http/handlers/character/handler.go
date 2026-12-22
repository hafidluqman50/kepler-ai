package characterhandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    characterrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/character"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    charactersvc "github.com/hafidluqman50/keplerai-backend/src/service/character"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var characterService *charactersvc.CharacterService

func Configure(configured *charactersvc.CharacterService) { characterService = configured }

func ListPublic(ginContext *gin.Context) {
    list, err := characterService.ListPublic(ginContext.Request.Context(), repository.CharacterFilter{
        Query: ginContext.Query("q"), Tags: append(ginContext.QueryArray("tags"), ginContext.QueryArray("tag")...), Limit: request.QueryNumber(ginContext, "limit"), Offset: request.QueryNumber(ginContext, "offset"),
        IncludeLimitless: middleware.UserID(ginContext) != 0 && ginContext.Query("rating") != "limited",
    })

    if err != nil {
        response.FromError(ginContext, "characters.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Tags(ginContext *gin.Context) {
    list, err := characterService.PublicTags(ginContext.Request.Context(), middleware.UserID(ginContext) != 0, request.QueryNumber(ginContext, "limit"))
    if err != nil {
        response.FromError(ginContext, "characters.tags", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Get(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    character, err := characterService.Get(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "characters.get", err)
        return
    }

    response.OK(ginContext, "ok", character)
}

func Mine(ginContext *gin.Context) {
    list, err := characterService.ListMine(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "characters.mine", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func save(ginContext *gin.Context, id string) {
    body, err := characterrequest.NewCharacterRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    character, err := characterService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "characters.save", err)
        return
    }

    if id == "" {
        response.Created(ginContext, "created", character)
        return
    }

    response.OK(ginContext, "updated", character)
}

func Create(ginContext *gin.Context) { save(ginContext, "") }

func Update(ginContext *gin.Context) {
    if id, ok := request.UUIDParam(ginContext, "id"); ok {
        save(ginContext, id)
    }
}

func Delete(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    if err := characterService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "characters.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}
