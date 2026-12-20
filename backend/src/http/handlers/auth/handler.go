package authhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	authsvc "github.com/hafidluqman50/keplerai-backend/src/service/auth"
)

var svc *authsvc.AuthService

func Configure(s *authsvc.AuthService) { svc = s }

type registerRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email"    binding:"required"`
	Password string `json:"password" binding:"required"`
	IsAdult  bool   `json:"is_adult"`
}

func Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	session, err := svc.Register(c.Request.Context(), authsvc.RegisterInput{
		Username: req.Username, Email: req.Email, Password: req.Password, IsAdult: req.IsAdult,
	})
	if err != nil {
		response.FromError(c, "register", err)
		return
	}
	response.Created(c, "registered", session)
}

type loginRequest struct {
	Email    string `json:"email"    binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	session, err := svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.FromError(c, "login", err)
		return
	}
	response.OK(c, "signed in", session)
}

func Me(c *gin.Context) {
	user, err := svc.Me(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.FromError(c, "me", err)
		return
	}
	response.OK(c, "ok", user)
}
