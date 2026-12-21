package uploadhandler

import (
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    uploadsvc "github.com/hafidluqman50/keplerai-backend/src/service/upload"
    "io"
    "net/http"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var uploadService *uploadsvc.UploadService

func Configure(configured *uploadsvc.UploadService) { uploadService = configured }

func Image(ginContext *gin.Context) {
    ginContext.Request.Body = http.MaxBytesReader(ginContext.Writer, ginContext.Request.Body, uploadsvc.MaxBytes+64<<10)
    fileHeader, err := ginContext.FormFile("file")
    if err != nil {
        var tooBig *http.MaxBytesError
        if errors.As(err, &tooBig) {
            response.BadRequest(ginContext, "image must be at most 4 MB")
            return
        }

        response.BadRequest(ginContext, "send the image as multipart field \"file\"")
        return
    }

    file, err := fileHeader.Open()
    if err != nil {
        response.BadRequest(ginContext, "cannot read the upload")
        return
    }

    defer file.Close()
    payload, err := io.ReadAll(io.LimitReader(file, uploadsvc.MaxBytes+1))
    if err != nil {
        response.BadRequest(ginContext, "cannot read the upload")
        return
    }

    result, err := uploadService.Image(ginContext.Request.Context(), middleware.UserID(ginContext), ginContext.PostForm("kind"), payload)
    if err != nil {
        response.FromError(ginContext, "uploads.image", err)
        return
    }

    response.Created(ginContext, "uploaded", result)
}
