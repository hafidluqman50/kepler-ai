package chat

// Owns: the memory layers of a chat (story so far, chapters, facts): viewing, saving, and which messages chapters cover.
// Does not own: writing chapters (chat_memory_compaction_service.go), where memory goes in the prompt (service/agent/prompt_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "log/slog"
    "strings"
)

const (
    KeepRawMessages = 20
    MinCompactMessages = 10
    CompactShare = 0.75
    CompactTargetShare = 0.5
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
    Storage *ChatStorageService
    Prompt *ChatPromptService
    LLM LLMSource
    Transactions *repository.Transactions
}

type ChapterInput struct {
    ID int64
    Content string
}

type FactInput struct {
    Content string
    Source string
}

type MemoryInput struct {
    Story string
    Chapters []ChapterInput
    Facts []FactInput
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
    return service.stateAt(ctx, chat, messages, CompactShare)
}

func (service *ChatMemoryService) stateAt(ctx context.Context, chat model.Chat, messages []model.ChatMessage, share float64) (MemoryState, error) {
    entries, err := service.Chats.Memories(ctx, chat.ID)
    if err != nil {
        return MemoryState{}, err
    }

    uncovered := uncoveredMessages(chat, messages)
    return MemoryState{
        Story: chat.MemorySummary, Entries: MemoryViews(entries, messages),
        CoveredMessages: len(messages) - len(uncovered), CoveredUntil: chat.CompactedUntil, AutoMemory: chat.AutoMemory,
        MemoryDue: service.due(ctx, chat, len(uncovered), share),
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

    return service.due(ctx, chat, len(uncoveredMessages(chat, messages)), CompactShare), Totals(messages, chat.MemoryUsage)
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

func uncoveredMessages(chat model.Chat, messages []model.ChatMessage) []model.ChatMessage {
    for index, message := range messages {
        if message.ID > chat.CompactedUntil {
            return messages[index:]
        }
    }

    return nil
}

func (service *ChatMemoryService) due(ctx context.Context, chat model.Chat, uncovered int, share float64) bool {
    if !chat.AutoMemory || uncovered < KeepRawMessages+MinCompactMessages {
        return false
    }

    input, err := service.Prompt.Load(ctx, chat)
    if err != nil {
        slog.WarnContext(ctx, "chat: context size check failed", "chat_id", chat.ID, "error", err)
        return false
    }

    return ContextShare(agent.Build(input), chat) >= share
}

func ContextShare(built agent.BuiltPrompt, chat model.Chat) float64 {
    budget := chat.ContextSize - ReplyTokenLimit(chat)
    if built.DroppedMessages > 0 || budget <= 0 {
        return 1
    }

    return float64(built.TotalTokens) / float64(budget)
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
