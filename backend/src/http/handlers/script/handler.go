package scripthandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    scriptrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/script"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var scriptService *scriptsvc.ScriptService

func Configure(configured *scriptsvc.ScriptService) { scriptService = configured }

func ListPublic(ginContext *gin.Context) {
    list, err := scriptService.ListPublic(ginContext.Request.Context(), repository.ScriptFilter{
        Query: ginContext.Query("q"), Kind: ginContext.Query("kind"), Limit: request.QueryNumber(ginContext, "limit"), Offset: request.QueryNumber(ginContext, "offset"),
    })

    if err != nil {
        response.FromError(ginContext, "scripts.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Mine(ginContext *gin.Context) {
    list, err := scriptService.ListMine(ginContext.Request.Context(), middleware.UserID(ginContext))
    if err != nil {
        response.FromError(ginContext, "scripts.mine", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Get(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    script, err := scriptService.Get(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "scripts.get", err)
        return
    }

    response.OK(ginContext, "ok", script)
}

func save(ginContext *gin.Context, id int64) {
    body, err := scriptrequest.NewScriptRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    script, err := scriptService.Save(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "scripts.save", err)
        return
    }

    if id == 0 {
        response.Created(ginContext, "created", script)
        return
    }

    response.OK(ginContext, "updated", script)
}

func Create(ginContext *gin.Context) { save(ginContext, 0) }

func Update(ginContext *gin.Context) {
    if id, ok := request.NumberParam(ginContext, "id", "id"); ok {
        save(ginContext, id)
    }
}

func Delete(ginContext *gin.Context) {
    id, ok := request.NumberParam(ginContext, "id", "id")
    if !ok {
        return
    }

    if err := scriptService.Delete(ginContext.Request.Context(), middleware.UserID(ginContext), id); err != nil {
        response.FromError(ginContext, "scripts.delete", err)
        return
    }

    response.OK(ginContext, "deleted", nil)
}

func Run(ginContext *gin.Context) {
    body, err := scriptrequest.NewRunRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    output, err := scriptService.Run(body.Input())
    if err != nil {
        response.FromError(ginContext, "scripts.run", err)
        return
    }

    response.OK(ginContext, "ok", output)
}
