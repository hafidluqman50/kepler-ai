package chatrequest

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"

    "github.com/gin-gonic/gin"
)

type MessageRequest struct {
    Content string `json:"content"`
    Images []string `json:"images"`
}

func NewMessageRequest(ginContext *gin.Context) (MessageRequest, error) {
    var body MessageRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body MessageRequest) Input() chat.SendInput {
    return chat.SendInput(body)
}
