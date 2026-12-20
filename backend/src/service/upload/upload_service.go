// Package uploadsvc stores user images (avatars, covers, script images).
package uploadsvc

// Owns: what may be uploaded (type, size, dimensions) and the object key.
// Does not own: talking to the bucket (service/external.ObjectStorage).

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // register decoders for DecodeConfig
	_ "image/jpeg"
	_ "image/png"
	"net/http"

	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
)

const (
	MaxBytes     = 4 << 20 // under Vercel's 4.5 MB request body limit
	maxDimension = 4096
)

// Kinds are the image slots the app has; they become part of the key.
var Kinds = map[string]bool{"avatar": true, "cover": true, "persona": true, "script": true}

// Store is implemented by external.ObjectStorage.
type Store interface {
	Put(ctx context.Context, key, contentType string, body []byte) (string, error)
}

// UploadService has no state of its own. Store nil means uploads are off.
type UploadService struct {
	Store Store
}

type Result struct {
	URL    string `json:"url"`
	Key    string `json:"key"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
}

// ErrDisabled is returned when no storage is configured.
var ErrDisabled = errors.New("uploads are not configured on this server")

var extByType = map[string]string{
	"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp",
}

// Image validates data as an image and stores it for the user.
func (s *UploadService) Image(ctx context.Context, userID int64, kind string, data []byte) (Result, error) {
	if s.Store == nil {
		return Result{}, ErrDisabled
	}
	if !Kinds[kind] {
		return Result{}, apperr.Invalidf("kind must be avatar, cover, persona or script")
	}
	if len(data) == 0 {
		return Result{}, apperr.Invalidf("file is empty")
	}
	if len(data) > MaxBytes {
		return Result{}, apperr.Invalidf("image must be at most 4 MB")
	}
	contentType := http.DetectContentType(data)
	ext, ok := extByType[contentType]
	if !ok {
		return Result{}, apperr.Invalidf("only PNG, JPEG, WebP or GIF images are allowed")
	}
	w, h, err := dimensions(contentType, data)
	if err != nil {
		return Result{}, apperr.Invalidf("the file is not a readable image")
	}
	if w <= 0 || h <= 0 || w > maxDimension || h > maxDimension {
		return Result{}, apperr.Invalidf("image must be at most 4096 × 4096 pixels")
	}
	key := fmt.Sprintf("u/%d/%s/%s.%s", userID, kind, randomID(), ext)
	url, err := s.Store.Put(ctx, key, contentType, data)
	if err != nil {
		return Result{}, err
	}
	return Result{URL: url, Key: key, Width: w, Height: h, Bytes: len(data)}, nil
}

func dimensions(contentType string, data []byte) (int, int, error) {
	if contentType == "image/webp" {
		return webpSize(data)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

// webpSize reads the canvas size from a WebP header (VP8, VP8L or VP8X),
// so no extra image library is needed.
func webpSize(b []byte) (int, int, error) {
	bad := errors.New("bad webp")
	if len(b) < 30 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, bad
	}
	switch string(b[12:16]) {
	case "VP8X":
		w := 1 + int(uint32(b[24])|uint32(b[25])<<8|uint32(b[26])<<16)
		h := 1 + int(uint32(b[27])|uint32(b[28])<<8|uint32(b[29])<<16)
		return w, h, nil
	case "VP8L":
		if b[20] != 0x2f {
			return 0, 0, bad
		}
		bits := binary.LittleEndian.Uint32(b[21:25])
		return int(bits&0x3fff) + 1, int((bits>>14)&0x3fff) + 1, nil
	case "VP8 ":
		if b[23] != 0x9d || b[24] != 0x01 || b[25] != 0x2a {
			return 0, 0, bad
		}
		return int(binary.LittleEndian.Uint16(b[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(b[28:30]) & 0x3fff), nil
	}
	return 0, 0, bad
}

func randomID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
