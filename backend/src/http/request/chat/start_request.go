package chatrequest

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "strings"

    "github.com/gin-gonic/gin"
)

type StartRequest struct {
    CharacterID string `json:"character_id" binding:"required"`
    PersonaID *int64 `json:"persona_id"`
    GreetingIndex int `json:"greeting_index"`
}

func NewStartRequest(ginContext *gin.Context) (StartRequest, error) {
    var body StartRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body StartRequest) Input() chat.StartInput {
    return chat.StartInput{CharacterID: strings.ToLower(body.CharacterID), PersonaID: body.PersonaID, GreetingIndex: body.GreetingIndex}
}
