package chat_test

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/http/httptest"
    "os"
    "slices"
    "strings"
    "sync"
    "testing"
    "time"

    "github.com/cloudwego/eino-ext/components/model/openai"
    einomodel "github.com/cloudwego/eino/components/model"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

type summaryProvider struct {
    mutex sync.Mutex
    requests []string
    replies []string
    maxTokens []int
    finish []string
    refuseLimit bool
    efforts []string
    streamed string
    notesDuringStream int
    refuseEffort bool
    fail bool
    delay time.Duration
}

func (provider *summaryProvider) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
    var body struct {
        Messages []struct {
            Content string `json:"content"`
        } `json:"messages"`
        MaxTokens int `json:"max_tokens"`
        Effort string `json:"reasoning_effort"`
        Stream bool `json:"stream"`
    }

    _ = json.NewDecoder(request.Body).Decode(&body)
    if body.Stream && provider.streamed != "" {
        time.Sleep(300 * time.Millisecond)
        provider.mutex.Lock()
        provider.notesDuringStream = len(provider.requests)
        provider.mutex.Unlock()
        text, _ := json.Marshal(provider.streamed)
        responseWriter.Header().Set("Content-Type", "text/event-stream")
        fmt.Fprintf(responseWriter, "data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":%s},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", text)
        return
    }

    provider.mutex.Lock()
    sent := ""
    if len(body.Messages) > 1 {
        sent = body.Messages[1].Content
    }

    provider.requests = append(provider.requests, sent)
    reply := `{"chapter":"Raka and Mira talked at the gate.","facts":["Raka owes Mira a ring","raka owes mira a ring"]}`
    if strings.HasPrefix(sent, "Existing story so far") {
        reply = `{"story":"Merged story."}`
    }

    if index := len(provider.requests) - 1; index < len(provider.replies) {
        reply = provider.replies[index]
    }

    provider.maxTokens = append(provider.maxTokens, body.MaxTokens)
    provider.efforts = append(provider.efforts, body.Effort)
    finish := "stop"
    if index := len(provider.requests) - 1; index < len(provider.finish) {
        finish = provider.finish[index]
    }

    refused := (provider.refuseLimit && body.MaxTokens > 0) || (provider.refuseEffort && body.Effort != "")
    fail, delay := provider.fail, provider.delay
    provider.mutex.Unlock()
    time.Sleep(delay)
    if fail {
        http.Error(responseWriter, `{"error":{"message":"upstream down"}}`, http.StatusBadGateway)
        return
    }

    if refused {
        http.Error(responseWriter, `{"error":{"message":"max_tokens is too large"}}`, http.StatusBadRequest)
        return
    }

    raw, _ := json.Marshal(reply)
    responseWriter.Header().Set("Content-Type", "application/json")
    fmt.Fprintf(responseWriter, `{"id":"x","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":%s},"finish_reason":%q}],"usage":{"prompt_tokens":500,"completion_tokens":60,"total_tokens":560}}`, raw, finish)
}

type fixedLLM struct {
    replyModel external.ReplyModel
    sessions *[]string
}

func (source fixedLLM) Active(_ context.Context, _ int64, sessionID string) (external.ReplyModel, error) {
    *source.sessions = append(*source.sessions, sessionID)
    return source.replyModel, nil
}

type noWeb struct{}

func (noWeb) Client(context.Context, int64) (*external.TavilyService, bool, error) {
    return nil, false, nil
}

type compactionFixture struct {
    services *chat.Services
    repositories *repository.Registry
    chatModel einomodel.ToolCallingChatModel
    sessions *[]string
    database *gorm.DB
    provider *summaryProvider
    user model.User
    chat model.Chat
    messages []model.ChatMessage
}

