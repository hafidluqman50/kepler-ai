package model_test

import (
    "encoding/json"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "testing"
)

func TestChatMessage_AddSwipeKeepsTheFirstVersion(t *testing.T) {
    message := model.ChatMessage{Content: "satu", Reasoning: "r1"}
    message.AddSwipe(model.Swipe{Content: "dua", Truncated: true})
    if len(message.Swipes) != 2 || message.SwipeIndex != 1 || message.Content != "dua" || !message.Truncated || message.Reasoning != "" {
        t.Fatalf("expected one swipe after the first AddSwipe, got %+v", message)
    }

    if message.Swipes[0].Content != "satu" || message.Swipes[0].Reasoning != "r1" {
        t.Fatalf("expected the first version kept, got %+v", message.Swipes[0])
    }

    message.Select(0)
    if message.Content != "satu" || message.Truncated {
        t.Fatalf("expected swipe 0 selected, got %+v", message)
    }
}

func TestChatMessage_AddSwipeIsCapped(t *testing.T) {
    message := model.ChatMessage{Content: "v0"}
    for index := 1; index <= model.MaxSwipes+5; index++ {
        message.AddSwipe(model.Swipe{Content: "v"})
    }

    if len(message.Swipes) != model.MaxSwipes || message.SwipeIndex != model.MaxSwipes-1 {
        t.Fatalf("expected the cap with the newest selected, got len %d index %d", len(message.Swipes), message.SwipeIndex)
    }
}

func TestChatMessage_SetCurrentUpdatesTheSelectedSwipe(t *testing.T) {
    message := model.ChatMessage{Content: "a"}
    message.AddSwipe(model.Swipe{Content: "b"})
    message.SetCurrent(model.Swipe{Content: "b lanjut"})
    if message.Swipes[1].Content != "b lanjut" || message.Content != "b lanjut" {
        t.Fatalf("expected the selected swipe updated, got %+v", message)
    }

    plain := model.ChatMessage{Content: "x"}
    plain.SetCurrent(model.Swipe{Content: "x y"})
    if len(plain.Swipes) != 0 || plain.Content != "x y" {
        t.Fatalf("expected a message without swipes untouched, got %+v", plain)
    }
}

func TestSwipes_RoundTripThroughTheDatabase(t *testing.T) {
    var nilSwipes model.Swipes
    value, err := nilSwipes.Value()
    if err != nil || value != "[]" {
        t.Fatalf("expected nil swipes stored as [], got %v (%v)", value, err)
    }

    var swipes model.Swipes
    if err := swipes.Scan([]byte(`[{"content":"a","reasoning":"","truncated":true}]`)); err != nil || len(swipes) != 1 || !swipes[0].Truncated {
        t.Fatalf("expected swipes scanned back, got %+v (%v)", swipes, err)
    }

    raw, _ := json.Marshal(model.ChatMessage{})
    if string(raw) == "" {
        t.Fatal("expected swipes to marshal as JSON")
    }
}
