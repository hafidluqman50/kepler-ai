package websearchhandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    websearchrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/websearch"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    websearchsvc "github.com/hafidluqman50/keplerai-backend/src/service/websearch"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var webSearchService *websearchsvc.WebSearchService

func Configure(configured *websearchsvc.WebSearchService) { webSearchService = configured }

func Status(ginContext *gin.Context) {
    status, err := webSearchService.Status(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "web_search.status", err)
        return
    }

    response.OK(ginContext, "ok", status)
}

func Save(ginContext *gin.Context) {
    body, err := websearchrequest.NewKeyRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, "api_key is required")
        return
    }

    status, err := webSearchService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), body.APIKey)
    if err != nil {
        response.FromError(ginContext, "web_search.save", err)
        return
    }

    response.OK(ginContext, "saved", status)
}

func Remove(ginContext *gin.Context) {
    if err := webSearchService.Remove(ginContext.Request.Context(), middleware.UserID(ginContext)); err != nil {
        response.FromError(ginContext, "web_search.remove", err)
        return
    }

    response.OK(ginContext, "removed", nil)
}

func Test(ginContext *gin.Context) {
    body, _ := websearchrequest.NewKeyRequest(ginContext)
    if err := webSearchService.Test(ginContext.Request.Context(), middleware.UserID(ginContext), body.APIKey); err != nil {
        response.FromError(ginContext, "web_search.test", err)
        return
    }

    response.OK(ginContext, "the key works", nil)
}
