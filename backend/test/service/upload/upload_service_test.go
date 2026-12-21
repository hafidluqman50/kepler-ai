package uploadsvc_test

import (
    "bytes"
    "context"
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    uploadsvc "github.com/hafidluqman50/keplerai-backend/src/service/upload"
    "image"
    "image/color"
    "image/png"
    "net/http"
    "regexp"
    "testing"
)

type memStore struct {
    key, contentType string
    body []byte
}

func (store *memStore) Put(_ context.Context, key, contentType string, body []byte) (string, error) {
    store.key, store.contentType, store.body = key, contentType, body
    return "https://storage.example/kepler-media/" + key, nil
}

func pngOf(word, headers int) []byte {
    img := image.NewRGBA(image.Rect(0, 0, word, headers))
    img.Set(0, 0, color.RGBA{255, 0, 0, 255})
    var buffer bytes.Buffer
    _ = png.Encode(&buffer, img)
    return buffer.Bytes()
}

func webpOf(word, headers int) []byte {
    bits := uint32(word-1) | uint32(headers-1)<<14
    payload := []byte("RIFF\x00\x00\x00\x00WEBPVP8L\x00\x00\x00\x00\x2f")
    payload = append(payload, byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24))
    return append(payload, make([]byte, 16)...)
}

func TestUploadService_StoresValidImageUnderUserKey(t *testing.T) {
    store := &memStore{}
    service := &uploadsvc.UploadService{Store: store}
    result, err := service.Image(context.Background(), 7, "avatar", pngOf(40, 30))
    if err != nil {
        t.Fatal(err)
    }

    if !regexp.MustCompile(`^u/7/avatar/[0-9a-f]{24}\.png$`).MatchString(result.Key) || store.contentType != "image/png" {
        t.Errorf("expected a user-scoped png key, got key %s type %s", result.Key, store.contentType)
    }

    if result.Width != 40 || result.Height != 30 || result.URL != "https://storage.example/kepler-media/"+result.Key {
        t.Errorf("expected the png size, got %+v", result)
    }

    webpResult, err := service.Image(context.Background(), 7, "cover", webpOf(1280, 720))
    if err != nil || webpResult.Width != 1280 || webpResult.Height != 720 || store.contentType != "image/webp" {
        t.Errorf("expected a 1280x720 webp, got %+v (%v)", webpResult, err)
    }
}

func TestUploadService_RefusesWhatIsNotASmallImage(t *testing.T) {
    service := &uploadsvc.UploadService{Store: &memStore{}}
    cases := map[string]struct {
        kind string
        data []byte
    }{
        "html": {"avatar", []byte("<html><script>alert(1)</script></html>")},
        "svg": {"avatar", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)},
        "empty": {"avatar", nil},
        "too big": {"avatar", make([]byte, uploadsvc.MaxBytes+1)},
        "bad kind": {"../../etc", pngOf(2, 2)},
        "truncated": {"avatar", pngOf(10, 10)[:20]},
        "huge pixels": {"cover", webpOf(5000, 100)},
    }

    for name, testCase := range cases {
        if _, err := service.Image(context.Background(), 1, testCase.kind, testCase.data); err == nil {
            t.Errorf("%s: expected an error", name)
        }
    }
}

func TestUploadService_IsDisabledWithoutStore(t *testing.T) {
    service := &uploadsvc.UploadService{}
    if _, err := service.Image(context.Background(), 1, "avatar", pngOf(2, 2)); !isStatus(err, http.StatusServiceUnavailable) {
        t.Fatalf("expected uploads disabled (503), got %v", err)
    }
}

func isStatus(err error, statusCode int) bool {
    var appError *apperr.AppError
    return errors.As(err, &appError) && appError.StatusCode == statusCode
}
