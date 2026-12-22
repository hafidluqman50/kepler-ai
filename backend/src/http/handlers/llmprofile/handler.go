package llmprofilehandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"
    "strconv"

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

func profileID(ginContext *gin.Context) (int64, bool) {
    id, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)
    if err != nil || id <= 0 {
        response.BadRequest(ginContext, "id must be a positive integer")
        return 0, false
    }

    return id, true
}

type saveRequest struct {
    Name string `json:"name"`
    BaseURL string `json:"base_url"`
    APIKey *string `json:"api_key"`
    Model string `json:"model"`
    IsActive bool `json:"is_active"`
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
    var body saveRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    view, err := llmProfileService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, llmprofilesvc.SaveInput{
        Name: body.Name, BaseURL: body.BaseURL, APIKey: body.APIKey, Model: body.Model,
        IsActive: body.IsActive,
    })

    if err != nil {
        response.FromError(ginContext, "llm_profiles.save", err)
        return
    }

    response.OK(ginContext, "saved", view)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    if id, ok := profileID(ginContext); ok {
        save(ginContext, id)
    }
}

func Activate(ginContext *gin.Context) {
    id, ok := profileID(ginContext)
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
    id, ok := profileID(ginContext)
    if !ok {
        return
    }

    if err := llmProfileService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "llm_profiles.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}

type probeRequest struct {
    ProfileID int64 `json:"profile_id"`
    BaseURL string `json:"base_url"`
    APIKey *string `json:"api_key"`
    Model string `json:"model"`
}

func (probeRequest probeRequest) input() llmprofilesvc.ProbeInput {
    return llmprofilesvc.ProbeInput{ProfileID: probeRequest.ProfileID, BaseURL: probeRequest.BaseURL, APIKey: probeRequest.APIKey, Model: probeRequest.Model}
}

func Test(ginContext *gin.Context) {
    var body probeRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    testResult, err := connectionService.Test(ginContext.Request.Context(), middleware.UserID(ginContext), body.input())
    if err != nil {
        response.FromError(ginContext, "llm_profiles.test", err)
        return
    }

    response.OK(ginContext, "connected", testResult)
}

func Models(ginContext *gin.Context) {
    var body probeRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    ids, err := connectionService.Models(ginContext.Request.Context(), middleware.UserID(ginContext), body.input())
    if err != nil {
        response.FromError(ginContext, "llm_profiles.models", err)
        return
    }

    response.OK(ginContext, "ok", ids)
}
