package personahandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    personasvc "github.com/hafidluqman50/keplerai-backend/src/service/persona"
    "strconv"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var personaService *personasvc.PersonaService

func Configure(configured *personasvc.PersonaService) { personaService = configured }

type saveRequest struct {
    Name string `json:"name" binding:"required"`
    Description string `json:"description"`
    AvatarURL *string `json:"avatar_url"`
    IsDefault bool `json:"is_default"`
}

func List(ginContext *gin.Context) {
    list, err := personaService.List(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "personas.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func save(ginContext *gin.Context, id int64) {
    var body saveRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    persona, err := personaService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, personasvc.SaveInput{
        Name: body.Name, Description: body.Description, AvatarURL: body.AvatarURL, IsDefault: body.IsDefault,
    })

    if err != nil {
        response.FromError(ginContext, "personas.save", err)
        return
    }

    response.OK(ginContext, "saved", persona)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    id, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)
    if err != nil || id <= 0 {
        response.BadRequest(ginContext, "id must be a positive integer")
        return
    }

    save(ginContext, id)
}

func Delete(ginContext *gin.Context) {
    id, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)
    if err != nil || id <= 0 {
        response.BadRequest(ginContext, "id must be a positive integer")
        return
    }

    if err := personaService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "personas.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}
