package chat_test

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "net/http"
    "strconv"
    "testing"
    "time"
)

type recordingMedia struct {
    fakeMedia
    deleted *[]string
}

func (media recordingMedia) Delete(_ context.Context, objectURL string) error {
    *media.deleted = append(*media.deleted, objectURL)
    return nil
}

func (fixture compactionFixture) addChapter(t *testing.T, position, first, last int) {
    t.Helper()
    fromID, toID := fixture.messages[first-1].ID, fixture.messages[last-1].ID
    entry := model.MemoryEntry{ChatID: fixture.chat.ID, Kind: model.MemoryChapter, Source: model.MemoryByAuto, Content: "chapter", FromMessage: &fromID, ToMessage: &toID, Position: position}
    if err := fixture.database.Create(&entry).Error; err != nil {
        t.Fatalf("expected a chapter, got %v", err)
    }

    fixture.database.Model(&model.Chat{}).Where("id = ?", fixture.chat.ID).Update("compacted_until", toID)
}

func TestDeleteMessages_OneKeepsTheRestAndTotals(t *testing.T) {
    fixture := newCompactionFixture(t, 4)
    reply := fixture.messages[1]
    reply.Swipes = model.Swipes{{Content: "a", Usage: model.TokenUsage{Input: 100, Output: 10}}, {Content: "b", Usage: model.TokenUsage{Input: 110, Output: 20}}}
    reply.Select(1)
    fixture.database.Model(&reply).Select("content", "swipes", "swipe_index", "usage").Updates(&reply)

    detail, err := fixture.services.Messages.Delete(context.Background(), fixture.user.ID, fixture.chat.ID, reply.ID, false)
    if err != nil || len(detail.Messages) != 3 || detail.Messages[1].ID != fixture.messages[2].ID {
        t.Fatalf("expected only the reply deleted, got %+v %v", detail.Messages, err)
    }

    if detail.Totals.Input != 210 || detail.Totals.Output != 30 || detail.Totals.SummaryCalls != 0 {
        t.Fatalf("expected billed tokens kept in the totals, got %+v", detail.Totals)
    }
}

func TestDeleteMessages_RewindDropsChaptersThatCoverDeletedMessages(t *testing.T) {
    fixture := newCompactionFixture(t, 60)
    fixture.addChapter(t, 0, 1, 20)
    fixture.addChapter(t, 1, 21, 40)
    detail, err := fixture.services.Messages.Delete(context.Background(), fixture.user.ID, fixture.chat.ID, fixture.messages[29].ID, true)
    if err != nil || len(detail.Messages) != 29 {
        t.Fatalf("expected messages 1–29 left, got %d %v", len(detail.Messages), err)
    }

    if len(detail.Memory.Entries) != 1 || detail.Memory.Entries[0].Range != "Messages 1–20" || detail.Memory.CoveredMessages != 20 {
        t.Fatalf("expected the second chapter gone and messages 21–29 raw again, got %+v", detail.Memory)
    }
}

func TestDeleteMessages_RewindInsideTheMergedStory(t *testing.T) {
    fixture := newCompactionFixture(t, 30)
    fixture.database.Model(&model.Chat{}).Where("id = ?", fixture.chat.ID).Updates(map[string]any{"compacted_until": fixture.messages[19].ID, "memory_summary": "merged"})
    detail, err := fixture.services.Messages.Delete(context.Background(), fixture.user.ID, fixture.chat.ID, fixture.messages[9].ID, true)
    if err != nil || len(detail.Messages) != 9 || detail.Memory.CoveredMessages != 9 || detail.Memory.Story != "merged" {
        t.Fatalf("expected nine covered messages and the story kept, got %d %+v %v", len(detail.Messages), detail.Memory, err)
    }

    if row := fixture.reload(t); row.CompactedUntil >= fixture.messages[9].ID {
        t.Fatalf("expected compacted_until before the deleted message, got %d", row.CompactedUntil)
    }
}

