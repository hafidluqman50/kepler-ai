package prompthandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    promptrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/prompt"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var promptService *promptsvc.PromptService

func Configure(configured *promptsvc.PromptService) { promptService = configured }

func List(ginContext *gin.Context) {
    list, err := promptService.List(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "prompts.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func save(ginContext *gin.Context, id int64) {
    body, err := promptrequest.NewPromptRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, "title and content are required")
        return
    }

    prompt, err := promptService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "prompts.save", err)
        return
    }

    response.OK(ginContext, "saved", prompt)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    if id, ok := request.NumberParam(ginContext, "id", "id"); ok {
        save(ginContext, id)
    }
}

func Delete(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    if err := promptService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "prompts.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}

func SetActive(ginContext *gin.Context) {
    body, err := promptrequest.NewActiveRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, "id must be a number or null")
        return
    }

    if err := promptService.SetActive(ginContext.Request.Context(), middleware.UserID(ginContext), body.ID); err != nil {
        response.FromError(ginContext, "prompts.active", err)
        return
    }

    response.OK(ginContext, "ok", nil)
}
