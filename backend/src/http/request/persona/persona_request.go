package personarequest

import (
    personasvc "github.com/hafidluqman50/keplerai-backend/src/service/persona"

    "github.com/gin-gonic/gin"
)

type PersonaRequest struct {
    Name string `json:"name" binding:"required"`
    Description string `json:"description"`
    AvatarURL *string `json:"avatar_url"`
    IsDefault bool `json:"is_default"`
}

func NewPersonaRequest(ginContext *gin.Context) (PersonaRequest, error) {
    var body PersonaRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body PersonaRequest) Input() personasvc.SaveInput {
    return personasvc.SaveInput(body)
}
