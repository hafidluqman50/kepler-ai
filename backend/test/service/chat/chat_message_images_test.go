package chat_test

import (
    "context"
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "testing"
)

type fakeMedia struct{}

func (fakeMedia) PublicURL(key string) string { return "https://media.example/kepler-media/" + key }

func (fakeMedia) Delete(context.Context, string) error { return nil }

func TestOwnImages_AcceptsOnlyTheUsersChatUploads(t *testing.T) {
    own := "https://media.example/kepler-media/u/7/chat/abc.webp"
    images, err := chat.OwnImages(fakeMedia{}, 7, []string{own})
    if err != nil || len(images) != 1 || images[0] != own {
        t.Fatalf("expected the own upload accepted, got %v (%v)", images, err)
    }

    for _, foreign := range []string{
        "https://media.example/kepler-media/u/8/chat/abc.webp",
        "https://media.example/kepler-media/u/7/avatar/abc.webp",
        "https://evil.example/u/7/chat/abc.webp",
        "https://media.example/kepler-media/u/7/chat/../8/chat/abc.webp",
        "https://media.example/kepler-media/u/7/chat/abc.webp?x=1",
    } {
        _, err := chat.OwnImages(fakeMedia{}, 7, []string{foreign})
        var appError *apperr.AppError
        if !errors.As(err, &appError) || appError.StatusCode != 400 {
            t.Fatalf("expected %s rejected with 400, got %v", foreign, err)
        }
    }
}

func TestOwnImages_CapsTheCount(t *testing.T) {
    url := "https://media.example/kepler-media/u/7/chat/a.webp"
    if _, err := chat.OwnImages(fakeMedia{}, 7, []string{url, url, url, url, url}); err == nil {
        t.Fatal("expected five images refused, got accepted")
    }

    if _, err := chat.OwnImages(nil, 7, []string{url}); err == nil {
        t.Fatal("expected images refused without storage, got accepted")
    }
}
