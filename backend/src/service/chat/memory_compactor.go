package chat

// Owns: chat memory layers (story so far, chapters, facts), automatic compaction and merge, token totals.
// Does not own: where memory goes in the prompt (Build), streaming replies (reply_graph.go).

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "log/slog"
    "net/http"
    "strings"

    einomodel "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino/schema"
)

const (
    KeepRawMessages = 20
    CompactAt = 40
    CompactBlock = 20
    MaxChapters = 8
    ChapterBudgetShare = 0.15
    MergeChapters = 4
    MaxAutoFacts = 5
    MaxContextSize = 1000000
    maxMemoryText = 4000
    compactionTokens = 900
)

const CompactionPrompt = `You summarize part of a roleplay chat so the story can continue without the full messages.
Write in the same language as the messages.
Return only JSON: {"chapter": "...", "facts": ["..."]}
chapter: what happened in these messages, in past tense, in 3 to 8 sentences: events, decisions, changes in relationships, places, and anything promised or left unresolved. Use the characters' names. Add nothing that is not in the messages.
facts: up to 5 short lasting facts introduced in these messages (names, relationships, promises, injuries, items, secrets) that are not already in the existing facts. Use an empty list when there are none.`

const MergePrompt = `You merge summaries of a roleplay chat into one "story so far".
Write in the same language as the summaries.
Return only JSON: {"story": "..."}
Keep every important event, relationship, promise and unresolved thread, in order, in at most 12 sentences. Keep what the existing story so far says, including details a person added to it. Add nothing that is not in the input.`

type ChapterInput struct {
    ID int64 `json:"id"`
    Content string `json:"content"`
}

type FactInput struct {
    Content string `json:"content"`
    Source string `json:"source"`
}

type MemoryInput struct {
    Story string `json:"story"`
    Chapters []ChapterInput `json:"chapters"`
    Facts []FactInput `json:"facts"`
}

type MemoryView struct {
    ID int64 `json:"id"`
    Kind string `json:"kind"`
    Source string `json:"source"`
    Content string `json:"content"`
    Range string `json:"range,omitempty"`
    FromID *int64 `json:"from_id,omitempty"`
    ToID *int64 `json:"to_id,omitempty"`
}

type MemoryState struct {
    Story string `json:"story"`
    Entries []MemoryView `json:"entries"`
    CoveredMessages int `json:"covered_messages"`
    CoveredUntil int64 `json:"covered_until"`
    AutoMemory bool `json:"auto_memory"`
    MemoryDue bool `json:"memory_due"`
}

type ChatTotals struct {
    Input int `json:"input"`
    Cached int `json:"cached"`
    Output int `json:"output"`
    Reasoning int `json:"reasoning"`
    SummaryCalls int `json:"summary_calls"`
    Estimated bool `json:"estimated,omitempty"`
}

func Totals(messages []model.ChatMessage, memoryUsage model.TokenUsage) ChatTotals {
    total := spentUsage(messages).Add(memoryUsage)
    return ChatTotals{
        Input: total.Input, Cached: total.Cached, Output: total.Output, Reasoning: total.Reasoning,
        SummaryCalls: memoryUsage.Calls, Estimated: total.Estimated,
    }
}

func chapterRange(entry model.MemoryEntry, messages []model.ChatMessage) string {
    if entry.FromMessage == nil || entry.ToMessage == nil {
        return "Earlier messages"
    }

    from, to := 0, 0
    for index, message := range messages {
        if message.ID < *entry.FromMessage || message.ID > *entry.ToMessage {
            continue
        }

        if from == 0 {
            from = index + 1
        }

        to = index + 1
    }

    if from == 0 {
        return "Earlier messages"
    }

    return fmt.Sprintf("Messages %d–%d", from, to)
}

func MemoryViews(entries []model.MemoryEntry, messages []model.ChatMessage) []MemoryView {
    views := make([]MemoryView, 0, len(entries))
    for _, entry := range entries {
        view := MemoryView{ID: entry.ID, Kind: entry.Kind, Source: entry.Source, Content: entry.Content}
        if entry.Kind == model.MemoryChapter {
            view.Range = chapterRange(entry, messages)
            view.FromID, view.ToID = entry.FromMessage, entry.ToMessage
        }

        views = append(views, view)
    }

    return views
}

func uncoveredMessages(chat model.Chat, messages []model.ChatMessage) []model.ChatMessage {
    for index, message := range messages {
        if message.ID > chat.CompactedUntil {
            return messages[index:]
        }
    }

    return nil
}

