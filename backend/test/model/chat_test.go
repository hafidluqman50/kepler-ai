package model_test

import (
	"encoding/json"
	"testing"

	"github.com/hafidluqman50/keplerai-backend/src/model"
)

func TestAddSwipeKeepsTheFirstVersion(t *testing.T) {
	m := model.ChatMessage{Content: "satu", Reasoning: "r1"}
	m.AddSwipe(model.Swipe{Content: "dua", Truncated: true})
	if len(m.Swipes) != 2 || m.SwipeIndex != 1 || m.Content != "dua" || !m.Truncated || m.Reasoning != "" {
		t.Fatalf("after first swipe: %+v", m)
	}
	if m.Swipes[0].Content != "satu" || m.Swipes[0].Reasoning != "r1" {
		t.Fatalf("first version lost: %+v", m.Swipes[0])
	}
	m.Select(0)
	if m.Content != "satu" || m.Truncated {
		t.Fatalf("select 0: %+v", m)
	}
}

func TestAddSwipeIsCapped(t *testing.T) {
	m := model.ChatMessage{Content: "v0"}
	for i := 1; i <= model.MaxSwipes+5; i++ {
		m.AddSwipe(model.Swipe{Content: "v"})
	}
	if len(m.Swipes) != model.MaxSwipes || m.SwipeIndex != model.MaxSwipes-1 {
		t.Fatalf("len=%d index=%d", len(m.Swipes), m.SwipeIndex)
	}
}

func TestSetCurrentUpdatesSelectedSwipe(t *testing.T) {
	m := model.ChatMessage{Content: "a"}
	m.AddSwipe(model.Swipe{Content: "b"})
	m.SetCurrent(model.Swipe{Content: "b lanjut"})
	if m.Swipes[1].Content != "b lanjut" || m.Content != "b lanjut" {
		t.Fatalf("%+v", m)
	}
	plain := model.ChatMessage{Content: "x"}
	plain.SetCurrent(model.Swipe{Content: "x y"})
	if len(plain.Swipes) != 0 || plain.Content != "x y" {
		t.Fatalf("%+v", plain)
	}
}

func TestSwipesValueAndScan(t *testing.T) {
	var nilSwipes model.Swipes
	v, err := nilSwipes.Value()
	if err != nil || v != "[]" {
		t.Fatalf("nil value = %v, %v", v, err)
	}
	var s model.Swipes
	if err := s.Scan([]byte(`[{"content":"a","reasoning":"","truncated":true}]`)); err != nil || len(s) != 1 || !s[0].Truncated {
		t.Fatalf("scan: %v %+v", err, s)
	}
	raw, _ := json.Marshal(model.ChatMessage{})
	if string(raw) == "" {
		t.Fatal("marshal")
	}
}
