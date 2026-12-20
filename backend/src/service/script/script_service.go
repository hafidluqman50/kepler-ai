// Package scriptsvc manages scripts: reusable lorebooks and advanced
// JavaScript scripts that characters use.
package scriptsvc

// Owns: validation, who may see or edit a script, and the dry-run used by
// the editor. Does not own: the sandbox (src/scripting) or applying scripts
// to a prompt (service/chat).

import (
	"context"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/scripting"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
	"github.com/lib/pq"
)

// Themes are the colour swatches a script can wear (the frontend maps names to colours).
var Themes = map[string]bool{
	"purple": true, "indigo": true, "sky": true, "teal": true, "green": true, "emerald": true,
	"jade": true, "orange": true, "amber": true, "red": true, "pink": true,
}

const maxEntries = 200

type ScriptService struct {
	Scripts *repository.ScriptRepository
}

type EntryInput struct {
	Title        string   `json:"title"`
	Keys         []string `json:"keys"`
	Content      string   `json:"content"`
	AlwaysActive bool     `json:"always_active"`
	Enabled      *bool    `json:"enabled"` // nil = true
	Priority     int      `json:"priority"`
}

type SaveInput struct {
	Name         string       `json:"name"`
	Kind         string       `json:"kind"`
	Theme        string       `json:"theme"`
	Description  string       `json:"description"`
	ImageURL     *string      `json:"image_url"`
	MessageDepth int          `json:"message_depth"`
	Code         string       `json:"code"`
	IsPublic     bool         `json:"is_public"`
	Entries      []EntryInput `json:"entries"`
}

func (s *ScriptService) ListMine(ctx context.Context, userID int64) ([]model.Script, error) {
	return s.Scripts.ListByOwner(ctx, userID)
}

func (s *ScriptService) ListPublic(ctx context.Context, f repository.ScriptFilter) ([]model.Script, error) {
	if f.Kind != "" && f.Kind != model.ScriptLorebook && f.Kind != model.ScriptAdvanced {
		f.Kind = ""
	}
	return s.Scripts.ListPublic(ctx, f)
}

// Get returns a script its owner, or anyone when it is public.
func (s *ScriptService) Get(ctx context.Context, viewerID, id int64) (model.Script, error) {
	sc, ok, err := s.Scripts.Find(ctx, id)
	if err != nil {
		return model.Script{}, err
	}
	if !ok || (!sc.IsPublic && sc.OwnerID != viewerID) {
		return model.Script{}, apperr.ErrNotFound
	}
	return sc, nil
}

func (s *ScriptService) Save(ctx context.Context, userID, id int64, in SaveInput) (model.Script, error) {
	if err := validate(&in); err != nil {
		return model.Script{}, err
	}
	sc := model.Script{OwnerID: userID}
	if id != 0 {
		existing, ok, err := s.Scripts.Find(ctx, id)
		if err != nil {
			return model.Script{}, err
		}
		if !ok {
			return model.Script{}, apperr.ErrNotFound
		}
		if existing.OwnerID != userID {
			return model.Script{}, apperr.ErrForbidden
		}
		sc = existing
	}
	sc.Name, sc.Kind, sc.Theme = strings.TrimSpace(in.Name), in.Kind, in.Theme
	sc.Description, sc.ImageURL, sc.MessageDepth, sc.IsPublic = strings.TrimSpace(in.Description), in.ImageURL, in.MessageDepth, in.IsPublic
	sc.Code, sc.Entries = "", nil
	if in.Kind == model.ScriptAdvanced {
		sc.Code = in.Code
	} else {
		for _, e := range in.Entries {
			enabled := e.Enabled == nil || *e.Enabled
			sc.Entries = append(sc.Entries, model.ScriptEntry{
				Title: strings.TrimSpace(e.Title), Keys: cleanKeys(e.Keys), Content: strings.TrimSpace(e.Content),
				AlwaysActive: e.AlwaysActive, Enabled: enabled, Priority: e.Priority,
			})
		}
	}
	if err := s.Scripts.SaveWithEntries(ctx, &sc); err != nil {
		return model.Script{}, err
	}
	return sc, nil
}

func (s *ScriptService) Delete(ctx context.Context, userID, id int64) error {
	deleted, err := s.Scripts.Delete(ctx, userID, id)
	if err != nil {
		return err
	}
	if !deleted {
		return apperr.ErrNotFound
	}
	return nil
}

// RunInput is a dry run from the editor: unsaved code against a sample chat.
type RunInput struct {
	Code         string              `json:"code"`
	MessageDepth int                 `json:"message_depth"`
	CharName     string              `json:"char_name"`
	UserName     string              `json:"user_name"`
	Personality  string              `json:"personality"`
	Scenario     string              `json:"scenario"`
	Messages     []scripting.Message `json:"messages"`
}

