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
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "image"
    _ "image/gif"
    _ "image/jpeg"
    _ "image/png"
    "net/http"
)

const (
    MaxBytes = 4 << 20
    maxDimension = 4096
)

// Tier: per-process, read-only.
var Kinds = map[string]bool{"avatar": true, "cover": true, "persona": true, "script": true, "chat": true}

type Store interface {
    Put(ctx context.Context, key, contentType string, body []byte) (string, error)
}

type UploadService struct {
    Store Store
}

type Result struct {
    URL string `json:"url"`
    Key string `json:"key"`
    Width int `json:"width"`
    Height int `json:"height"`
    Bytes int `json:"bytes"`
}

// Tier: per-process, read-only.
var extByType = map[string]string{
    "image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp",
}

func (service *UploadService) Image(ctx context.Context, userID int64, kind string, payload []byte) (Result, error) {
    if service.Store == nil {
        return Result{}, &apperr.AppError{Message: "upload: uploads are not configured on this server", StatusCode: http.StatusServiceUnavailable}
    }

    if !Kinds[kind] {
        return Result{}, &apperr.AppError{Message: "upload: kind must be avatar, cover, persona or script", StatusCode: http.StatusBadRequest}
    }

    if len(payload) == 0 {
        return Result{}, &apperr.AppError{Message: "upload: file is empty", StatusCode: http.StatusBadRequest}
    }

    if len(payload) > MaxBytes {
        return Result{}, &apperr.AppError{Message: "upload: image must be at most 4 MB", StatusCode: http.StatusBadRequest}
    }

    contentType := http.DetectContentType(payload)
    extension, ok := extByType[contentType]
    if !ok {
        return Result{}, &apperr.AppError{Message: "upload: only PNG, JPEG, WebP or GIF images are allowed", StatusCode: http.StatusBadRequest}
    }

    width, height, err := dimensions(contentType, payload)
    if err != nil {
        return Result{}, &apperr.AppError{Message: "upload: the file is not a readable image", StatusCode: http.StatusBadRequest}
    }

    if width <= 0 || height <= 0 || width > maxDimension || height > maxDimension {
        return Result{}, &apperr.AppError{Message: "upload: image must be at most 4096 × 4096 pixels", StatusCode: http.StatusBadRequest}
    }

    key := fmt.Sprintf("u/%d/%s/%s.%s", userID, kind, randomID(), extension)
    url, err := service.Store.Put(ctx, key, contentType, payload)
    if err != nil {
        return Result{}, err
    }

    return Result{URL: url, Key: key, Width: width, Height: height, Bytes: len(payload)}, nil
}

func dimensions(contentType string, payload []byte) (int, int, error) {
    if contentType == "image/webp" {
        return webpSize(payload)
    }

    imageConfig, _, err := image.DecodeConfig(bytes.NewReader(payload))
    if err != nil {
        return 0, 0, err
    }

    return imageConfig.Width, imageConfig.Height, nil
}

func webpSize(payload []byte) (int, int, error) {
    bad := errors.New("bad webp")
    if len(payload) < 30 || string(payload[0:4]) != "RIFF" || string(payload[8:12]) != "WEBP" {
        return 0, 0, bad
    }

    switch string(payload[12:16]) {
    case "VP8X":
        width := 1 + int(uint32(payload[24])|uint32(payload[25])<<8|uint32(payload[26])<<16)
        height := 1 + int(uint32(payload[27])|uint32(payload[28])<<8|uint32(payload[29])<<16)
        return width, height, nil
    case "VP8L":
        if payload[20] != 0x2f {
            return 0, 0, bad
        }

        bits := binary.LittleEndian.Uint32(payload[21:25])
        return int(bits&0x3fff) + 1, int((bits>>14)&0x3fff) + 1, nil
    case "VP8 ":
        if payload[23] != 0x9d || payload[24] != 0x01 || payload[25] != 0x2a {
            return 0, 0, bad
        }

        return int(binary.LittleEndian.Uint16(payload[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(payload[28:30]) & 0x3fff), nil
    }

    return 0, 0, bad
}

func randomID() string {
    var randomBytes [12]byte
    _, _ = rand.Read(randomBytes[:])
    return hex.EncodeToString(randomBytes[:])
}
