package scripthandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"
)

var svc *scriptsvc.ScriptService

func Configure(s *scriptsvc.ScriptService) { svc = s }

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func ListPublic(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	list, err := svc.ListPublic(c.Request.Context(), repository.ScriptFilter{
		Query: c.Query("q"), Kind: c.Query("kind"), Limit: limit, Offset: offset,
	})
	if err != nil {
		response.FromError(c, "scripts.list", err)
		return
	}
	response.OK(c, "ok", list)
}

func Mine(c *gin.Context) {
	list, err := svc.ListMine(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.FromError(c, "scripts.mine", err)
		return
	}
	response.OK(c, "ok", list)
}

func Get(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	sc, err := svc.Get(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		response.FromError(c, "scripts.get", err)
		return
	}
	response.OK(c, "ok", sc)
}

func save(c *gin.Context, id int64) {
	var req scriptsvc.SaveInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	sc, err := svc.Save(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		response.FromError(c, "scripts.save", err)
		return
	}
	if id == 0 {
		response.Created(c, "created", sc)
		return
	}
	response.OK(c, "updated", sc)
}

func Create(c *gin.Context) { save(c, 0) }

func Update(c *gin.Context) {
	if id, ok := idParam(c); ok {
		save(c, id)
	}
}

func Delete(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := svc.Delete(c.Request.Context(), middleware.UserID(c), id); err != nil {
		response.FromError(c, "scripts.delete", err)
		return
	}
	response.OK(c, "deleted", nil)
}

// Run is the editor's "test run": unsaved code against a sample chat.
func Run(c *gin.Context) {
	var req scriptsvc.RunInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	out, err := svc.Run(req)
	if err != nil {
		response.FromError(c, "scripts.run", err)
		return
	}
	response.OK(c, "ok", out)
}