func TestDeleteMessages_OneInsideAChapterKeepsIt(t *testing.T) {
    fixture := newCompactionFixture(t, 30)
    fixture.addChapter(t, 0, 1, 20)
    detail, err := fixture.services.Messages.Delete(context.Background(), fixture.user.ID, fixture.chat.ID, fixture.messages[0].ID, false)
    if err != nil || len(detail.Memory.Entries) != 1 || detail.Memory.Entries[0].Range != "Messages 1–19" || detail.Memory.CoveredMessages != 19 {
        t.Fatalf("expected the chapter kept over 19 messages, got %+v %v", detail.Memory, err)
    }
}

func TestDeleteMessages_DeletesOnlyOwnUploads(t *testing.T) {
    fixture := newCompactionFixture(t, 2)
    var deleted []string
    media := recordingMedia{deleted: &deleted}
    fixture = fixture.with(fixture.chatModel, media)
    own := media.PublicURL("u/" + strconv.FormatInt(fixture.user.ID, 10) + "/chat/ring.webp")
    message := fixture.messages[0]
    message.Images = model.Images{own, media.PublicURL("u/0/chat/foreign.webp")}
    fixture.database.Model(&message).Select("images").Updates(&message)
    if _, err := fixture.services.Messages.Delete(context.Background(), fixture.user.ID, fixture.chat.ID, message.ID, true); err != nil {
        t.Fatalf("expected the delete, got %v", err)
    }

    if len(deleted) != 1 || deleted[0] != own {
        t.Fatalf("expected only the own upload deleted, got %v", deleted)
    }
}

func TestDeleteMessages_RefusesForeignMessagesAndChats(t *testing.T) {
    fixture, other := newCompactionFixture(t, 2), newCompactionFixture(t, 2)
    ctx := context.Background()
    if _, err := fixture.services.Messages.Delete(ctx, fixture.user.ID, fixture.chat.ID, other.messages[0].ID, true); statusOf(err) != http.StatusNotFound {
        t.Fatalf("expected another chat's message to be 404, got %v", err)
    }

    if _, err := fixture.services.Messages.Delete(ctx, other.user.ID, fixture.chat.ID, fixture.messages[0].ID, true); err == nil {
        t.Fatal("expected another user's chat refused")
    }

    for _, owner := range []compactionFixture{fixture, other} {
        if detail, err := owner.services.Chats.Get(ctx, owner.user.ID, owner.chat.ID); err != nil || len(detail.Messages) != 2 {
            t.Fatalf("expected both chats untouched, got %d %v", len(detail.Messages), err)
        }
    }
}

func TestDeleteMessages_DiscardsASummaryOfDeletedMessages(t *testing.T) {
    fixture := newCompactionFixture(t, 40)
    fixture.provider.delay = 400 * time.Millisecond
    ctx := context.Background()
    summary := make(chan error, 1)
    go func() {
        _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false)
        summary <- err
    }()

    time.Sleep(150 * time.Millisecond)
    if _, err := fixture.services.Messages.Delete(ctx, fixture.user.ID, fixture.chat.ID, fixture.messages[4].ID, true); err != nil {
        t.Fatalf("expected the delete, got %v", err)
    }

    if err := <-summary; statusOf(err) != http.StatusConflict {
        t.Fatalf("expected the summary discarded, got %v", err)
    }

    if chapters := fixture.entries(t, model.MemoryChapter); len(chapters) != 0 || fixture.reload(t).CompactedUntil != 0 {
        t.Fatalf("expected no chapter about deleted messages, got %+v", chapters)
    }
}

func TestGet_LeavesALoneReplyThatIsNotAGreeting(t *testing.T) {
    fixture := newCompactionFixture(t, 0)
    addGreetings(t, fixture, "Greeting A", "Greeting B")
    fixture.database.Create(&model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "A model reply."})
    detail, err := fixture.services.Chats.Get(context.Background(), fixture.user.ID, fixture.chat.ID)
    if err != nil || detail.Messages[0].Content != "A model reply." || len(detail.Messages[0].Swipes) != 0 {
        t.Fatalf("expected the reply untouched, got %+v %v", detail.Messages, err)
    }
}
