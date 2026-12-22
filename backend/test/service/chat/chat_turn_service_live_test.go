package chat_test

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "net/http"
    "testing"
)

func TestStop_KeepsTheTextOnceForANewReply(t *testing.T) {
    fixture := newCompactionFixture(t, 3)
    ctx := context.Background()
    asked := fixture.messages[2]
    detail, err := fixture.services.Turns.Stop(ctx, fixture.user.ID, fixture.chat.ID, chat.StopInput{Text: "She raises her sw", Reasoning: "angry"})
    if err != nil || len(detail.Messages) != 4 {
        t.Fatalf("expected the partial reply saved, got %d messages %v", len(detail.Messages), err)
    }

    kept := detail.Messages[3]
    if kept.Role != model.RoleAssistant || kept.Content != "She raises her sw" || kept.Reasoning != "angry" || !kept.Truncated {
        t.Fatalf("expected the text marked cut off, got %+v", kept)
    }

    _, err = fixture.services.Turns.Save(ctx, fixture.chat.ID, chat.Turn{MessageID: asked.ID, Base: asked.Content}, agent.ReplyResult{Text: "The full reply nobody saw."})
    if statusOf(err) != http.StatusConflict {
        t.Fatalf("expected the late reply dropped, got %v", err)
    }

    again, err := fixture.services.Turns.Stop(ctx, fixture.user.ID, fixture.chat.ID, chat.StopInput{Text: "again"})
    if err != nil || len(again.Messages) != 4 || again.Messages[3].Content != kept.Content {
        t.Fatalf("expected a second stop to change nothing, got %+v %v", again.Messages, err)
    }
}

func TestStop_AddsAVersionOrExtendsTheReply(t *testing.T) {
    fixture := newCompactionFixture(t, 2)
    ctx := context.Background()
    last := fixture.messages[1]
    detail, err := fixture.services.Turns.Stop(ctx, fixture.user.ID, fixture.chat.ID, chat.StopInput{Turn: chat.Turn{Mode: chat.TurnRegenerate, MessageID: last.ID, Base: last.Content}, Text: "Another vers"})
    if err != nil || len(detail.Messages) != 2 || len(detail.Messages[1].Swipes) != 2 || detail.Messages[1].Content != "Another vers" {
        t.Fatalf("expected a second version, got %+v %v", detail.Messages, err)
    }

    extend := chat.StopInput{Turn: chat.Turn{Mode: chat.TurnContinue, MessageID: last.ID, Base: "Another vers"}, Text: "ion."}
    detail, err = fixture.services.Turns.Stop(ctx, fixture.user.ID, fixture.chat.ID, extend)
    if err != nil || detail.Messages[1].Content != "Another vers ion." || len(detail.Messages[1].Swipes) != 2 {
        t.Fatalf("expected the version extended, got %+v %v", detail.Messages[1], err)
    }

    if detail, _ = fixture.services.Turns.Stop(ctx, fixture.user.ID, fixture.chat.ID, extend); detail.Messages[1].Content != "Another vers ion." {
        t.Fatalf("expected the same turn saved once, got %q", detail.Messages[1].Content)
    }
}

func TestStop_RefusesEmptyTextAndOtherUsers(t *testing.T) {
    fixture, other := newCompactionFixture(t, 1), newCompactionFixture(t, 1)
    ctx := context.Background()
    if _, err := fixture.services.Turns.Stop(ctx, fixture.user.ID, fixture.chat.ID, chat.StopInput{Text: "  "}); statusOf(err) != http.StatusBadRequest {
        t.Fatalf("expected empty text refused, got %v", err)
    }

    if _, err := fixture.services.Turns.Stop(ctx, other.user.ID, fixture.chat.ID, chat.StopInput{Text: "x"}); statusOf(err) != http.StatusNotFound {
        t.Fatalf("expected another user's chat hidden, got %v", err)
    }
}

func TestReply_SavesWhatWasWrittenWhenTheReaderLeaves(t *testing.T) {
    fixture, _ := newNudgeFixture(t, 2, 0, 0)
    ctx, leave := context.WithCancel(context.Background())
    _, _ = fixture.services.Replies.Reply(ctx, fixture.user.ID, fixture.chat.ID, chat.SendInput{Content: "Hey"}, agent.ReplyEvents{OnDelta: func(agent.Delta) error {
        leave()
        return ctx.Err()
    }})

    messages := fixture.stored(t)
    if len(messages) != 4 || !messages[3].Truncated || messages[3].Content == "" {
        t.Fatalf("expected the partial reply saved, got %+v", messages)
    }
}
