package llmprofilerequest

import (
    llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"

    "github.com/gin-gonic/gin"
)

type ProbeRequest struct {
    ProfileID int64 `json:"profile_id"`
    BaseURL string `json:"base_url"`
    APIKey *string `json:"api_key"`
    Model string `json:"model"`
}

func NewProbeRequest(ginContext *gin.Context) (ProbeRequest, error) {
    var body ProbeRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body ProbeRequest) Input() llmprofilesvc.ProbeInput {
    return llmprofilesvc.ProbeInput(body)
}
