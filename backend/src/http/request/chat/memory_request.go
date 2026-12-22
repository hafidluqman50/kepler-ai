package chatrequest

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"

    "github.com/gin-gonic/gin"
)

type ChapterBody struct {
    ID int64 `json:"id"`
    Content string `json:"content"`
}

type FactBody struct {
    Content string `json:"content"`
    Source string `json:"source"`
}

type MemoryRequest struct {
    Story string `json:"story"`
    Chapters []ChapterBody `json:"chapters"`
    Facts []FactBody `json:"facts"`
}

func NewMemoryRequest(ginContext *gin.Context) (MemoryRequest, error) {
    var body MemoryRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body MemoryRequest) Input() chat.MemoryInput {
    input := chat.MemoryInput{Story: body.Story}
    for _, chapter := range body.Chapters {
        input.Chapters = append(input.Chapters, chat.ChapterInput(chapter))
    }

    for _, fact := range body.Facts {
        input.Facts = append(input.Facts, chat.FactInput(fact))
    }

    return input
}