func (s *ScriptService) Run(in RunInput) (scripting.Output, error) {
	if len(in.Messages) > 20 {
		return scripting.Output{}, apperr.Invalidf("at most 20 sample messages")
	}
	for i, m := range in.Messages {
		if utf8.RuneCountInString(m.Text) > 4000 {
			return scripting.Output{}, apperr.Invalidf("sample messages must be at most 4000 characters")
		}
		if m.Role != "user" && m.Role != "char" {
			in.Messages[i].Role = "user"
		}
	}
	if len(in.Personality) > 20000 || len(in.Scenario) > 20000 {
		return scripting.Output{}, apperr.Invalidf("sample personality and scenario must be at most 20000 characters")
	}
	if in.MessageDepth < 1 || in.MessageDepth > 10 {
		in.MessageDepth = 3
	}
	msgs := in.Messages
	if len(msgs) > in.MessageDepth {
		msgs = msgs[len(msgs)-in.MessageDepth:]
	}
	return scripting.Run(in.Code, scripting.Input{
		CharName: orDefault(in.CharName, "Karakter"), UserName: orDefault(in.UserName, "Kamu"),
		Personality: in.Personality, Scenario: in.Scenario, Messages: msgs, MessageCount: len(in.Messages),
	}, 250*time.Millisecond), nil
}

func validate(in *SaveInput) error {
	if n := utf8.RuneCountInString(strings.TrimSpace(in.Name)); n == 0 || n > 100 {
		return apperr.Invalidf("name must be 1-100 characters")
	}
	if in.Kind != model.ScriptLorebook && in.Kind != model.ScriptAdvanced {
		return apperr.Invalidf("kind must be lorebook or advanced")
	}
	if in.Theme == "" {
		in.Theme = "purple"
	}
	if !Themes[in.Theme] {
		return apperr.Invalidf("unknown theme")
	}
	if utf8.RuneCountInString(in.Description) > 500 {
		return apperr.Invalidf("description must be at most 500 characters")
	}
	if in.MessageDepth == 0 {
		in.MessageDepth = 3
	}
	if in.MessageDepth < 1 || in.MessageDepth > 10 {
		return apperr.Invalidf("message depth must be 1-10")
	}
	if in.ImageURL != nil {
		v := strings.TrimSpace(*in.ImageURL)
		if v == "" {
			in.ImageURL = nil
		} else if u, err := url.Parse(v); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(v) > 2000 {
			return apperr.Invalidf("image must be an http(s) URL")
		} else {
			in.ImageURL = &v
		}
	}
	if in.Kind == model.ScriptAdvanced {
		if err := scripting.Validate(in.Code); err != nil {
			return apperr.Invalidf(err.Error())
		}
		return nil
	}
	if len(in.Entries) > maxEntries {
		return apperr.Invalidf("at most 200 entries")
	}
	for _, e := range in.Entries {
		if t := utf8.RuneCountInString(strings.TrimSpace(e.Title)); t == 0 || t > 120 {
			return apperr.Invalidf("every entry needs a title of at most 120 characters")
		}
		if strings.TrimSpace(e.Content) == "" || utf8.RuneCountInString(e.Content) > 8000 {
			return apperr.Invalidf("entry content must be 1-8000 characters")
		}
		keys := cleanKeys(e.Keys)
		if len(keys) > 20 {
			return apperr.Invalidf("an entry can have at most 20 keys")
		}
		for _, k := range keys {
			if utf8.RuneCountInString(k) > 60 {
				return apperr.Invalidf("keys must be at most 60 characters")
			}
		}
		if !e.AlwaysActive && len(keys) == 0 {
			return apperr.Invalidf("an entry needs at least one key unless it is always active")
		}
		if e.Priority < -100 || e.Priority > 100 {
			return apperr.Invalidf("priority must be between -100 and 100")
		}
	}
	return nil
}

// RedactFor hides the content of scripts the viewer may not read: someone
// else's private script keeps its name and kind (so a character page can
// list it) but loses code and entry text.
func RedactFor(viewerID int64, list []model.Script) []model.Script {
	out := make([]model.Script, len(list))
	for i, sc := range list {
		if !sc.IsPublic && sc.OwnerID != viewerID {
			sc.Code = ""
			entries := make([]model.ScriptEntry, len(sc.Entries))
			for j, e := range sc.Entries {
				entries[j] = model.ScriptEntry{Title: e.Title, Keys: pq.StringArray{}, Enabled: e.Enabled}
			}
			sc.Entries = entries
		}
		out[i] = sc
	}
	return out
}

func cleanKeys(keys []string) []string {
	out := make([]string, 0, len(keys))
	seen := map[string]bool{}
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" || seen[strings.ToLower(k)] {
			continue
		}
		seen[strings.ToLower(k)] = true
		out = append(out, k)
	}
	return out
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