func newCompactionFixture(t *testing.T, messageCount int) compactionFixture {
    t.Helper()
    databaseURL := os.Getenv("TEST_DATABASE_URL")
    if databaseURL == "" {
        t.Skip("TEST_DATABASE_URL not set")
    }

    database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
    if err != nil {
        t.Fatalf("expected a database connection, got %v", err)
    }

    ctx := context.Background()
    repositories := repository.NewRegistry(database)
    stamp := time.Now().UnixNano()
    user := model.User{Username: fmt.Sprintf("mc_%d", stamp%1_000_000_000), Email: fmt.Sprintf("mc%d@test.local", stamp), PasswordHash: "x", IsAdult: true}
    if err := repositories.User.Create(ctx, &user); err != nil {
        t.Fatalf("expected a test user, got %v", err)
    }

    t.Cleanup(func() { database.Exec("DELETE FROM users WHERE id = ?", user.ID) })
    character := model.Character{CreatorID: user.ID, Name: "Mira", ContentRating: "limited", Tags: []string{}}
    if err := database.Create(&character).Error; err != nil {
        t.Fatalf("expected a character, got %v", err)
    }

    chatRow := model.Chat{UserID: user.ID, CharacterID: character.ID, Title: "Mira", ContextSize: 32000, MaxTokens: 600, Reasoning: "off", ReplyLength: "medium", AutoMemory: true}
    if err := repositories.Chat.Create(ctx, &chatRow); err != nil {
        t.Fatalf("expected a chat, got %v", err)
    }

    var messages []model.ChatMessage
    for index := 0; index < messageCount; index++ {
        message := model.ChatMessage{ChatID: chatRow.ID, Role: model.RoleUser, Content: fmt.Sprintf("message %d\n", index+1) + strings.Repeat("word ", 480)}
        if index%2 == 1 {
            message.Role = model.RoleAssistant
        }

        if err := repositories.Chat.AddMessage(ctx, &message); err != nil {
            t.Fatalf("expected a message, got %v", err)
        }

        messages = append(messages, message)
    }

    provider := &summaryProvider{}
    server := httptest.NewServer(provider)
    t.Cleanup(server.Close)
    chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{APIKey: "k", BaseURL: server.URL + "/v1", Model: "m"})
    if err != nil {
        t.Fatalf("expected a model, got %v", err)
    }

    fixture := compactionFixture{repositories: repositories, database: database, provider: provider, user: user, chat: chatRow, messages: messages}
    return fixture.with(chatModel, nil)
}

func (fixture compactionFixture) with(chatModel einomodel.ToolCallingChatModel, media chat.MediaSource) compactionFixture {
    fixture.chatModel, fixture.sessions = chatModel, &[]string{}
    fixture.services = chat.NewServices(chat.Dependencies{
        Repos: fixture.repositories, Transactions: &repository.Transactions{DB: fixture.database},
        LLM: fixedLLM{external.ReplyModel{Model: chatModel, ThinksByDefault: true}, fixture.sessions}, Web: noWeb{}, Media: media,
    })
    return fixture
}

func (fixture compactionFixture) entries(t *testing.T, kind string) []model.MemoryEntry {
    t.Helper()
    var entries []model.MemoryEntry
    fixture.database.Where("chat_id = ? AND kind = ?", fixture.chat.ID, kind).Order("position").Find(&entries)
    return entries
}

func (fixture compactionFixture) reload(t *testing.T) model.Chat {
    t.Helper()
    var row model.Chat
    fixture.database.Where("id = ?", fixture.chat.ID).First(&row)
    return row
}

