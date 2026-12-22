package scriptrequest

import (
    "github.com/hafidluqman50/keplerai-backend/src/scripting"
    scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"

    "github.com/gin-gonic/gin"
)

type RunRequest struct {
    Code string `json:"code"`
    MessageDepth int `json:"message_depth"`
    CharName string `json:"char_name"`
    UserName string `json:"user_name"`
    Personality string `json:"personality"`
    Scenario string `json:"scenario"`
    Messages []scripting.Message `json:"messages"`
}

func NewRunRequest(ginContext *gin.Context) (RunRequest, error) {
    var body RunRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body RunRequest) Input() scriptsvc.RunInput {
    return scriptsvc.RunInput(body)
}