func CompactionDue(chat model.Chat, uncovered int) bool {
    return chat.AutoMemory && uncovered >= CompactAt
}

func (service *ChatService) AfterReply(ctx context.Context, userID int64, chatID string) (bool, ChatTotals) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        slog.Warn("after reply check failed", "chat_id", chatID, "error", err)
        return false, ChatTotals{}
    }

    messages, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        slog.Warn("after reply check failed", "chat_id", chatID, "error", err)
        return false, ChatTotals{}
    }

    return CompactionDue(chat, len(uncoveredMessages(chat, messages))), Totals(messages, chat.MemoryUsage)
}

func (service *ChatService) MemoryState(ctx context.Context, chat model.Chat, messages []model.ChatMessage) (MemoryState, error) {
    entries, err := service.Chats.Memories(ctx, chat.ID)
    if err != nil {
        return MemoryState{}, err
    }

    uncovered := uncoveredMessages(chat, messages)
    return MemoryState{
        Story: chat.MemorySummary, Entries: MemoryViews(entries, messages),
        CoveredMessages: len(messages) - len(uncovered), CoveredUntil: chat.CompactedUntil, AutoMemory: chat.AutoMemory,
        MemoryDue: CompactionDue(chat, len(uncovered)),
    }, nil
}

func (service *ChatService) SaveMemory(ctx context.Context, userID int64, chatID string, input MemoryInput) (MemoryState, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return MemoryState{}, err
    }

    existing, err := service.Chats.Memories(ctx, chatID)
    if err != nil {
        return MemoryState{}, err
    }

    chapters := map[int64]model.MemoryEntry{}
    for _, entry := range existing {
        if entry.Kind == model.MemoryChapter {
            chapters[entry.ID] = entry
        }
    }

    var entries []model.MemoryEntry
    for index, chapter := range input.Chapters {
        kept, ok := chapters[chapter.ID]
        content := clipMemory(chapter.Content)
        if !ok || content == "" {
            continue
        }

        entries = append(entries, model.MemoryEntry{
            ChatID: chatID, Kind: model.MemoryChapter, Source: kept.Source, Content: content,
            FromMessage: kept.FromMessage, ToMessage: kept.ToMessage, Position: index,
        })
    }

    for index, fact := range input.Facts {
        content := clipMemory(fact.Content)
        if content == "" {
            continue
        }

        source := model.MemoryByUser
        if fact.Source == model.MemoryByAuto {
            source = model.MemoryByAuto
        }

        entries = append(entries, model.MemoryEntry{ChatID: chatID, Kind: model.MemoryFact, Source: source, Content: content, Position: index})
    }

    err = service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.UpdateMemorySummary(ctx, chatID, clipMemory(input.Story)); err != nil {
            return err
        }

        if err := repositories.Chat.DeleteMemories(ctx, chatID); err != nil {
            return err
        }

        return repositories.Chat.CreateMemories(ctx, entries)
    })
    if err != nil {
        return MemoryState{}, err
    }

    chat.MemorySummary = clipMemory(input.Story)
    messages, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        return MemoryState{}, err
    }

    return service.MemoryState(ctx, chat, messages)
}

func clipMemory(text string) string {
    text = strings.TrimSpace(text)
    if runes := []rune(text); len(runes) > maxMemoryText {
        text = string(runes[:maxMemoryText])
    }

    return text
}