func TestCompact_SummarizesOldestTwentyAndKeepsTwentyRaw(t *testing.T) {
    fixture := newCompactionFixture(t, 45)
    ctx := context.Background()
    if due, _ := fixture.services.Memory.AfterReply(ctx, fixture.user.ID, fixture.chat.ID); !due {
        t.Fatal("expected compaction due at 45 uncovered messages")
    }

    state, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false)
    if err != nil {
        t.Fatalf("expected a compaction, got %v", err)
    }

    chapters, facts := fixture.entries(t, model.MemoryChapter), fixture.entries(t, model.MemoryFact)
    if len(chapters) != 1 || *chapters[0].FromMessage != fixture.messages[0].ID || *chapters[0].ToMessage != fixture.messages[19].ID {
        t.Fatalf("expected one chapter over messages 1–20, got %+v", chapters)
    }

    if len(facts) != 1 || facts[0].Source != model.MemoryByAuto {
        t.Fatalf("expected one deduplicated auto fact, got %+v", facts)
    }

    row := fixture.reload(t)
    if row.CompactedUntil != fixture.messages[19].ID || row.MemoryUsage.Calls != 1 || row.MemoryUsage.Input != 500 {
        t.Fatalf("expected compacted_until and summary usage saved, got %d %+v", row.CompactedUntil, row.MemoryUsage)
    }

    labelled := false
    for _, entry := range state.Entries {
        labelled = labelled || (entry.Kind == model.MemoryChapter && entry.Range == "Messages 1–20")
    }

    if state.CoveredMessages != 20 || state.MemoryDue || !labelled {
        t.Fatalf("expected 20 covered, not due, ranges labelled, got %+v", state)
    }

    request := fixture.provider.requests[0]
    if !strings.Contains(request, "User: message 1\n") || !strings.Contains(request, "Mira: message 20\n") || strings.Contains(request, "message 21\n") {
        t.Fatalf("expected messages 1–20 with speaker names, got %q", request)
    }

    detail, err := fixture.services.Replies.Preview(ctx, fixture.user.ID, fixture.chat.ID)
    if err != nil {
        t.Fatalf("expected a preview, got %v", err)
    }

    if detail.CoveredMessages != 20 || strings.Contains(detail.Messages[1].Content, "message 1\n") || !strings.Contains(detail.Messages[0].Content, "Raka and Mira talked at the gate.") {
        t.Fatalf("expected covered messages left out and the chapter in the system message, got %d", detail.CoveredMessages)
    }
}

func TestCompact_ConcurrentCallsWriteOneChapter(t *testing.T) {
    fixture := newCompactionFixture(t, 40)
    fixture.provider.delay = 200 * time.Millisecond
    var group sync.WaitGroup
    for range 2 {
        group.Add(1)
        go func() {
            defer group.Done()
            _, _ = fixture.services.Memory.Compact(context.Background(), fixture.user.ID, fixture.chat.ID, false)
        }()
    }

    group.Wait()
    if chapters := fixture.entries(t, model.MemoryChapter); len(chapters) != 1 {
        t.Fatalf("expected one chapter from two concurrent calls, got %d", len(chapters))
    }
}

func TestCompact_ForceBelowThresholdAndRefuseWhenNothingToDo(t *testing.T) {
    fixture := newCompactionFixture(t, 25)
    ctx := context.Background()
    if _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false); err != nil {
        t.Fatalf("expected a no-op below 40, got %v", err)
    }

    if chapters := fixture.entries(t, model.MemoryChapter); len(chapters) != 0 {
        t.Fatalf("expected no chapter without force, got %d", len(chapters))
    }

    if _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, true); err != nil {
        t.Fatalf("expected a forced compaction, got %v", err)
    }

    chapters := fixture.entries(t, model.MemoryChapter)
    if len(chapters) != 1 || *chapters[0].ToMessage != fixture.messages[4].ID {
        t.Fatalf("expected messages 1–5 compacted, got %+v", chapters)
    }

    if _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, true); err == nil {
        t.Fatal("expected a refusal with only the latest 20 left")
    }
}

func TestCompact_MergesOldestChaptersKeepingEditedStory(t *testing.T) {
    fixture := newCompactionFixture(t, 40)
    ctx := context.Background()
    fixture.database.Model(&model.Chat{}).Where("id = ?", fixture.chat.ID).Update("memory_summary", "Edited by the user: Mira hates rain.")
    for index := 0; index < chat.MaxChapters; index++ {
        fixture.database.Create(&model.MemoryEntry{ChatID: fixture.chat.ID, Kind: model.MemoryChapter, Source: model.MemoryByAuto, Content: fmt.Sprintf("old chapter %d", index), Position: index})
    }

    if _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false); err != nil {
        t.Fatalf("expected a compaction, got %v", err)
    }

    if chapters := fixture.entries(t, model.MemoryChapter); len(chapters) != chat.MaxChapters+1-chat.MergeChapters {
        t.Fatalf("expected %d chapters after merge, got %d", chat.MaxChapters+1-chat.MergeChapters, len(chapters))
    }

    merge := fixture.provider.requests[len(fixture.provider.requests)-1]
    if !strings.Contains(merge, "Edited by the user: Mira hates rain.") || !strings.Contains(merge, "old chapter 0") || strings.Contains(merge, "old chapter 4") {
        t.Fatalf("expected the edited story and the four oldest chapters, got %q", merge)
    }

    if row := fixture.reload(t); row.MemorySummary != "Merged story." || row.MemoryUsage.Calls != 2 {
        t.Fatalf("expected the merged story and two summary calls, got %q %+v", row.MemorySummary, row.MemoryUsage)
    }
}

