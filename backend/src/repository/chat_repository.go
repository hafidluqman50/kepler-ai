package repository

import (
	"context"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type ChatRepository struct {
	DB *gorm.DB
}

func (r *ChatRepository) Create(ctx context.Context, chat *model.Chat, first *model.ChatMessage) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(chat).Error; err != nil {
			return err
		}
		if first == nil {
			return nil
		}
		first.ChatID = chat.ID
		return tx.Create(first).Error
	})
}

func (r *ChatRepository) ListByUser(ctx context.Context, userID int64) ([]model.Chat, error) {
	var chats []model.Chat
	err := r.DB.WithContext(ctx).Where("user_id = ?", userID).Order("updated_at DESC").Limit(100).Find(&chats).Error
	return chats, err
}

func (r *ChatRepository) FindOwned(ctx context.Context, userID, id int64) (model.Chat, bool, error) {
	var chat model.Chat
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&chat).Error)
	return chat, ok, err
}

func (r *ChatRepository) Update(ctx context.Context, chat *model.Chat) error {
	return r.DB.WithContext(ctx).Save(chat).Error
}

func (r *ChatRepository) Messages(ctx context.Context, chatID int64) ([]model.ChatMessage, error) {
	var messages []model.ChatMessage
	err := r.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id ASC").Find(&messages).Error
	return messages, err
}

func (r *ChatRepository) AddMessage(ctx context.Context, msg *model.ChatMessage) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(msg).Error; err != nil {
			return err
		}
		return tx.Model(&model.Chat{}).Where("id = ?", msg.ChatID).Update("updated_at", gorm.Expr("NOW()")).Error
	})
}

// DeleteLastAssistant removes the newest assistant message, used by "regenerate".
func (r *ChatRepository) DeleteLastAssistant(ctx context.Context, chatID int64) error {
	sub := r.DB.Model(&model.ChatMessage{}).Select("MAX(id)").Where("chat_id = ? AND role = ?", chatID, model.RoleAssistant)
	return r.DB.WithContext(ctx).Where("id = (?)", sub).Delete(&model.ChatMessage{}).Error
}

func (r *ChatRepository) Memories(ctx context.Context, chatID int64) ([]model.MemoryEntry, error) {
	var entries []model.MemoryEntry
	err := r.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id ASC").Find(&entries).Error
	return entries, err
}

func (r *ChatRepository) ReplaceMemory(ctx context.Context, chatID int64, summary string, entries []model.MemoryEntry) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Chat{}).Where("id = ?", chatID).Update("memory_summary", summary).Error; err != nil {
			return err
		}
		if err := tx.Where("chat_id = ?", chatID).Delete(&model.MemoryEntry{}).Error; err != nil {
			return err
		}
		for i := range entries {
			entries[i].ID, entries[i].ChatID = 0, chatID
		}
		if len(entries) == 0 {
			return nil
		}
		return tx.Create(&entries).Error
	})
}
