package personahandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	personasvc "github.com/hafidluqman50/keplerai-backend/src/service/persona"
)

var svc *personasvc.PersonaService

func Configure(s *personasvc.PersonaService) { svc = s }

type saveRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	AvatarURL   *string `json:"avatar_url"`
	IsDefault   bool    `json:"is_default"`
}

func List(c *gin.Context) {
	list, err := svc.List(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.FromError(c, "personas.list", err)
		return
	}
	response.OK(c, "ok", list)
}

func save(c *gin.Context, id int64) {
	var req saveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	persona, err := svc.Save(c.Request.Context(), middleware.UserID(c), id, personasvc.SaveInput{
		Name: req.Name, Description: req.Description, AvatarURL: req.AvatarURL, IsDefault: req.IsDefault,
	})
	if err != nil {
		response.FromError(c, "personas.save", err)
		return
	}
	response.OK(c, "saved", persona)
}

func Create(c *gin.Context) { save(c, 0) }

func Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "id must be a positive integer")
		return
	}
	save(c, id)
}

func Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "id must be a positive integer")
		return
	}
	if err := svc.Delete(c.Request.Context(), middleware.UserID(c), id); err != nil {
		response.FromError(c, "personas.delete", err)
		return
	}
	response.OK(c, "deleted", nil)
}
