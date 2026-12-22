package llmprofilerequest

import (
    llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"

    "github.com/gin-gonic/gin"
)

type ProfileRequest struct {
    Name string `json:"name"`
    BaseURL string `json:"base_url"`
    APIKey *string `json:"api_key"`
    Model string `json:"model"`
    IsActive bool `json:"is_active"`
}

func NewProfileRequest(ginContext *gin.Context) (ProfileRequest, error) {
    var body ProfileRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body ProfileRequest) Input() llmprofilesvc.SaveInput {
    return llmprofilesvc.SaveInput(body)
}
