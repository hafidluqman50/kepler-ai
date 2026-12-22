package chat_test

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "net/http"
    "testing"
)

func TestDeleteChat_RemovesOneChatAndKeepsItsFork(t *testing.T) {
    var deleted []string
    media := recordingMedia{deleted: &deleted}
    fixture := newCompactionFixture(t, 2)
    fixture = fixture.with(fixture.chatModel, media)
    ctx := context.Background()
    photo := func(name string) string { return media.PublicURL(fmt.Sprintf("u/%d/chat/%s.webp", fixture.user.ID, name)) }
    shared := model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "look", Images: model.Images{photo("shared")}}
    fixture.database.Create(&shared)
    fixture.database.Create(&model.MemoryEntry{ChatID: fixture.chat.ID, Kind: model.MemoryFact, Source: model.MemoryByUser, Content: "fact"})
    fork, err := fixture.services.Forks.Fork(ctx, fixture.user.ID, fixture.chat.ID, shared.ID)
    if err != nil {
        t.Fatalf("expected a fork, got %v", err)
    }

    fixture.database.Create(&model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleUser, Images: model.Images{photo("only")}})
    if err := fixture.services.Chats.Delete(ctx, fixture.user.ID, fixture.chat.ID); err != nil {
        t.Fatalf("expected the chat deleted, got %v", err)
    }

    if _, err := fixture.services.Chats.Get(ctx, fixture.user.ID, fixture.chat.ID); statusOf(err) != http.StatusNotFound || len(fixture.stored(t)) != 0 || len(fixture.entries(t, model.MemoryFact)) != 0 {
        t.Fatalf("expected the chat, messages and memory gone, got %v", err)
    }

    if len(deleted) != 1 || deleted[0] != photo("only") {
        t.Fatalf("expected only the unshared photo deleted, got %v", deleted)
    }

    if detail, err := fixture.services.Chats.Get(ctx, fixture.user.ID, fork.ID); err != nil || len(detail.Messages) != 3 {
        t.Fatalf("expected the fork untouched, got %d %v", len(detail.Messages), err)
    }
}

func TestDeleteChat_HidesOtherUsers(t *testing.T) {
    fixture, other := newCompactionFixture(t, 2), newCompactionFixture(t, 1)
    if err := fixture.services.Chats.Delete(context.Background(), other.user.ID, fixture.chat.ID); statusOf(err) != http.StatusNotFound || len(fixture.stored(t)) != 2 {
        t.Fatalf("expected another user's chat hidden and kept, got %v", err)
    }
}
