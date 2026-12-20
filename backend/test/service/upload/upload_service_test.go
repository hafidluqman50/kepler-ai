package uploadsvc_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"regexp"
	"testing"

	uploadsvc "github.com/hafidluqman50/keplerai-backend/src/service/upload"
)

type memStore struct {
	key, contentType string
	body             []byte
}

func (m *memStore) Put(_ context.Context, key, ct string, body []byte) (string, error) {
	m.key, m.contentType, m.body = key, ct, body
	return "https://storage.example/kepler-media/" + key, nil
}

func pngOf(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// Smallest valid lossless WebP header (1×1) followed by padding.
func webpOf(w, h int) []byte {
	bits := uint32(w-1) | uint32(h-1)<<14
	b := []byte("RIFF\x00\x00\x00\x00WEBPVP8L\x00\x00\x00\x00\x2f")
	b = append(b, byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24))
	return append(b, make([]byte, 16)...)
}

func TestStoresValidImageUnderUserKey(t *testing.T) {
	st := &memStore{}
	svc := &uploadsvc.UploadService{Store: st}
	res, err := svc.Image(context.Background(), 7, "avatar", pngOf(40, 30))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^u/7/avatar/[0-9a-f]{24}\.png$`).MatchString(res.Key) || st.contentType != "image/png" {
		t.Errorf("key %s type %s", res.Key, st.contentType)
	}
	if res.Width != 40 || res.Height != 30 || res.URL != "https://storage.example/kepler-media/"+res.Key {
		t.Errorf("result %+v", res)
	}
	w, err := svc.Image(context.Background(), 7, "cover", webpOf(1280, 720))
	if err != nil || w.Width != 1280 || w.Height != 720 || st.contentType != "image/webp" {
		t.Errorf("webp: %+v %v", w, err)
	}
}

func TestRefusesWhatIsNotASmallImage(t *testing.T) {
	svc := &uploadsvc.UploadService{Store: &memStore{}}
	cases := map[string]struct {
		kind string
		data []byte
	}{
		"html":        {"avatar", []byte("<html><script>alert(1)</script></html>")},
		"svg":         {"avatar", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)},
		"empty":       {"avatar", nil},
		"too big":     {"avatar", make([]byte, uploadsvc.MaxBytes+1)},
		"bad kind":    {"../../etc", pngOf(2, 2)},
		"truncated":   {"avatar", pngOf(10, 10)[:20]},
		"huge pixels": {"cover", webpOf(5000, 100)},
	}
	for name, c := range cases {
		if _, err := svc.Image(context.Background(), 1, c.kind, c.data); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDisabledWithoutStore(t *testing.T) {
	svc := &uploadsvc.UploadService{}
	if _, err := svc.Image(context.Background(), 1, "avatar", pngOf(2, 2)); !errors.Is(err, uploadsvc.ErrDisabled) {
		t.Fatalf("got %v", err)
	}
}
