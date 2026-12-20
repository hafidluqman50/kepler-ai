package llmprofilehandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"
)

var svc *llmprofilesvc.LLMProfileService

func Configure(s *llmprofilesvc.LLMProfileService) { svc = s }

func profileID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

// saveRequest: omit api_key to keep the stored one, send "" to remove it.
type saveRequest struct {
	Name         string  `json:"name"`
	BaseURL      string  `json:"base_url"`
	APIKey       *string `json:"api_key"`
	Model        string  `json:"model"`
	CustomPrompt string  `json:"custom_prompt"`
	IsActive     bool    `json:"is_active"`
}

func List(c *gin.Context) {
	list, err := svc.List(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.FromError(c, "llm_profiles.list", err)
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
	p, err := svc.Save(c.Request.Context(), middleware.UserID(c), id, llmprofilesvc.SaveInput{
		Name: req.Name, BaseURL: req.BaseURL, APIKey: req.APIKey, Model: req.Model,
		CustomPrompt: req.CustomPrompt, IsActive: req.IsActive,
	})
	if err != nil {
		response.FromError(c, "llm_profiles.save", err)
		return
	}
	response.OK(c, "saved", p)
}

func Create(c *gin.Context) { save(c, 0) }

func Update(c *gin.Context) {
	if id, ok := profileID(c); ok {
		save(c, id)
	}
}

func Activate(c *gin.Context) {
	id, ok := profileID(c)
	if !ok {
		return
	}
	p, err := svc.Activate(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		response.FromError(c, "llm_profiles.activate", err)
		return
	}
	response.OK(c, "activated", p)
}

func Delete(c *gin.Context) {
	id, ok := profileID(c)
	if !ok {
		return
	}
	if err := svc.Delete(c.Request.Context(), middleware.UserID(c), id); err != nil {
		response.FromError(c, "llm_profiles.delete", err)
		return
	}
	response.OK(c, "deleted", nil)
}

// probeRequest: profile_id with no api_key reuses that profile's stored key.
type probeRequest struct {
	ProfileID int64   `json:"profile_id"`
	BaseURL   string  `json:"base_url"`
	APIKey    *string `json:"api_key"`
	Model     string  `json:"model"`
}

func (r probeRequest) input() llmprofilesvc.ProbeInput {
	return llmprofilesvc.ProbeInput{ProfileID: r.ProfileID, BaseURL: r.BaseURL, APIKey: r.APIKey, Model: r.Model}
}

func Test(c *gin.Context) {
	var req probeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	res, err := svc.Test(c.Request.Context(), middleware.UserID(c), req.input())
	if err != nil {
		response.FromError(c, "llm_profiles.test", err)
		return
	}
	response.OK(c, "connected", res)
}

func Models(c *gin.Context) {
	var req probeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	ids, err := svc.Models(c.Request.Context(), middleware.UserID(c), req.input())
	if err != nil {
		response.FromError(c, "llm_profiles.models", err)
		return
	}
	response.OK(c, "ok", ids)
}