func (service *ChatService) Compact(ctx context.Context, userID int64, chatID string, force bool) (MemoryState, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return MemoryState{}, err
    }

    messages, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        return MemoryState{}, err
    }

    uncovered := uncoveredMessages(chat, messages)
    candidates := 0
    if len(uncovered) > KeepRawMessages {
        candidates = len(uncovered) - KeepRawMessages
    }

    if !force && len(uncovered) < CompactAt {
        return service.MemoryState(ctx, chat, messages)
    }

    if candidates < 2 {
        return MemoryState{}, &apperr.AppError{Message: fmt.Sprintf("chat: nothing to summarize yet; the latest %d messages are always kept in full", KeepRawMessages), StatusCode: http.StatusBadRequest}
    }

    block := uncovered[:min(candidates, CompactBlock)]
    replyModel, err := service.LLM.Active(ctx, chat.UserID)
    if err != nil {
        return MemoryState{}, err
    }

    entries, err := service.Chats.Memories(ctx, chatID)
    if err != nil {
        return MemoryState{}, err
    }

    charName, userName := service.speakerNames(ctx, chat)
    request := compactionRequest(chat.MemorySummary, entries, block, charName, userName)
    text, usage, err := generateMemory(ctx, replyModel, CompactionPrompt, request)
    if err != nil {
        slog.Warn("memory compaction failed", "chat_id", chatID, "error", err)
        return MemoryState{}, err
    }

    chapter, facts := ParseChapter(text)
    if chapter == "" {
        return MemoryState{}, &apperr.AppError{Message: "chat: the model returned an empty summary", StatusCode: http.StatusBadGateway}
    }

    err = service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        locked, err := repositories.Chat.LockChat(ctx, chatID)
        if err != nil {
            return err
        }

        if locked.CompactedUntil != chat.CompactedUntil {
            slog.Info("memory compaction skipped: already compacted", "chat_id", chatID)
            return nil
        }

        fromID, toID := block[0].ID, block[len(block)-1].ID
        sinceBlock, err := repositories.Chat.CountMessagesAfter(ctx, chatID, fromID-1)
        if err != nil {
            return err
        }

        afterBlock, err := repositories.Chat.CountMessagesAfter(ctx, chatID, toID)
        if err != nil {
            return err
        }

        if sinceBlock-afterBlock != int64(len(block)) {
            return &apperr.AppError{Message: "chat: messages were deleted while they were being summarized", StatusCode: http.StatusConflict}
        }

        current, err := repositories.Chat.Memories(ctx, chatID)
        if err != nil {
            return err
        }

        created := []model.MemoryEntry{{
            ChatID: chatID, Kind: model.MemoryChapter, Source: model.MemoryByAuto, Content: clipMemory(chapter),
            FromMessage: &fromID, ToMessage: &toID, Position: nextPosition(current, model.MemoryChapter),
        }}

        created = append(created, newFacts(chatID, current, facts)...)
        if err := repositories.Chat.CreateMemories(ctx, created); err != nil {
            return err
        }

        locked.CompactedUntil = toID
        locked.MemoryUsage = locked.MemoryUsage.Add(usage)
        chat = locked
        return repositories.Chat.UpdateCompaction(ctx, &locked)
    })
    if err != nil {
        return MemoryState{}, err
    }

    if err := service.mergeIfNeeded(ctx, &chat, replyModel); err != nil {
        slog.Warn("memory merge failed", "chat_id", chatID, "error", err)
    }

    return service.MemoryState(ctx, chat, messages)
}

func (service *ChatService) mergeIfNeeded(ctx context.Context, chat *model.Chat, replyModel ReplyModel) error {
    entries, err := service.Chats.Memories(ctx, chat.ID)
    if err != nil {
        return err
    }

    var chapters []model.MemoryEntry
    chapterTokens := 0
    for _, entry := range entries {
        if entry.Kind == model.MemoryChapter {
            chapters = append(chapters, entry)
            chapterTokens += EstimateTokens(entry.Content)
        }
    }

    budget := int(float64(chat.ContextSize-ReplyTokenLimit(*chat)) * ChapterBudgetShare)
    if len(chapters) <= MaxChapters && chapterTokens <= budget {
        return nil
    }

    merged := chapters[:min(MergeChapters, len(chapters))]
    var request strings.Builder
    request.WriteString("Existing story so far:\n")
    request.WriteString(orNone(chat.MemorySummary))
    request.WriteString("\n\nSummaries to merge, oldest first:\n")
    for _, chapter := range merged {
        request.WriteString("- " + chapter.Content + "\n")
    }

    text, usage, err := generateMemory(ctx, replyModel, MergePrompt, request.String())
    if err != nil {
        return err
    }

    story := ParseStory(text)
    if story == "" {
        return errors.New("chat: the model returned an empty story")
    }

    ids := make([]int64, len(merged))
    for index, chapter := range merged {
        ids[index] = chapter.ID
    }

    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        locked, err := repositories.Chat.LockChat(ctx, chat.ID)
        if err != nil {
            return err
        }

        current, err := repositories.Chat.Memories(ctx, chat.ID)
        if err != nil {
            return err
        }

        if !containsEntries(current, ids) {
            return errors.New("chat: chapters were removed while they were being merged")
        }

        if err := repositories.Chat.DeleteMemoryEntries(ctx, ids); err != nil {
            return err
        }

        locked.MemorySummary = clipMemory(story)
        locked.MemoryUsage = locked.MemoryUsage.Add(usage)
        *chat = locked
        return repositories.Chat.UpdateCompaction(ctx, &locked)
    })
}

