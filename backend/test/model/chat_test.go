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

func TestToolActivities_RoundTripThroughTheDatabase(t *testing.T) {
    activities := model.ToolActivities{{ID: "call_1", Name: "web_search", Query: "BBCA", Status: model.ToolDone, Sources: []model.ToolSource{{Title: "IDX", URL: "https://idx.co.id"}}}}
    value, err := activities.Value()
    if err != nil {
        t.Fatalf("expected a value, got %v", err)
    }

    var scanned model.ToolActivities
    if err := scanned.Scan(value); err != nil || len(scanned) != 1 || scanned[0].Sources[0].URL != "https://idx.co.id" {
        t.Fatalf("expected the card back, got %+v (%v)", scanned, err)
    }

    var empty model.ToolActivities
    if value, _ := empty.Value(); value != "[]" {
        t.Fatalf("expected nil stored as [], got %v", value)
    }

    var images model.Images
    if err := images.Scan(nil); err != nil || images == nil || len(images) != 0 {
        t.Fatalf("expected NULL scanned as empty images, got %v (%v)", images, err)
    }
}

func TestChatMessage_SwipeKeepsItsToolCards(t *testing.T) {
    message := model.ChatMessage{Content: "first", Tools: model.ToolActivities{{ID: "a", Status: model.ToolDone}}}
    message.AddSwipe(model.Swipe{Content: "second"})
    if len(message.Tools) != 0 {
        t.Fatalf("expected the new swipe without cards, got %+v", message.Tools)
    }

    message.Select(0)
    if len(message.Tools) != 1 || message.Tools[0].ID != "a" {
        t.Fatalf("expected the first swipe's card back, got %+v", message.Tools)
    }
}
