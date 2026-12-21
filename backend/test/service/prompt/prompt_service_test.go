package promptsvc_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"
)

// memStore is an in-memory promptsvc.Store (per-test state).
type memStore struct {
	rows   []model.Prompt
	nextID int64
}

func (m *memStore) ListByUser(_ context.Context, userID int64) ([]model.Prompt, error) {
	var out []model.Prompt
	for _, p := range m.rows {
		if p.UserID == userID {
			out = append(out, p)
		}
	}
	return out, nil
}
func (m *memStore) FindOwned(_ context.Context, userID, id int64) (model.Prompt, bool, error) {
	for _, p := range m.rows {
		if p.UserID == userID && p.ID == id {
			return p, true, nil
		}
	}
	return model.Prompt{}, false, nil
}
func (m *memStore) FindActive(_ context.Context, userID int64) (model.Prompt, bool, error) {
	for _, p := range m.rows {
		if p.UserID == userID && p.IsActive {
			return p, true, nil
		}
	}
	return model.Prompt{}, false, nil
}
func (m *memStore) Save(_ context.Context, p *model.Prompt) error {
	if p.IsActive {
		for i := range m.rows {
			if m.rows[i].UserID == p.UserID && m.rows[i].ID != p.ID {
				m.rows[i].IsActive = false
			}
		}
	}
	if p.ID == 0 {
		m.nextID++
		p.ID = m.nextID
		m.rows = append(m.rows, *p)
		return nil
	}
	for i := range m.rows {
		if m.rows[i].ID == p.ID {
			m.rows[i] = *p
		}
	}
	return nil
}
func (m *memStore) SetActive(_ context.Context, userID int64, id *int64) (bool, error) {
	if id != nil {
		if _, ok, _ := m.FindOwned(context.Background(), userID, *id); !ok {
			return false, nil
		}
	}
	for i := range m.rows {
		if m.rows[i].UserID == userID {
			m.rows[i].IsActive = id != nil && m.rows[i].ID == *id
		}
	}
	return true, nil
}
func (m *memStore) Delete(_ context.Context, userID, id int64) error {
	out := m.rows[:0]
	for _, p := range m.rows {
		if !(p.UserID == userID && p.ID == id) {
			out = append(out, p)
		}
	}
	m.rows = out
	return nil
}

func TestValidate(t *testing.T) {
	cases := []struct {
		in promptsvc.SaveInput
		ok bool
	}{
		{promptsvc.SaveInput{Title: " Uchiha ", Content: " be a narrator "}, true},
		{promptsvc.SaveInput{Title: "", Content: "x"}, false},
		{promptsvc.SaveInput{Title: "t", Content: "   "}, false},
		{promptsvc.SaveInput{Title: strings.Repeat("a", promptsvc.MaxTitle+1), Content: "x"}, false},
		{promptsvc.SaveInput{Title: "t", Content: strings.Repeat("é", promptsvc.MaxContent)}, true},
		{promptsvc.SaveInput{Title: "t", Content: strings.Repeat("é", promptsvc.MaxContent+1)}, false},
	}
	for i, c := range cases {
		title, _, err := promptsvc.Validate(c.in)
		if (err == nil) != c.ok {
			t.Errorf("case %d: err=%v want ok=%v", i, err, c.ok)
		}
		if c.ok && title != strings.TrimSpace(c.in.Title) {
			t.Errorf("case %d: title not trimmed: %q", i, title)
		}
	}
}

func TestActiveFollowsSetActive(t *testing.T) {
	ctx := context.Background()
	s := &promptsvc.PromptService{Prompts: &memStore{}}
	a, _ := s.Save(ctx, 1, 0, promptsvc.SaveInput{Title: "A", Content: "aaa", IsActive: true})
	b, _ := s.Save(ctx, 1, 0, promptsvc.SaveInput{Title: "B", Content: "bbb", IsActive: true})
	if title, _, ok, _ := s.Active(ctx, 1); !ok || title != "B" {
		t.Fatalf("active = %q %v, want B", title, ok)
	}
	if err := s.SetActive(ctx, 1, &a.ID); err != nil {
		t.Fatal(err)
	}
	if title, content, ok, _ := s.Active(ctx, 1); !ok || title != "A" || content != "aaa" {
		t.Fatalf("active = %q %q %v, want A", title, content, ok)
	}
	if err := s.SetActive(ctx, 1, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := s.Active(ctx, 1); ok {
		t.Fatal("nil must clear the active prompt")
	}
	if err := s.SetActive(ctx, 2, &b.ID); err == nil {
		t.Fatal("another user's prompt must not be activatable")
	}
	if _, err := s.Save(ctx, 2, a.ID, promptsvc.SaveInput{Title: "X", Content: "y"}); err == nil {
		t.Fatal("another user's prompt must not be editable")
	}
}
