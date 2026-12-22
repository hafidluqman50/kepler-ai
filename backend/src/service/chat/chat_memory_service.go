package chat

// Owns: the memory layers of a chat (story so far, chapters, facts): viewing, saving, compacting, merging.
// Does not own: the model's instructions (service/agent/memory_writer.go), where memory goes in the prompt (service/agent/prompt_builder.go).

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "net/http"
    "strings"
)

const (
    KeepRawMessages = 20
    CompactAt = 40
    CompactBlock = 20
    MaxChapters = 8
    ChapterBudgetShare = 0.15
    MergeChapters = 4
    MaxAutoFacts = 5
    maxMemoryText = 4000
)

type ChatMemoryService struct {
    Chats *repository.ChatRepository
    Characters *repository.CharacterRepository
    Personas *repository.PersonaRepository
    Storage *ChatStorage
    LLM LLMSource
    Transactions *repository.Transactions
}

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

func (service *ChatMemoryService) State(ctx context.Context, chat model.Chat, messages []model.ChatMessage) (MemoryState, error) {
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

func (service *ChatMemoryService) Save(ctx context.Context, userID int64, chatID string, input MemoryInput) (MemoryState, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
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

    return service.State(ctx, chat, messages)
}

func (service *ChatMemoryService) Compact(ctx context.Context, userID int64, chatID string, force bool) (MemoryState, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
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
        return service.State(ctx, chat, messages)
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
    draft, err := agent.WriteChapter(ctx, replyModel, agent.ChapterRequest{
        Story: chat.MemorySummary, Entries: entries, Messages: block, CharName: charName, UserName: userName,
    })
    if err != nil {
        slog.Warn("memory compaction failed", "chat_id", chatID, "error", err)
        return MemoryState{}, providerError(err)
    }

    if draft.Chapter == "" {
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
            ChatID: chatID, Kind: model.MemoryChapter, Source: model.MemoryByAuto, Content: clipMemory(draft.Chapter),
            FromMessage: &fromID, ToMessage: &toID, Position: nextPosition(current, model.MemoryChapter),
        }}

        created = append(created, newFacts(chatID, current, draft.Facts)...)
        if err := repositories.Chat.CreateMemories(ctx, created); err != nil {
            return err
        }

        locked.CompactedUntil = toID
        locked.MemoryUsage = locked.MemoryUsage.Add(draft.Usage)
        chat = locked
        return repositories.Chat.UpdateCompaction(ctx, &locked)
    })
    if err != nil {
        return MemoryState{}, err
    }

    if err := service.mergeIfNeeded(ctx, &chat, replyModel); err != nil {
        slog.Warn("memory merge failed", "chat_id", chatID, "error", err)
    }

    return service.State(ctx, chat, messages)
}

func (service *ChatMemoryService) mergeIfNeeded(ctx context.Context, chat *model.Chat, replyModel external.ReplyModel) error {
    entries, err := service.Chats.Memories(ctx, chat.ID)
    if err != nil {
        return err
    }

    var chapters []model.MemoryEntry
    chapterTokens := 0
    for _, entry := range entries {
        if entry.Kind == model.MemoryChapter {
            chapters = append(chapters, entry)
            chapterTokens += agent.EstimateTokens(entry.Content)
        }
    }

    budget := int(float64(chat.ContextSize-ReplyTokenLimit(*chat)) * ChapterBudgetShare)
    if len(chapters) <= MaxChapters && chapterTokens <= budget {
        return nil
    }

    merged := chapters[:min(MergeChapters, len(chapters))]
    story, usage, err := agent.WriteStory(ctx, replyModel, chat.MemorySummary, merged)
    if err != nil {
        return err
    }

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

func (service *ChatMemoryService) speakerNames(ctx context.Context, chat model.Chat) (string, string) {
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

func (service *ChatMemoryService) AfterReply(ctx context.Context, userID int64, chatID string) (bool, ChatTotals) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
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

func clipMemory(text string) string {
    text = strings.TrimSpace(text)
    if runes := []rune(text); len(runes) > maxMemoryText {
        text = string(runes[:maxMemoryText])
    }

    return text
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
