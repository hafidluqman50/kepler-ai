package chat

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
)

func greetingMessage(greetings []model.CharacterGreeting, index int) *model.ChatMessage {
    message := &model.ChatMessage{Role: model.RoleAssistant}
    if len(greetings) == 1 {
        message.Content = greetings[0].Content
        return message
    }

    for _, greeting := range greetings {
        message.Swipes = append(message.Swipes, model.Swipe{Content: greeting.Content})
    }

    message.Select(index)
    return message
}
