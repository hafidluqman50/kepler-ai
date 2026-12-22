package promptrequest

import (
    promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"

    "github.com/gin-gonic/gin"
)

type PromptRequest struct {
    Title string `json:"title" binding:"required"`
    Content string `json:"content" binding:"required"`
    IsActive bool `json:"is_active"`
}

func NewPromptRequest(ginContext *gin.Context) (PromptRequest, error) {
    var body PromptRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body PromptRequest) Input() promptsvc.SaveInput {
    return promptsvc.SaveInput(body)
}
