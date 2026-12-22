package chatrequest

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, read-only.
var turnModes = map[string]chat.TurnMode{"send": chat.TurnReply, "regenerate": chat.TurnRegenerate, "continue": chat.TurnContinue}

type StopRequest struct {
    Kind string `json:"kind" binding:"required,oneof=send regenerate continue"`
    MessageID int64 `json:"message_id"`
    Base string `json:"base"`
    Text string `json:"text"`
    Reasoning string `json:"reasoning"`
}

func NewStopRequest(ginContext *gin.Context) (StopRequest, error) {
    var body StopRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body StopRequest) Input() chat.StopInput {
    return chat.StopInput{Turn: chat.Turn{Mode: turnModes[body.Kind], MessageID: body.MessageID, Base: body.Base}, Text: body.Text, Reasoning: body.Reasoning}
}
