package llmprofilehandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    llmprofilerequest "github.com/hafidluqman50/keplerai-backend/src/http/request/llmprofile"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var (
    llmProfileService *llmprofilesvc.LLMProfileService
    connectionService *llmprofilesvc.LLMProfileConnectionService
)

func Configure(profiles *llmprofilesvc.LLMProfileService, connections *llmprofilesvc.LLMProfileConnectionService) {
    llmProfileService, connectionService = profiles, connections
}

func List(ginContext *gin.Context) {
    list, err := llmProfileService.List(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "llm_profiles.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func save(ginContext *gin.Context, id int64) {
    body, err := llmprofilerequest.NewProfileRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    view, err := llmProfileService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "llm_profiles.save", err)
        return
    }

    response.OK(ginContext, "saved", view)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    if id, ok := request.NumberParam(ginContext, "id", "id"); ok {
        save(ginContext, id)
    }
}

func Activate(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    view, err := llmProfileService.Activate(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "llm_profiles.activate", err)
        return
    }

    response.OK(ginContext, "activated", view)
}

func Delete(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    if err := llmProfileService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "llm_profiles.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}

func Test(ginContext *gin.Context) {
    body, err := llmprofilerequest.NewProbeRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    testResult, err := connectionService.Test(ginContext.Request.Context(), middleware.UserID(ginContext), body.Input())
    if err != nil {
        response.FromError(ginContext, "llm_profiles.test", err)
        return
    }

    response.OK(ginContext, "connected", testResult)
}

func Models(ginContext *gin.Context) {
    body, err := llmprofilerequest.NewProbeRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    ids, err := connectionService.Models(ginContext.Request.Context(), middleware.UserID(ginContext), body.Input())
    if err != nil {
        response.FromError(ginContext, "llm_profiles.models", err)
        return
    }

    response.OK(ginContext, "ok", ids)
}

func Balance(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    balance, err := connectionService.Balance(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "llm_profiles.balance", err)
        return
    }

    response.OK(ginContext, "ok", balance)
}
