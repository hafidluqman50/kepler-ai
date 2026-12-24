package chat_test

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "io"
    "net/http"
    "net/http/httptest"
    "strings"
    "sync"
    "testing"
    "time"

    "github.com/cloudwego/eino-ext/components/model/openai"
)

type nudgeProvider struct {
    mutex sync.Mutex
    bodies []string
    fail bool
    beforeReply func()
}

func (provider *nudgeProvider) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
    raw, _ := io.ReadAll(request.Body)
    provider.mutex.Lock()
    provider.bodies = append(provider.bodies, string(raw))
    count := len(provider.bodies)
    provider.mutex.Unlock()
    if provider.beforeReply != nil {
        provider.beforeReply()
    }

    if provider.fail {
        http.Error(responseWriter, `{"error":{"message":"bad key"}}`, http.StatusUnauthorized)
        return
    }

    text, _ := json.Marshal(fmt.Sprintf("Oi! Are you just going to stand there? %d", count))
    responseWriter.Header().Set("Content-Type", "text/event-stream")
    fmt.Fprintf(responseWriter, "data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":%s},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", text)
}

func (provider *nudgeProvider) calls() int {
    provider.mutex.Lock()
    defer provider.mutex.Unlock()
    return len(provider.bodies)
}

func newNudgeFixture(t *testing.T, messageCount, afterHours, silentHours int) (compactionFixture, *nudgeProvider) {
    t.Helper()
    fixture := newCompactionFixture(t, messageCount)
    fixture.database.Exec("UPDATE chats SET nudge_after_hours = 0 WHERE id <> ?", fixture.chat.ID)
    provider := &nudgeProvider{}
    server := httptest.NewServer(provider)
    t.Cleanup(server.Close)
    chatModel, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{APIKey: "k", BaseURL: server.URL + "/v1", Model: "m"})
    if err != nil {
        t.Fatalf("expected a model, got %v", err)
    }

    fixture = fixture.with(chatModel, nil)
    fixture.silence(afterHours, silentHours)
    return fixture, provider
}

func (fixture compactionFixture) silence(afterHours, silentHours int) {
    fixture.database.Exec("UPDATE chats SET nudge_after_hours = ?, updated_at = NOW() - make_interval(hours => ?) WHERE id = ?", afterHours, silentHours, fixture.chat.ID)
    fixture.database.Exec("UPDATE chat_messages SET created_at = NOW() - make_interval(hours => ?) WHERE chat_id = ?", silentHours, fixture.chat.ID)
}

func sendNudges(t *testing.T, fixture compactionFixture) chat.NudgeReport {
    t.Helper()
    report, err := fixture.services.Nudges.Send(context.Background(), time.Now())
    if err != nil {
        t.Fatalf("expected a run, got %v", err)
    }

    return report
}

func (fixture compactionFixture) stored(t *testing.T) []model.ChatMessage {
    t.Helper()
    var messages []model.ChatMessage
    fixture.database.Where("chat_id = ?", fixture.chat.ID).Order("id").Find(&messages)
    return messages
}

func TestSendNudges_OnlyWritesInChatsLeftHanging(t *testing.T) {
    for name, test := range map[string]struct{ messages, after, silent int }{
        "setting off": {2, 0, 100},
        "too soon": {2, 24, 23},
        "user wrote last": {3, 24, 48},
        "no messages": {0, 24, 48},
    } {
        t.Run(name, func(t *testing.T) {
            fixture, provider := newNudgeFixture(t, test.messages, test.after, test.silent)
            if report := sendNudges(t, fixture); report.Written != 0 || provider.calls() != 0 {
                t.Fatalf("expected nothing written, got %+v after %d calls", report, provider.calls())
            }
        })
    }

    greeting, provider := newNudgeFixture(t, 0, 24, 48)
    greeting.database.Create(&model.ChatMessage{ChatID: greeting.chat.ID, Role: model.RoleAssistant, Content: "Hello"})
    if report := sendNudges(t, greeting); report.Written != 0 || provider.calls() != 0 {
        t.Fatalf("expected a chat with only a greeting left alone, got %+v", report)
    }
}

func TestSendNudges_LeavesOffScreenPeopleOut(t *testing.T) {
    fixture, provider := newNudgeFixture(t, 4, 24, 30)
    fixture.database.Exec("UPDATE chats SET scene_status = true, off_screen = true WHERE id = ?", fixture.chat.ID)
    fixture.database.Exec(`UPDATE chat_messages SET scene = '{"place":"Gate","off_screen":[{"name":"Talia","coming":true}]}' WHERE chat_id = ? AND role = 'assistant'`, fixture.chat.ID)
    if report := sendNudges(t, fixture); report.Written != 1 || strings.Contains(provider.bodies[0], "[Off screen]") {
        t.Fatalf("expected a message without the notes, got %+v", report)
    }
}

