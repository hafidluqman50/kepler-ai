package prompthandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"
)

var svc *promptsvc.PromptService

func Configure(s *promptsvc.PromptService) { svc = s }

type saveRequest struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	IsActive bool   `json:"is_active"`
}

type activeRequest struct {
	// ID is the prompt to use in every chat; null goes back to Kepler's default.
	ID *int64 `json:"id"`
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func List(c *gin.Context) {
	list, err := svc.List(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.FromError(c, "prompts.list", err)
		return
	}
	response.OK(c, "ok", list)
}

func save(c *gin.Context, id int64) {
	var req saveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "title and content are required")
		return
	}
	p, err := svc.Save(c.Request.Context(), middleware.UserID(c), id, promptsvc.SaveInput{Title: req.Title, Content: req.Content, IsActive: req.IsActive})
	if err != nil {
		response.FromError(c, "prompts.save", err)
		return
	}
	response.OK(c, "saved", p)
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
		response.FromError(c, "prompts.delete", err)
		return
	}
	response.OK(c, "deleted", nil)
}

// SetActive: PUT /prompts/active {id|null}
func SetActive(c *gin.Context) {
	var req activeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "id must be a number or null")
		return
	}
	if err := svc.SetActive(c.Request.Context(), middleware.UserID(c), req.ID); err != nil {
		response.FromError(c, "prompts.active", err)
		return
	}
	response.OK(c, "ok", nil)
}
