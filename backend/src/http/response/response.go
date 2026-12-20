package response

import (
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/logger"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
)

type Body struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
}

func OK(c *gin.Context, message string, data any) {
	c.JSON(200, Body{StatusCode: 200, Message: message, Data: data})
}

func Created(c *gin.Context, message string, data any) {
	c.JSON(201, Body{StatusCode: 201, Message: message, Data: data})
}

func abort(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, Body{StatusCode: code, Message: message, Data: nil})
}

func BadRequest(c *gin.Context, message string)   { abort(c, 400, message) }
func Unauthorized(c *gin.Context, message string) { abort(c, 401, message) }
func Forbidden(c *gin.Context, message string)    { abort(c, 403, message) }
func NotFound(c *gin.Context, message string)     { abort(c, 404, message) }
func Conflict(c *gin.Context, message string)     { abort(c, 409, message) }
func InternalError(c *gin.Context, message string) {
	abort(c, 500, message)
}

// FromError maps service errors to status codes and logs the unexpected ones.
func FromError(c *gin.Context, op string, err error) {
	var invalid *apperr.Invalid
	switch {
	case errors.As(err, &invalid):
		BadRequest(c, invalid.Message)
	case errors.Is(err, apperr.ErrNotFound):
		NotFound(c, "not found")
	case errors.Is(err, apperr.ErrForbidden):
		Forbidden(c, "forbidden")
	case errors.Is(err, apperr.ErrConflict):
		Conflict(c, "already exists")
	default:
		logger.L.ErrorContext(c.Request.Context(), op+": failed", slog.String("error", err.Error()))
		InternalError(c, "internal error")
	}
}