func TestCompact_ProviderErrorChangesNothing(t *testing.T) {
    fixture := newCompactionFixture(t, 40)
    fixture.provider.fail = true
    if _, err := fixture.services.Memory.Compact(context.Background(), fixture.user.ID, fixture.chat.ID, false); statusOf(err) != http.StatusBadGateway || !strings.Contains(err.Error(), "upstream down") {
        t.Fatalf("expected the provider's message, got %v", err)
    }

    if row := fixture.reload(t); row.CompactedUntil != 0 || len(fixture.entries(t, model.MemoryChapter)) != 0 {
        t.Fatalf("expected nothing saved, got %d", row.CompactedUntil)
    }
}

func TestCompact_UnfinishedSummaryChangesNothing(t *testing.T) {
    broken, whole := "```json\n{\n  \"chapter\": \"Raka helped Mira at the", `{"chapter":"Whole.","facts":[]}`
    for _, provided := range []struct {
        replies, finish []string
        maxTokens []int
    }{
        {[]string{broken}, []string{"stop"}, []int{8192}},
        {[]string{broken, broken}, []string{"length", "length"}, []int{8192, 0}},
        {[]string{whole, whole}, []string{"length", "length"}, []int{8192, 0}},
    } {
        fixture := newCompactionFixture(t, 40)
        fixture.provider.replies, fixture.provider.finish = provided.replies, provided.finish
        if _, err := fixture.services.Memory.Compact(context.Background(), fixture.user.ID, fixture.chat.ID, false); statusOf(err) != http.StatusBadGateway {
            t.Fatalf("expected 502 for %+v, got %v", provided, err)
        }

        if row := fixture.reload(t); row.CompactedUntil != 0 || len(fixture.entries(t, model.MemoryChapter)) != 0 {
            t.Fatalf("expected nothing saved, got %d", row.CompactedUntil)
        }

        if !slices.Equal(fixture.provider.maxTokens, provided.maxTokens) {
            t.Fatalf("expected limits %v, got %v", provided.maxTokens, fixture.provider.maxTokens)
        }
    }
}

func TestCompact_AsksAgainWithoutALimit(t *testing.T) {
    for _, refuse := range []bool{false, true} {
        fixture := newCompactionFixture(t, 40)
        fixture.provider.refuseLimit = refuse
        fixture.provider.replies, fixture.provider.finish = []string{`{"chapter": "Cut`}, []string{"length"}
        if _, err := fixture.services.Memory.Compact(context.Background(), fixture.user.ID, fixture.chat.ID, false); err != nil {
            t.Fatalf("expected the second request to be saved, got %v", err)
        }

        chapters, calls := fixture.entries(t, model.MemoryChapter), fixture.reload(t).MemoryUsage.Calls
        if len(chapters) != 1 || chapters[0].Content != "Raka and Mira talked at the gate." || !slices.Equal(fixture.provider.maxTokens, []int{8192, 0}) {
            t.Fatalf("expected the whole chapter from a request without a limit, got %+v %v", chapters, fixture.provider.maxTokens)
        }

        if (refuse && calls != 1) || (!refuse && calls != 2) {
            t.Fatalf("expected every answered call counted, got %d (refused %v)", calls, refuse)
        }
    }
}

