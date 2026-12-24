package chatrequest

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"

    "github.com/gin-gonic/gin"
)

type SettingsRequest struct {
    PersonaID *int64 `json:"persona_id"`
    Temperature *float64 `json:"temperature"`
    MaxTokens *int `json:"max_tokens"`
    ContextSize *int `json:"context_size"`
    TopP *float64 `json:"top_p"`
    TopK *int `json:"top_k"`
    RepetitionPenalty *float64 `json:"repetition_penalty"`
    FrequencyPenalty *float64 `json:"frequency_penalty"`
    AuthorNote *string `json:"author_note"`
    AuthorNoteDepth *int `json:"author_note_depth"`
    ReplyLength *string `json:"reply_length"`
    Reasoning *string `json:"reasoning"`
    WebTools *bool `json:"web_tools"`
    AutoMemory *bool `json:"auto_memory"`
    SceneStatus *bool `json:"scene_status"`
    OffScreen *bool `json:"off_screen"`
    NudgeAfterHours *int `json:"nudge_after_hours"`
}

func NewSettingsRequest(ginContext *gin.Context) (SettingsRequest, error) {
    var body SettingsRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body SettingsRequest) Input() chat.SettingsInput {
    return chat.SettingsInput(body)
}