func TestSendNudges_WritesOncePerSilence(t *testing.T) {
    fixture, provider := newNudgeFixture(t, 4, 24, 30)
    if report := sendNudges(t, fixture); report.Written != 1 {
        t.Fatalf("expected one message, got %+v", report)
    }

    messages := fixture.stored(t)
    nudge := messages[len(messages)-1]
    if len(messages) != 5 || nudge.Role != model.RoleAssistant || nudge.SilenceHours != 30 || !strings.HasPrefix(nudge.Content, "Oi!") {
        t.Fatalf("expected a flagged character message, got %+v", nudge)
    }

    if body := provider.bodies[0]; !strings.Contains(body, "has not answered for about a day") || !strings.Contains(body, "message 4") || strings.Contains(body, "three paragraphs") {
        t.Fatalf("expected the history and the silence note without a length hint, got %s", body)
    }

    fixture.silence(24, 90)
    if report := sendNudges(t, fixture); report.Written != 0 {
        t.Fatalf("expected silence after the first message, got %+v", report)
    }

    fixture.database.Where("id = ?", nudge.ID).Delete(&model.ChatMessage{})
    if report := sendNudges(t, fixture); report.Written != 0 {
        t.Fatalf("expected a deleted message not to be written again, got %+v", report)
    }

    fixture.database.Create(&model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "sorry"})
    fixture.database.Create(&model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Hmph."})
    fixture.silence(24, 30)
    if report := sendNudges(t, fixture); report.Written != 1 {
        t.Fatalf("expected a new silence to count again, got %+v", report)
    }
}

func TestSendNudges_OverlappingRunsWriteOneMessage(t *testing.T) {
    fixture, provider := newNudgeFixture(t, 2, 6, 7)
    var runs sync.WaitGroup
    for range 4 {
        runs.Add(1)
        go func() {
            defer runs.Done()
            _, _ = fixture.services.Nudges.Send(context.Background(), time.Now())
        }()
    }

    runs.Wait()
    if messages := fixture.stored(t); len(messages) != 3 || provider.calls() != 1 {
        t.Fatalf("expected one message from one call, got %d messages and %d calls", len(messages), provider.calls())
    }
}

func TestSendNudges_DoesNotRetryAFailedProvider(t *testing.T) {
    fixture, provider := newNudgeFixture(t, 2, 24, 48)
    provider.fail = true
    if report := sendNudges(t, fixture); report.Failed != 1 {
        t.Fatalf("expected one failure, got %+v", report)
    }

    calls := provider.calls()
    if report := sendNudges(t, fixture); report != (chat.NudgeReport{}) || provider.calls() != calls {
        t.Fatalf("expected no second attempt, got %+v", report)
    }
}

func TestSendNudges_DiscardsTheMessageWhenTheUserIsBack(t *testing.T) {
    fixture, provider := newNudgeFixture(t, 2, 24, 48)
    provider.beforeReply = func() {
        fixture.database.Create(&model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "back"})
    }

    if report := sendNudges(t, fixture); report.Skipped != 1 {
        t.Fatalf("expected the message discarded, got %+v", report)
    }

    if messages := fixture.stored(t); len(messages) != 3 || messages[2].Content != "back" {
        t.Fatalf("expected only the user's message added, got %+v", messages)
    }
}

func TestNudge_IsUnreadUntilOpenedAndKeepsItsNoteOnAnotherVersion(t *testing.T) {
    fixture, provider := newNudgeFixture(t, 2, 24, 72)
    ctx := context.Background()
    unread := func() (bool, bool) {
        chats, err := fixture.services.Chats.List(ctx, fixture.user.ID, repository.ChatFilter{})
        groups, groupErr := fixture.services.Chats.ChattedCharacters(ctx, fixture.user.ID, "", "")
        if err != nil || groupErr != nil || len(chats) != 1 || len(groups) != 1 {
            t.Fatalf("expected one chat and one character, got %v %v", err, groupErr)
        }

        return chats[0].Unread, groups[0].Unread
    }

    if chatUnread, groupUnread := unread(); chatUnread || groupUnread {
        t.Fatal("expected ordinary replies not to be unread")
    }

    sendNudges(t, fixture)
    if chatUnread, groupUnread := unread(); !chatUnread || !groupUnread {
        t.Fatal("expected the message to be unread")
    }

    if _, err := fixture.services.Chats.Get(ctx, fixture.user.ID, fixture.chat.ID); err != nil {
        t.Fatalf("expected the chat, got %v", err)
    }

    if chatUnread, groupUnread := unread(); chatUnread || groupUnread {
        t.Fatal("expected opening the chat to mark it read")
    }

    message, err := fixture.services.Replies.Regenerate(ctx, fixture.user.ID, fixture.chat.ID, agent.ReplyEvents{})
    if err != nil || len(message.Swipes) != 2 || message.SilenceHours != 72 {
        t.Fatalf("expected a second version, got %+v %v", message, err)
    }

    if body := provider.bodies[1]; !strings.Contains(body, "about 3 days") || strings.Contains(body, "Oi!") {
        t.Fatalf("expected the same note without the first version, got %s", body)
    }
}

func TestUpdateSettings_KeepsTheNudgeMarks(t *testing.T) {
    fixture, _ := newNudgeFixture(t, 2, 24, 30)
    sendNudges(t, fixture)
    hours, invalid := 6, 5
    if _, err := fixture.services.Settings.Update(context.Background(), fixture.user.ID, fixture.chat.ID, chat.SettingsInput{NudgeAfterHours: &invalid}); err == nil {
        t.Fatal("expected 5 hours refused")
    }

    updated, err := fixture.services.Settings.Update(context.Background(), fixture.user.ID, fixture.chat.ID, chat.SettingsInput{NudgeAfterHours: &hours})
    if err != nil || updated.NudgeAfterHours != 6 {
        t.Fatalf("expected 6 hours saved, got %+v %v", updated.NudgeAfterHours, err)
    }

    var row model.Chat
    fixture.database.Where("id = ?", fixture.chat.ID).First(&row)
    if row.NudgedFor != fixture.messages[1].ID || row.NudgeAfterHours != 6 {
        t.Fatalf("expected the handled silence kept, got %+v", row)
    }
}
