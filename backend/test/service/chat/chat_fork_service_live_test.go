package chat_test

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "net/http"
    "testing"
    "time"
)

func TestFork_CopiesTheStoryAndLeavesTheOriginal(t *testing.T) {
    fixture := newCompactionFixture(t, 6)
    ctx := context.Background()
    reply := fixture.messages[3]
    reply.AddSwipe(model.Swipe{Content: "second version", Usage: model.TokenUsage{Input: 9, Output: 9}})
    fixture.database.Save(&reply)
    fixture.database.Exec("UPDATE chats SET nudge_after_hours = 6, author_note = 'be bold', memory_usage = '{\"input\":50}' WHERE id = ?", fixture.chat.ID)

    fork, err := fixture.services.Forks.Fork(ctx, fixture.user.ID, fixture.chat.ID, reply.ID)
    if err != nil || fork.ID == fixture.chat.ID || fork.AuthorNote != "be bold" || fork.NudgeAfterHours != 0 || fork.Title != "Fork at message 4" {
        t.Fatalf("expected a new chat with the settings and nudges off, got %+v %v", fork, err)
    }

    detail, err := fixture.services.Chats.Get(ctx, fixture.user.ID, fork.ID)
    if err != nil || len(detail.Messages) != 4 {
        t.Fatalf("expected four messages, got %d %v", len(detail.Messages), err)
    }

    last := detail.Messages[3]
    if last.Content != "second version" || len(last.Swipes) != 2 || last.ID == reply.ID || last.CreatedAt.Sub(reply.CreatedAt).Abs() > time.Millisecond {
        t.Fatalf("expected the versions and time copied, got %+v", last)
    }

    if detail.Totals.Input != 0 || detail.Totals.Output != 0 {
        t.Fatalf("expected no tokens spent by the fork, got %+v", detail.Totals)
    }

    original, _ := fixture.services.Chats.Get(ctx, fixture.user.ID, fixture.chat.ID)
    if len(original.Messages) != 6 || original.Chat.NudgeAfterHours != 6 {
        t.Fatalf("expected the original untouched, got %d messages", len(original.Messages))
    }

    chats, _ := fixture.services.Chats.List(ctx, fixture.user.ID, repository.ChatFilter{})
    if len(chats) != 2 || chats[0].Unread || chats[1].Unread {
        t.Fatalf("expected two read chats, got %+v", chats)
    }
}

func TestFork_KeepsOnlyMemoryFromBeforeTheForkPoint(t *testing.T) {
    build := func(t *testing.T) compactionFixture {
        fixture := newCompactionFixture(t, 60)
        id := func(index int) *int64 { value := fixture.messages[index].ID; return &value }
        fixture.database.Create(&[]model.MemoryEntry{
            {ChatID: fixture.chat.ID, Kind: model.MemoryChapter, Source: model.MemoryByAuto, Content: "first", FromMessage: id(0), ToMessage: id(19)},
            {ChatID: fixture.chat.ID, Kind: model.MemoryChapter, Source: model.MemoryByAuto, Content: "second", FromMessage: id(20), ToMessage: id(39), Position: 1},
            {ChatID: fixture.chat.ID, Kind: model.MemoryFact, Source: model.MemoryByAuto, Content: "auto fact"},
            {ChatID: fixture.chat.ID, Kind: model.MemoryFact, Source: model.MemoryByUser, Content: "my fact"},
        })
        fixture.database.Exec("UPDATE chats SET compacted_until = ?, memory_summary = 'my notes' WHERE id = ?", fixture.messages[39].ID, fixture.chat.ID)
        return fixture
    }

    for name, test := range map[string]struct {
        at int
        chapters, facts, covered int
    }{
        "after both chapters": {49, 2, 2, 40},
        "at the end of the first": {19, 1, 1, 20},
        "inside the second": {29, 1, 1, 20},
        "inside the first": {9, 0, 1, 0},
    } {
        t.Run(name, func(t *testing.T) {
            fixture := build(t)
            fork, err := fixture.services.Forks.Fork(context.Background(), fixture.user.ID, fixture.chat.ID, fixture.messages[test.at].ID)
            if err != nil {
                t.Fatalf("expected a fork, got %v", err)
            }

            detail, _ := fixture.services.Chats.Get(context.Background(), fixture.user.ID, fork.ID)
            chapters, facts := 0, 0
            for _, entry := range detail.Memory.Entries {
                if entry.Kind == model.MemoryFact {
                    facts++
                    continue
                }

                chapters++
                if entry.Range == "Earlier messages" {
                    t.Fatalf("expected the chapter to point at copied messages, got %+v", entry)
                }
            }

            if chapters != test.chapters || facts != test.facts || detail.Memory.CoveredMessages != test.covered || detail.Memory.Story != "my notes" {
                t.Fatalf("expected %+v, got %d chapters, %d facts, %+v", test, chapters, facts, detail.Memory)
            }
        })
    }
}

func TestFork_DropsAStoryMergedFromLaterMessages(t *testing.T) {
    fixture := newCompactionFixture(t, 40)
    fixture.database.Exec("UPDATE chats SET compacted_until = ?, memory_summary = 'knows the ending' WHERE id = ?", fixture.messages[19].ID, fixture.chat.ID)
    fork, err := fixture.services.Forks.Fork(context.Background(), fixture.user.ID, fixture.chat.ID, fixture.messages[9].ID)
    if err != nil || fork.MemorySummary != "" || fork.CompactedUntil != 0 {
        t.Fatalf("expected no story from later messages, got %q %d %v", fork.MemorySummary, fork.CompactedUntil, err)
    }
}

func TestFork_HidesOtherUsersAndUnknownMessages(t *testing.T) {
    fixture, other := newCompactionFixture(t, 2), newCompactionFixture(t, 2)
    ctx := context.Background()
    if _, err := fixture.services.Forks.Fork(ctx, other.user.ID, fixture.chat.ID, fixture.messages[0].ID); statusOf(err) != http.StatusNotFound {
        t.Fatalf("expected another user's chat hidden, got %v", err)
    }

    if _, err := fixture.services.Forks.Fork(ctx, fixture.user.ID, fixture.chat.ID, other.messages[0].ID); statusOf(err) != http.StatusNotFound {
        t.Fatalf("expected a message of another chat refused, got %v", err)
    }
}

func TestFork_KeepsASharedPhotoUntilItsLastMessageIsDeleted(t *testing.T) {
    var deleted []string
    media := recordingMedia{deleted: &deleted}
    fixture := newCompactionFixture(t, 0)
    fixture = fixture.with(fixture.chatModel, media)
    ctx := context.Background()
    photo := model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "look", Images: model.Images{media.PublicURL(fmt.Sprintf("u/%d/chat/a.webp", fixture.user.ID))}}
    fixture.database.Create(&photo)
    fork, err := fixture.services.Forks.Fork(ctx, fixture.user.ID, fixture.chat.ID, photo.ID)
    if err != nil {
        t.Fatalf("expected a fork, got %v", err)
    }

    if _, err := fixture.services.Messages.Delete(ctx, fixture.user.ID, fixture.chat.ID, photo.ID, false); err != nil || len(deleted) != 0 {
        t.Fatalf("expected the photo kept for the fork, got %v %v", deleted, err)
    }

    copied, _ := fixture.services.Chats.Get(ctx, fixture.user.ID, fork.ID)
    if _, err := fixture.services.Messages.Delete(ctx, fixture.user.ID, fork.ID, copied.Messages[0].ID, false); err != nil || len(deleted) != 1 {
        t.Fatalf("expected the photo deleted with its last message, got %v %v", deleted, err)
    }
}
