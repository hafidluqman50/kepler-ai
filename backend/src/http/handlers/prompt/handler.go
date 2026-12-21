package prompthandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"
    "strconv"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var promptService *promptsvc.PromptService

func Configure(configured *promptsvc.PromptService) { promptService = configured }

type saveRequest struct {
    Title string `json:"title" binding:"required"`
    Content string `json:"content" binding:"required"`
    IsActive bool `json:"is_active"`
}

type activeRequest struct {
    ID *int64 `json:"id"`
}

func idParam(ginContext *gin.Context) (int64, bool) {
    id, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)
    if err != nil || id <= 0 {
        response.BadRequest(ginContext, "id must be a positive integer")
        return 0, false
    }

    return id, true
}

func List(ginContext *gin.Context) {
    list, err := promptService.List(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "prompts.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func save(ginContext *gin.Context, id int64) {
    var body saveRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, "title and content are required")
        return
    }

    prompt, err := promptService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, promptsvc.SaveInput{Title: body.Title, Content: body.Content, IsActive: body.IsActive})
    if err != nil {
        response.FromError(ginContext, "prompts.save", err)
        return
    }

    response.OK(ginContext, "saved", prompt)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    if id, ok := idParam(ginContext); ok {
        save(ginContext, id)
    }
}

func Delete(ginContext *gin.Context) {
    id, ok := idParam(ginContext)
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
    var body activeRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, "id must be a number or null")
        return
    }

    if err := promptService.SetActive(ginContext.Request.Context(), middleware.UserID(ginContext), body.ID); err != nil {
        response.FromError(ginContext, "prompts.active", err)
        return
    }

    response.OK(ginContext, "ok", nil)
}
