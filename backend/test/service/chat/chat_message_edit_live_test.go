package chat_test

import (
    "context"
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "net/http"
    "strings"
    "testing"
)

func statusOf(err error) int {
    var appError *apperr.AppError
    if errors.As(err, &appError) {
        return appError.StatusCode
    }

    return 0
}

func TestEditMessage_UserMessageAndPreview(t *testing.T) {
    fixture := newCompactionFixture(t, 4)
    ctx := context.Background()
    edited, err := fixture.services.Messages.Edit(ctx, fixture.user.ID, fixture.chat.ID, fixture.messages[2].ID, "  edited by the user  ")
    if err != nil || edited.Content != "edited by the user" {
        t.Fatalf("expected the user message edited and trimmed, got %q %v", edited.Content, err)
    }

    preview, err := fixture.services.Replies.Preview(ctx, fixture.user.ID, fixture.chat.ID)
    if err != nil {
        t.Fatalf("expected a preview, got %v", err)
    }

    joined := ""
    for _, message := range preview.Messages {
        joined += message.Content + "\n"
    }

    if !strings.Contains(joined, "edited by the user") || strings.Contains(joined, "message 3\n") {
        t.Fatalf("expected the edited text in the prompt, got %q", joined)
    }
}

func TestEditMessage_ReplyChangesOnlySelectedSwipe(t *testing.T) {
    fixture := newCompactionFixture(t, 2)
    ctx := context.Background()
    reply := fixture.messages[1]
    reply.Swipes = model.Swipes{{Content: "first version", Usage: model.TokenUsage{Input: 10}}, {Content: "second version", Truncated: true, Usage: model.TokenUsage{Input: 20}}}
    reply.Select(1)
    if err := fixture.database.Model(&reply).Select("content", "swipes", "swipe_index", "truncated", "usage").Updates(&reply).Error; err != nil {
        t.Fatalf("expected swipes saved, got %v", err)
    }

    edited, err := fixture.services.Messages.Edit(ctx, fixture.user.ID, fixture.chat.ID, reply.ID, "second, fixed")
    if err != nil {
        t.Fatalf("expected the reply edited, got %v", err)
    }

    if edited.Content != "second, fixed" || edited.Swipes[0].Content != "first version" || edited.Swipes[1].Content != "second, fixed" {
        t.Fatalf("expected only the selected swipe changed, got %+v", edited.Swipes)
    }

    if !edited.Truncated || edited.Usage.Input != 20 || edited.Swipes[1].Usage.Input != 20 {
        t.Fatalf("expected cut-off mark and usage kept, got truncated %v usage %+v", edited.Truncated, edited.Usage)
    }
}

func TestEditMessage_RefusesEmptyLongAndForeign(t *testing.T) {
    fixture := newCompactionFixture(t, 2)
    other := newCompactionFixture(t, 2)
    ctx := context.Background()
    if _, err := fixture.services.Messages.Edit(ctx, fixture.user.ID, fixture.chat.ID, fixture.messages[1].ID, "   "); statusOf(err) != http.StatusBadRequest {
        t.Fatalf("expected an empty reply refused, got %v", err)
    }

    if _, err := fixture.services.Messages.Edit(ctx, fixture.user.ID, fixture.chat.ID, fixture.messages[0].ID, strings.Repeat("a", chat.MaxMessageRunes+1)); statusOf(err) != http.StatusBadRequest {
        t.Fatalf("expected a long message refused, got %v", err)
    }

    if _, err := fixture.services.Messages.Edit(ctx, fixture.user.ID, fixture.chat.ID, other.messages[0].ID, "x"); statusOf(err) != http.StatusNotFound {
        t.Fatalf("expected another chat's message to be 404, got %v", err)
    }

    if _, err := fixture.services.Messages.Edit(ctx, other.user.ID, fixture.chat.ID, fixture.messages[0].ID, "x"); err == nil {
        t.Fatal("expected another user's chat refused")
    }
}

func TestEditMessage_EmptyTextKeepsImages(t *testing.T) {
    fixture := newCompactionFixture(t, 1)
    message := fixture.messages[0]
    message.Images = model.Images{"https://example.test/u/1/chat/ring.webp"}
    fixture.database.Model(&message).Select("images").Updates(&message)
    edited, err := fixture.services.Messages.Edit(context.Background(), fixture.user.ID, fixture.chat.ID, message.ID, "")
    if err != nil || edited.Content != "" || len(edited.Images) != 1 {
        t.Fatalf("expected empty text with the image kept, got %+v %v", edited, err)
    }
}
