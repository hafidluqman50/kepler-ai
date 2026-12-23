package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "strings"
    "time"

    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

type ChatRepository struct {
    DB *gorm.DB
}

func (repository *ChatRepository) Create(ctx context.Context, chat *model.Chat) error {
    return repository.DB.WithContext(ctx).Create(chat).Error
}

func (repository *ChatRepository) Touch(ctx context.Context, chatID string) error {
    return repository.DB.WithContext(ctx).Model(&model.Chat{}).Where("id = ?", chatID).Update("updated_at", gorm.Expr("NOW()")).Error
}

type ChatFilter struct {
    CharacterID string
    Query string
    Limit int
    Offset int
}

type ChatCharacter struct {
    ID string `json:"id"`
    Name string `json:"name"`
    ChatName string `json:"chat_name"`
    Tagline string `json:"tagline"`
    AvatarURL *string `json:"avatar_url"`
    IsPublic bool `json:"is_public"`
}

type ChatPersona struct {
    ID int64 `json:"id"`
    Name string `json:"name"`
    AvatarURL *string `json:"avatar_url"`
}

type ChatSummary struct {
    ID string `json:"id"`
    CharacterID string `json:"character_id"`
    PersonaID *int64 `json:"persona_id"`
    Title string `json:"title"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    Character ChatCharacter `json:"character"`
    Persona *ChatPersona `json:"persona"`
    MessageCount int `json:"message_count"`
    LastMessage string `json:"last_message"`
    LastRole string `json:"last_role"`
    Unread bool `json:"unread"`
}

type summaryRow struct {
    ID, CharacterID string
    PersonaID *int64
    Title string
    CreatedAt, UpdatedAt time.Time
    CharName, CharChatName, CharTagline string
    CharAvatarURL *string
    CharIsPublic bool
    PersonaName *string
    PersonaAvatarURL *string
    MessageCount int
    LastMessage, LastRole *string
    Unread bool
}

func likePattern(query string) string {
    query = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(query))
    return "%" + query + "%"
}

func (repository *ChatRepository) Summaries(ctx context.Context, userID int64, filter ChatFilter) ([]ChatSummary, error) {
    if filter.Limit <= 0 || filter.Limit > 100 {
        filter.Limit = 50
    }

    if filter.Offset < 0 {
        filter.Offset = 0
    }

    sql := `SELECT c.id, c.character_id, c.persona_id, c.title, c.created_at, c.updated_at,
      ch.name AS char_name, ch.chat_name AS char_chat_name, ch.tagline AS char_tagline,
      ch.avatar_url AS char_avatar_url, ch.is_public AS char_is_public,
      p.name AS persona_name, p.avatar_url AS persona_avatar_url,
      (SELECT COUNT(*) FROM chat_messages m WHERE m.chat_id = c.id) AS message_count,
      lm.content AS last_message, lm.role AS last_role,
      COALESCE(lm.silence_hours > 0 AND lm.id > c.read_until, FALSE) AS unread
    FROM chats c
    JOIN characters ch ON ch.id = c.character_id
    LEFT JOIN personas p ON p.id = c.persona_id
    LEFT JOIN LATERAL (
      SELECT LEFT(m.content, 240) AS content, m.role, m.id, m.silence_hours FROM chat_messages m
      WHERE m.chat_id = c.id ORDER BY m.id DESC LIMIT 1
    ) lm ON true
    WHERE c.user_id = ?`
    arguments := []any{userID}
    if filter.CharacterID != "" {
        sql += " AND c.character_id = ?"
        arguments = append(arguments, filter.CharacterID)
    }

    if strings.TrimSpace(filter.Query) != "" {
        sql += " AND (ch.name ILIKE ? OR ch.chat_name ILIKE ? OR c.title ILIKE ?)"
        like := likePattern(filter.Query)
        arguments = append(arguments, like, like, like)
    }

    sql += " ORDER BY c.updated_at DESC, c.id DESC LIMIT ? OFFSET ?"
    arguments = append(arguments, filter.Limit, filter.Offset)

    var rows []summaryRow
    if err := repository.DB.WithContext(ctx).Raw(sql, arguments...).Scan(&rows).Error; err != nil {
        return nil, err
    }

    output := make([]ChatSummary, len(rows))
    for rowIndex, row := range rows {
        summary := ChatSummary{
            ID: row.ID, CharacterID: row.CharacterID, PersonaID: row.PersonaID, Title: row.Title,
            CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, MessageCount: row.MessageCount, Unread: row.Unread,
            Character: ChatCharacter{ID: row.CharacterID, Name: row.CharName, ChatName: row.CharChatName,
                Tagline: row.CharTagline, AvatarURL: row.CharAvatarURL, IsPublic: row.CharIsPublic},
        }

        if row.PersonaID != nil && row.PersonaName != nil {
            summary.Persona = &ChatPersona{ID: *row.PersonaID, Name: *row.PersonaName, AvatarURL: row.PersonaAvatarURL}
        }

        if row.LastMessage != nil {
            summary.LastMessage = *row.LastMessage
        }

        if row.LastRole != nil {
            summary.LastRole = *row.LastRole
        }

        output[rowIndex] = summary
    }

    return output, nil
}

type CharacterChats struct {
    ChatCharacter
    ChatCount int `json:"chat_count"`
    MessageCount int `json:"message_count"`
    LastChatAt time.Time `json:"last_chat_at"`
    LatestChatID string `json:"latest_chat_id"`
    Unread bool `json:"unread"`
}

func (repository *ChatRepository) CharacterGroups(ctx context.Context, userID int64, query, sort string) ([]CharacterChats, error) {
    order := "last_chat_at DESC"
    switch sort {
    case "most":
        order = "chat_count DESC, last_chat_at DESC"
    case "name":
        order = "LOWER(ch.name) ASC"
    }

    sql := `SELECT ch.id, ch.name, ch.chat_name, ch.tagline, ch.avatar_url, ch.is_public,
      COUNT(c.id) AS chat_count,
      COALESCE(SUM((SELECT COUNT(*) FROM chat_messages m WHERE m.chat_id = c.id)), 0) AS message_count,
      MAX(c.updated_at) AS last_chat_at,
      (ARRAY_AGG(c.id ORDER BY c.updated_at DESC, c.id DESC))[1] AS latest_chat_id,
      BOOL_OR(EXISTS (SELECT 1 FROM chat_messages m WHERE m.chat_id = c.id AND m.silence_hours > 0 AND m.id > c.read_until)) AS unread
    FROM chats c JOIN characters ch ON ch.id = c.character_id
    WHERE c.user_id = ?`
    arguments := []any{userID}
    if strings.TrimSpace(query) != "" {
        sql += " AND (ch.name ILIKE ? OR ch.chat_name ILIKE ?)"
        like := likePattern(query)
        arguments = append(arguments, like, like)
    }

    sql += " GROUP BY ch.id ORDER BY " + order + " LIMIT 500"

    var rows []struct {
        ID string
        Name string
        ChatName string
        Tagline string
        AvatarURL *string
        IsPublic bool
        ChatCount int
        MessageCount int
        LastChatAt time.Time
        LatestChatID string
        Unread bool
    }

    if err := repository.DB.WithContext(ctx).Raw(sql, arguments...).Scan(&rows).Error; err != nil {
        return nil, err
    }

    output := make([]CharacterChats, len(rows))
    for rowIndex, row := range rows {
        output[rowIndex] = CharacterChats{
            ChatCharacter: ChatCharacter{ID: row.ID, Name: row.Name, ChatName: row.ChatName, Tagline: row.Tagline, AvatarURL: row.AvatarURL, IsPublic: row.IsPublic},
            ChatCount: row.ChatCount, MessageCount: row.MessageCount, LastChatAt: row.LastChatAt, LatestChatID: row.LatestChatID, Unread: row.Unread,
        }
    }

    return output, nil
}

func (repository *ChatRepository) FindOwned(ctx context.Context, userID int64, id string) (model.Chat, bool, error) {
    var chat model.Chat
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&chat).Error)
    return chat, ok, err
}

func (repository *ChatRepository) DeleteOwned(ctx context.Context, userID int64, id string) (bool, error) {
    result := repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.Chat{})
    return result.RowsAffected == 1, result.Error
}

func (repository *ChatRepository) Update(ctx context.Context, chat *model.Chat) error {
    return repository.DB.WithContext(ctx).Omit("compacted_until", "memory_usage", "memory_summary", "nudged_for", "read_until").Save(chat).Error
}

func (repository *ChatRepository) Messages(ctx context.Context, chatID string) ([]model.ChatMessage, error) {
    var messages []model.ChatMessage
    err := repository.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id ASC").Find(&messages).Error
    return messages, err
}

func (repository *ChatRepository) AddMessage(ctx context.Context, message *model.ChatMessage) error {
    return repository.DB.WithContext(ctx).Create(message).Error
}

func (repository *ChatRepository) ImageInUse(ctx context.Context, userID int64, imageURL string) (bool, error) {
    var used bool
    err := repository.DB.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM chat_messages m JOIN chats c ON c.id = m.chat_id
    WHERE c.user_id = ? AND jsonb_exists(m.images, ?))`, userID, imageURL).Scan(&used).Error
    return used, err
}

