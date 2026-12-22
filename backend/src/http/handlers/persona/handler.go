package personahandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    personarequest "github.com/hafidluqman50/keplerai-backend/src/http/request/persona"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    personasvc "github.com/hafidluqman50/keplerai-backend/src/service/persona"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var personaService *personasvc.PersonaService

func Configure(configured *personasvc.PersonaService) { personaService = configured }

func List(ginContext *gin.Context) {
    list, err := personaService.List(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "personas.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func save(ginContext *gin.Context, id int64) {
    body, err := personarequest.NewPersonaRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    persona, err := personaService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "personas.save", err)
        return
    }

    response.OK(ginContext, "saved", persona)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    save(ginContext, id)
}

func Delete(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    if err := personaService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "personas.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}
