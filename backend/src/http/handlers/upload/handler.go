package uploadhandler

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	uploadsvc "github.com/hafidluqman50/keplerai-backend/src/service/upload"
)

var svc *uploadsvc.UploadService

func Configure(s *uploadsvc.UploadService) { svc = s }

// Image handles POST /uploads: multipart field "file", form field "kind".
func Image(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, uploadsvc.MaxBytes+64<<10)
	fh, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			response.BadRequest(c, "image must be at most 4 MB")
			return
		}
		response.BadRequest(c, "send the image as multipart field \"file\"")
		return
	}
	f, err := fh.Open()
	if err != nil {
		response.BadRequest(c, "cannot read the upload")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, uploadsvc.MaxBytes+1))
	if err != nil {
		response.BadRequest(c, "cannot read the upload")
		return
	}
	res, err := svc.Image(c.Request.Context(), middleware.UserID(c), c.PostForm("kind"), data)
	if errors.Is(err, uploadsvc.ErrDisabled) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status_code": 503, "message": err.Error(), "data": nil})
		return
	}
	if err != nil {
		response.FromError(c, "uploads.image", err)
		return
	}
	response.Created(c, "uploaded", res)
}
