package chat_test

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "testing"
)

func addGreetings(t *testing.T, fixture compactionFixture, contents ...string) string {
    t.Helper()
    var character model.Character
    fixture.database.Where("id = ?", fixture.chat.CharacterID).First(&character)
    for index, content := range contents {
        fixture.database.Create(&model.CharacterGreeting{CharacterID: character.ID, Position: index, Content: content})
    }

    return character.ID
}

func TestStart_PutsEveryGreetingInTheFirstMessage(t *testing.T) {
    fixture := newCompactionFixture(t, 0)
    characterID := addGreetings(t, fixture, "Greeting A", "Greeting B", "Greeting C")
    started, err := fixture.services.Chats.Start(context.Background(), fixture.user.ID, chat.StartInput{CharacterID: characterID, GreetingIndex: 1})
    if err != nil {
        t.Fatalf("expected a chat, got %v", err)
    }

    detail, err := fixture.services.Chats.Get(context.Background(), fixture.user.ID, started.ID)
    if err != nil || len(detail.Messages) != 1 {
        t.Fatalf("expected one first message, got %v %v", len(detail.Messages), err)
    }

    first := detail.Messages[0]
    if len(first.Swipes) != 3 || first.SwipeIndex != 1 || first.Content != "Greeting B" {
        t.Fatalf("expected three greeting versions with B selected, got %+v", first)
    }
}

func TestGet_RepairsAnUntouchedGreetingChatOnly(t *testing.T) {
    fixture := newCompactionFixture(t, 0)
    addGreetings(t, fixture, "Greeting A", "Greeting B")
    message := model.ChatMessage{ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Greeting B"}
    fixture.database.Create(&message)

    detail, err := fixture.services.Chats.Get(context.Background(), fixture.user.ID, fixture.chat.ID)
    if err != nil || len(detail.Messages[0].Swipes) != 2 || detail.Messages[0].SwipeIndex != 1 {
        t.Fatalf("expected the greeting repaired with B selected, got %+v %v", detail.Messages, err)
    }

    var saved model.ChatMessage
    fixture.database.Where("id = ?", message.ID).First(&saved)
    if len(saved.Swipes) != 2 {
        t.Fatalf("expected the repair saved, got %+v", saved)
    }

    replied := newCompactionFixture(t, 0)
    addGreetings(t, replied, "Greeting A", "Greeting B")
    replied.database.Create(&model.ChatMessage{ChatID: replied.chat.ID, Role: model.RoleAssistant, Content: "Greeting A"})
    replied.database.Create(&model.ChatMessage{ChatID: replied.chat.ID, Role: model.RoleUser, Content: "hi"})
    detail, _ = replied.services.Chats.Get(context.Background(), replied.user.ID, replied.chat.ID)
    if len(detail.Messages[0].Swipes) != 0 {
        t.Fatalf("expected a chat with a reply left alone, got %+v", detail.Messages[0])
    }
}
