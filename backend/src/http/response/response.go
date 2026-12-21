package response

import (
    "errors"
    "log/slog"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"

    "github.com/gin-gonic/gin"
)

type Body struct {
    StatusCode int `json:"status_code"`
    Message string `json:"message"`
    Data any `json:"data"`
}

func OK(ginContext *gin.Context, message string, payload any) {
    ginContext.JSON(200, Body{StatusCode: 200, Message: message, Data: payload})
}

func Created(ginContext *gin.Context, message string, payload any) {
    ginContext.JSON(201, Body{StatusCode: 201, Message: message, Data: payload})
}

func abort(ginContext *gin.Context, code int, message string) {
    ginContext.AbortWithStatusJSON(code, Body{StatusCode: code, Message: message, Data: nil})
}

func BadRequest(ginContext *gin.Context, message string) { abort(ginContext, 400, message) }
func Unauthorized(ginContext *gin.Context, message string) { abort(ginContext, 401, message) }
func Forbidden(ginContext *gin.Context, message string) { abort(ginContext, 403, message) }
func NotFound(ginContext *gin.Context, message string) { abort(ginContext, 404, message) }
func Conflict(ginContext *gin.Context, message string) { abort(ginContext, 409, message) }
func InternalError(ginContext *gin.Context, message string) {
    abort(ginContext, 500, message)
}

func FromError(ginContext *gin.Context, operation string, err error) {
    var appError *apperr.AppError
    if errors.As(err, &appError) {
        abort(ginContext, appError.StatusCode, appError.Message)
        return
    }

    slog.ErrorContext(ginContext.Request.Context(), operation+": failed", "error", err)
    InternalError(ginContext, "unexpected error")
}