func containsEntries(entries []model.MemoryEntry, ids []int64) bool {
    existing := map[int64]bool{}
    for _, entry := range entries {
        existing[entry.ID] = true
    }

    for _, entryID := range ids {
        if !existing[entryID] {
            return false
        }
    }

    return true
}

func (service *ChatService) speakerNames(ctx context.Context, chat model.Chat) (string, string) {
    charName, userName := "Character", "User"
    if character, ok, err := service.Characters.FindWithDefinition(ctx, chat.CharacterID); err == nil && ok {
        charName = character.PromptName()
    }

    if chat.PersonaID != nil {
        if persona, ok, err := service.Personas.FindOwned(ctx, chat.UserID, *chat.PersonaID); err == nil && ok && persona.Name != "" {
            userName = persona.Name
        }
    }

    return charName, userName
}

func orNone(text string) string {
    if text = strings.TrimSpace(text); text == "" {
        return "(none)"
    }

    return text
}

func compactionRequest(story string, entries []model.MemoryEntry, block []model.ChatMessage, charName, userName string) string {
    var request strings.Builder
    request.WriteString("Story so far:\n" + orNone(story) + "\n\nExisting facts:\n")
    facts := 0
    for _, entry := range entries {
        if entry.Kind == model.MemoryFact {
            request.WriteString("- " + entry.Content + "\n")
            facts++
        }
    }

    if facts == 0 {
        request.WriteString("(none)\n")
    }

    request.WriteString("\nMessages to summarize:\n")
    for _, message := range block {
        speaker := charName
        if message.Role == model.RoleUser {
            speaker = userName
        }

        content := strings.TrimSpace(message.Content)
        for range message.Images {
            content = strings.TrimSpace(content + " " + ImagePlaceholder)
        }

        request.WriteString(speaker + ": " + content + "\n\n")
    }

    return request.String()
}

func nextPosition(entries []model.MemoryEntry, kind string) int {
    next := 0
    for _, entry := range entries {
        if entry.Kind == kind && entry.Position >= next {
            next = entry.Position + 1
        }
    }

    return next
}

func newFacts(chatID string, current []model.MemoryEntry, facts []string) []model.MemoryEntry {
    seen := map[string]bool{}
    for _, entry := range current {
        if entry.Kind == model.MemoryFact {
            seen[strings.ToLower(strings.TrimSpace(entry.Content))] = true
        }
    }

    position := nextPosition(current, model.MemoryFact)
    var created []model.MemoryEntry
    for _, fact := range facts {
        fact = clipMemory(fact)
        key := strings.ToLower(fact)
        if fact == "" || seen[key] || len(created) == MaxAutoFacts {
            continue
        }

        seen[key] = true
        created = append(created, model.MemoryEntry{ChatID: chatID, Kind: model.MemoryFact, Source: model.MemoryByAuto, Content: fact, Position: position})
        position++
    }

    return created
}

func generateMemory(ctx context.Context, replyModel ReplyModel, instruction, request string) (string, model.TokenUsage, error) {
    sent := []*schema.Message{schema.SystemMessage(instruction), schema.UserMessage(request)}
    reply, err := replyModel.Model.Generate(ctx, sent, einomodel.WithTemperature(0.3), einomodel.WithMaxTokens(compactionTokens))
    if err != nil {
        return "", model.TokenUsage{}, providerError(err)
    }

    var reported *schema.TokenUsage
    if reply.ResponseMeta != nil {
        reported = reply.ResponseMeta.Usage
    }

    text := reply.Content
    if _, after, ok := strings.Cut(text, "</think>"); ok {
        text = after
    }

    usage := RoundUsage(reported, sent, reply.Content+reply.ReasoningContent, nil)
    usage.Calls = 1
    return strings.TrimSpace(text), usage, nil
}

func jsonObject(text string) []byte {
    start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
    if start < 0 || end <= start {
        return nil
    }

    return []byte(text[start : end+1])
}

func ParseChapter(text string) (string, []string) {
    var parsed struct {
        Chapter string `json:"chapter"`
        Facts []string `json:"facts"`
    }

    if raw := jsonObject(text); raw != nil && json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.Chapter) != "" {
        return strings.TrimSpace(parsed.Chapter), parsed.Facts
    }

    return strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "`")), nil
}

func ParseStory(text string) string {
    var parsed struct {
        Story string `json:"story"`
    }

    if raw := jsonObject(text); raw != nil && json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.Story) != "" {
        return strings.TrimSpace(parsed.Story)
    }

    return strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "`"))
}