func TestAfterReply_DueByContextNotMessageCount(t *testing.T) {
    ctx := context.Background()
    fixture := newCompactionFixture(t, 45)
    due := func() bool {
        result, _ := fixture.services.Memory.AfterReply(ctx, fixture.user.ID, fixture.chat.ID)
        return result
    }

    set := func(column string, value any) {
        if err := fixture.database.Model(&model.Chat{}).Where("id = ?", fixture.chat.ID).Update(column, value).Error; err != nil {
            t.Fatalf("expected %s updated, got %v", column, err)
        }
    }

    if !due() {
        t.Fatal("expected a full 32k context due")
    }

    set("context_size", 128000)
    if due() {
        t.Fatal("expected the same chat not due with 128k")
    }

    if _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false); err != nil || len(fixture.provider.requests) != 0 {
        t.Fatalf("expected no summary below the target, got %d requests, %v", len(fixture.provider.requests), err)
    }

    set("context_size", 8000)
    if !due() {
        t.Fatal("expected a chat that already drops messages due")
    }

    set("auto_memory", false)
    if due() {
        t.Fatal("expected never due with auto summary off")
    }

    short := newCompactionFixture(t, 29)
    if err := short.database.Model(&model.Chat{}).Where("id = ?", short.chat.ID).Update("context_size", 8000).Error; err != nil {
        t.Fatalf("expected context_size updated, got %v", err)
    }

    if result, _ := short.services.Memory.AfterReply(ctx, short.user.ID, short.chat.ID); result {
        t.Fatal("expected fewer than ten old messages not due")
    }
}

func TestCompact_ContinuesUntilHalfTheContext(t *testing.T) {
    fixture := newCompactionFixture(t, 90)
    ctx := context.Background()
    if err := fixture.database.Model(&model.Chat{}).Where("id = ?", fixture.chat.ID).Update("context_size", 64000).Error; err != nil {
        t.Fatalf("expected context_size updated, got %v", err)
    }

    rounds := 0
    for due, _ := fixture.services.Memory.AfterReply(ctx, fixture.user.ID, fixture.chat.ID); due; rounds++ {
        state, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false)
        if err != nil || rounds > 5 {
            t.Fatalf("expected the rounds to end, got %d %v", rounds, err)
        }

        due = state.MemoryDue
    }

    if chapters := fixture.entries(t, model.MemoryChapter); rounds != 2 || len(chapters) != 2 {
        t.Fatalf("expected two rounds from 85%% to below 50%%, got %d rounds, %d chapters", rounds, len(chapters))
    }
}

func TestSaveMemory_KeepsChapterRangesAndReplacesFacts(t *testing.T) {
    fixture := newCompactionFixture(t, 40)
    ctx := context.Background()
    if _, err := fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, false); err != nil {
        t.Fatalf("expected a compaction, got %v", err)
    }

    chapter := fixture.entries(t, model.MemoryChapter)[0]
    state, err := fixture.services.Memory.Save(ctx, fixture.user.ID, fixture.chat.ID, chat.MemoryInput{
        Story: "New story.", Chapters: []chat.ChapterInput{{ID: chapter.ID, Content: "Edited chapter."}, {ID: 999999, Content: "forged"}},
        Facts: []chat.FactInput{{Content: "User fact", Source: "user"}},
    })
    if err != nil {
        t.Fatalf("expected a save, got %v", err)
    }

    saved := fixture.entries(t, model.MemoryChapter)
    if len(saved) != 1 || saved[0].Content != "Edited chapter." || *saved[0].FromMessage != *chapter.FromMessage {
        t.Fatalf("expected the edited chapter with its range and no forged chapter, got %+v", saved)
    }

    if facts := fixture.entries(t, model.MemoryFact); len(facts) != 1 || facts[0].Content != "User fact" || state.Story != "New story." {
        t.Fatalf("expected facts replaced and the story saved, got %+v %q", facts, state.Story)
    }
}

func TestProviderCalls_UseTheChatAsTheirSession(t *testing.T) {
    fixture, _ := newNudgeFixture(t, 60, 6, 7)
    ctx := context.Background()
    if report := sendNudges(t, fixture); report.Written != 1 {
        t.Fatalf("expected a silence message, got %+v", report)
    }

    if _, err := fixture.services.Replies.Regenerate(ctx, fixture.user.ID, fixture.chat.ID, agent.ReplyEvents{}); err != nil {
        t.Fatalf("expected another version, got %v", err)
    }

    _, _ = fixture.services.Memory.Compact(ctx, fixture.user.ID, fixture.chat.ID, true)
    if len(*fixture.sessions) != 3 {
        t.Fatalf("expected three provider calls, got %v", *fixture.sessions)
    }

    for _, sessionID := range *fixture.sessions {
        if sessionID != fixture.chat.ID {
            t.Fatalf("expected the chat id as the session, got %v", *fixture.sessions)
        }
    }
}
