package characterhandler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	charactersvc "github.com/hafidluqman50/keplerai-backend/src/service/character"
)

var svc *charactersvc.CharacterService

func Configure(s *charactersvc.CharacterService) { svc = s }

func idParam(c *gin.Context) (string, bool) {
	id := strings.ToLower(c.Param("id"))
	if !model.ValidUUID(id) {
		response.BadRequest(c, "id must be a UUID")
		return "", false
	}
	return id, true
}

func ListPublic(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	list, err := svc.ListPublic(c.Request.Context(), repository.CharacterFilter{
		Query: c.Query("q"), Tags: append(c.QueryArray("tags"), c.QueryArray("tag")...), Limit: limit, Offset: offset,
		// Every account confirms 18+ at sign-up, so signed-in viewers may see limitless characters.
		IncludeLimitless: middleware.UserID(c) != 0 && c.Query("rating") != "limited",
	})
	if err != nil {
		response.FromError(c, "characters.list", err)
		return
	}
	response.OK(c, "ok", list)
}

// Tags: GET /public/tags?limit= — most used tags of visible public characters.
func Tags(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := svc.PublicTags(c.Request.Context(), middleware.UserID(c) != 0, limit)
	if err != nil {
		response.FromError(c, "characters.tags", err)
		return
	}
	response.OK(c, "ok", list)
}

func Get(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	character, err := svc.Get(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		response.FromError(c, "characters.get", err)
		return
	}
	response.OK(c, "ok", character)
}

func Mine(c *gin.Context) {
	list, err := svc.ListMine(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.FromError(c, "characters.mine", err)
		return
	}
	response.OK(c, "ok", list)
}

func save(c *gin.Context, id string) {
	var req charactersvc.SaveInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	character, err := svc.Save(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		response.FromError(c, "characters.save", err)
		return
	}
	if id == "" {
		response.Created(c, "created", character)
		return
	}
	response.OK(c, "updated", character)
}

func Create(c *gin.Context) { save(c, "") }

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
		response.FromError(c, "characters.delete", err)
		return
	}
	response.OK(c, "deleted", nil)
}