func (repository *ChatRepository) LastMessage(ctx context.Context, chatID string) (model.ChatMessage, bool, error) {
    var message model.ChatMessage
    ok, err := found(repository.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id DESC").First(&message).Error)
    return message, ok, err
}

func (repository *ChatRepository) FindMessage(ctx context.Context, chatID string, messageID int64) (model.ChatMessage, bool, error) {
    var message model.ChatMessage
    ok, err := found(repository.DB.WithContext(ctx).Where("chat_id = ? AND id = ?", chatID, messageID).First(&message).Error)
    return message, ok, err
}

func (repository *ChatRepository) UpdateMessage(ctx context.Context, message *model.ChatMessage) error {
    return repository.DB.WithContext(ctx).Model(message).Select("content", "reasoning", "truncated", "swipes", "swipe_index", "tools", "usage", "scene").Updates(message).Error
}

func (repository *ChatRepository) Memories(ctx context.Context, chatID string) ([]model.MemoryEntry, error) {
    var entries []model.MemoryEntry
    err := repository.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("kind DESC, position ASC, id ASC").Find(&entries).Error
    return entries, err
}

func (repository *ChatRepository) LockChat(ctx context.Context, chatID string) (model.Chat, error) {
    var chat model.Chat
    err := repository.DB.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", chatID).First(&chat).Error
    return chat, err
}

func (repository *ChatRepository) UpdateCompaction(ctx context.Context, chat *model.Chat) error {
    return repository.DB.WithContext(ctx).Model(chat).Select("compacted_until", "memory_summary", "memory_usage").Updates(chat).Error
}

func (repository *ChatRepository) DeleteMemoryEntries(ctx context.Context, ids []int64) error {
    if len(ids) == 0 {
        return nil
    }

    return repository.DB.WithContext(ctx).Where("id IN ?", ids).Delete(&model.MemoryEntry{}).Error
}

func (repository *ChatRepository) DeleteMessageRows(ctx context.Context, chatID string, ids []int64) error {
    return repository.DB.WithContext(ctx).Where("chat_id = ? AND id IN ?", chatID, ids).Delete(&model.ChatMessage{}).Error
}

func (repository *ChatRepository) CountMessagesAfter(ctx context.Context, chatID string, afterID int64) (int64, error) {
    var count int64
    err := repository.DB.WithContext(ctx).Model(&model.ChatMessage{}).Where("chat_id = ? AND id > ?", chatID, afterID).Count(&count).Error
    return count, err
}

func (repository *ChatRepository) UpdateMemorySummary(ctx context.Context, chatID string, summary string) error {
    return repository.DB.WithContext(ctx).Model(&model.Chat{}).Where("id = ?", chatID).Update("memory_summary", summary).Error
}

func (repository *ChatRepository) DeleteMemories(ctx context.Context, chatID string) error {
    return repository.DB.WithContext(ctx).Where("chat_id = ?", chatID).Delete(&model.MemoryEntry{}).Error
}

func (repository *ChatRepository) CreateMemories(ctx context.Context, entries []model.MemoryEntry) error {
    if len(entries) == 0 {
        return nil
    }

    return repository.DB.WithContext(ctx).Create(&entries).Error
}

type NudgeCandidate struct {
    ChatID string
    UserID int64
    MessageID int64
    MessageAt time.Time
}

func (repository *ChatRepository) NudgeCandidates(ctx context.Context, now time.Time, limit int) ([]NudgeCandidate, error) {
    var candidates []NudgeCandidate
    err := repository.DB.WithContext(ctx).Raw(`SELECT c.id AS chat_id, c.user_id, lm.id AS message_id, lm.created_at AS message_at
    FROM chats c
    JOIN LATERAL (
      SELECT m.id, m.role, m.silence_hours, m.created_at FROM chat_messages m
      WHERE m.chat_id = c.id ORDER BY m.id DESC LIMIT 1
    ) lm ON true
    WHERE c.nudge_after_hours > 0
      AND c.updated_at <= ?::timestamptz - make_interval(hours => c.nudge_after_hours)
      AND lm.role = 'assistant' AND lm.silence_hours = 0 AND c.nudged_for <> lm.id
      AND EXISTS (SELECT 1 FROM chat_messages m WHERE m.chat_id = c.id AND m.role = 'user')
    ORDER BY c.updated_at ASC, c.id ASC LIMIT ?`, now, limit).Scan(&candidates).Error
    return candidates, err
}

func (repository *ChatRepository) ClaimNudge(ctx context.Context, chatID string, messageID int64) (bool, error) {
    result := repository.DB.WithContext(ctx).Model(&model.Chat{}).
        Where("id = ? AND nudge_after_hours > 0 AND nudged_for <> ?", chatID, messageID).
        UpdateColumn("nudged_for", messageID)
    return result.RowsAffected == 1, result.Error
}

func (repository *ChatRepository) MarkRead(ctx context.Context, chatID string, messageID int64) error {
    return repository.DB.WithContext(ctx).Model(&model.Chat{}).
        Where("id = ? AND read_until < ?", chatID, messageID).
        UpdateColumn("read_until", messageID).Error
}
