package charactersvc

import (
	"context"
	"regexp"
	"strings"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
	scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"
)

type CharacterService struct {
	Characters *repository.CharacterRepository
	Scripts    *repository.ScriptRepository
}

const maxScripts = 20

type GreetingInput struct {
	Content string `json:"content"`
}

type SaveInput struct {
	Name              string          `json:"name"`
	ChatName          string          `json:"chat_name"`
	ContentRating     string          `json:"content_rating"`
	Tagline           string          `json:"tagline"`
	DescriptionMD     string          `json:"description_md"`
	Personality       string          `json:"personality"`
	Scenario          string          `json:"scenario"`
	ExampleDialogue   string          `json:"example_dialogue"`
	AvatarURL         *string         `json:"avatar_url"`
	CoverURL          *string         `json:"cover_url"`
	Tags              []string        `json:"tags"`
	IsPublic          bool            `json:"is_public"`
	DefinitionVisible bool            `json:"definition_visible"`
	Greetings         []GreetingInput `json:"greetings"`
	// ScriptIDs are the scripts the character uses, in order (lorebooks and advanced).
	ScriptIDs []int64 `json:"script_ids"`
}

// MaxFilterTags caps how many tags one search may require.
const MaxFilterTags = 10

// ParseTags splits comma-separated tag lists, trims them, drops empties and
// case-insensitive duplicates, and keeps at most MaxFilterTags.
func ParseTags(raw ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range raw {
		for _, t := range strings.Split(r, ",") {
			t = strings.Join(strings.Fields(t), " ")
			k := strings.ToLower(t)
			if t == "" || seen[k] || len(out) >= MaxFilterTags {
				continue
			}
			seen[k] = true
			out = append(out, t)
		}
	}
	return out
}

// NormalizeQuery trims a search, collapses whitespace and caps it at 100 runes.
func NormalizeQuery(q string) string {
	q = strings.Join(strings.Fields(q), " ")
	if r := []rune(q); len(r) > 100 {
		q = string(r[:100])
	}
	return q
}

func (s *CharacterService) ListPublic(ctx context.Context, f repository.CharacterFilter) ([]model.Character, error) {
	f.Query = NormalizeQuery(f.Query)
	f.Tags = ParseTags(f.Tags...)
	return s.Characters.ListPublic(ctx, f)
}

// PublicTags lists the most used tags among characters the viewer may see.
func (s *CharacterService) PublicTags(ctx context.Context, includeLimitless bool, limit int) ([]repository.TagCount, error) {
	return s.Characters.PublicTags(ctx, includeLimitless, limit)
}

func (s *CharacterService) ListMine(ctx context.Context, userID int64) ([]model.Character, error) {
	return s.Characters.ListByCreator(ctx, userID)
}

// Get returns a character for viewerID (0 = signed out). Private characters
// are only visible to their creator; when the creator hides the definition,
// other viewers get the public page without personality and scenario.
// Scripts the viewer may not read keep their name but lose their content.
func (s *CharacterService) Get(ctx context.Context, viewerID int64, id string) (model.Character, error) {
	c, ok, err := s.Characters.FindWithDefinition(ctx, id)
	if err != nil {
		return model.Character{}, err
	}
	owner := viewerID != 0 && c.CreatorID == viewerID
	if !ok || (!c.IsPublic && !owner) {
		return model.Character{}, apperr.ErrNotFound
	}
	if !owner && !c.DefinitionVisible {
		c.Personality, c.Scenario, c.ExampleDialogue = "", "", ""
	}
	scripts, err := s.Scripts.ForCharacter(ctx, c.ID)
	if err != nil {
		return model.Character{}, err
	}
	c.Scripts = scriptsvc.RedactFor(viewerID, scripts)
	return c, nil
}

// Save creates a character when id is "", otherwise replaces the creator's own one.
func (s *CharacterService) Save(ctx context.Context, userID int64, id string, in SaveInput) (model.Character, error) {
	if err := validate(in); err != nil {
		return model.Character{}, err
	}
	c := model.Character{CreatorID: userID}
	var attached []int64
	if id != "" {
		existing, ok, err := s.Characters.FindWithDefinition(ctx, id)
		if err != nil {
			return model.Character{}, err
		}
		if !ok {
			return model.Character{}, apperr.ErrNotFound
		}
		if existing.CreatorID != userID {
			return model.Character{}, apperr.ErrForbidden
		}
		c = existing
		if attached, err = s.Characters.ScriptIDs(ctx, id); err != nil {
			return model.Character{}, err
		}
	}
	scriptIDs, err := s.checkScripts(ctx, userID, in.ScriptIDs, attached)
	if err != nil {
		return model.Character{}, err
	}
	c.Name, c.ChatName, c.Tagline = strings.TrimSpace(in.Name), strings.TrimSpace(in.ChatName), strings.TrimSpace(in.Tagline)
	c.ContentRating = in.ContentRating
	c.DescriptionMD, c.Personality, c.Scenario, c.ExampleDialogue = in.DescriptionMD, in.Personality, in.Scenario, in.ExampleDialogue
	c.AvatarURL, c.CoverURL, c.Tags = in.AvatarURL, in.CoverURL, cleanList(in.Tags)
	c.IsPublic, c.DefinitionVisible = in.IsPublic, in.DefinitionVisible

	c.Greetings = c.Greetings[:0]
	for _, g := range in.Greetings {
		if strings.TrimSpace(g.Content) != "" {
			c.Greetings = append(c.Greetings, model.CharacterGreeting{Content: g.Content})
		}
	}
	if err := s.Characters.SaveWithDefinition(ctx, &c, scriptIDs); err != nil {
		return model.Character{}, err
	}
	scripts, err := s.Scripts.ForCharacter(ctx, c.ID)
	if err != nil {
		return model.Character{}, err
	}
	c.Scripts = scriptsvc.RedactFor(userID, scripts)
	return c, nil
}

// checkScripts dedupes ids and makes sure the user may use each one: their
// own, a public one, or one the character already had (so a script that
// went private later does not block editing the character).
func (s *CharacterService) checkScripts(ctx context.Context, userID int64, ids, attached []int64) ([]int64, error) {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) > maxScripts {
		return nil, apperr.Invalidf("a character can use at most 20 scripts")
	}
	found, err := s.Scripts.FindMany(ctx, out)
	if err != nil {
		return nil, err
	}
	had := map[int64]bool{}
	for _, id := range attached {
		had[id] = true
	}
	ok := map[int64]bool{}
	for _, sc := range found {
		ok[sc.ID] = sc.OwnerID == userID || sc.IsPublic || had[sc.ID]
	}
	for _, id := range out {
		if !ok[id] {
			return nil, apperr.Invalidf("one of the scripts does not exist or is private")
		}
	}
	return out, nil
}

func (s *CharacterService) Delete(ctx context.Context, userID int64, id string) error {
	deleted, err := s.Characters.Delete(ctx, userID, id)
	if err != nil {
		return err
	}
	if !deleted {
		return apperr.ErrNotFound
	}
	return nil
}

var tagPattern = regexp.MustCompile(`^[\p{L}\p{N} ]{3,21}$`)

func validate(in SaveInput) error {
	if n := len([]rune(strings.TrimSpace(in.Name))); n == 0 || n > 80 {
		return apperr.Invalidf("name must be 1-80 characters")
	}
	if len([]rune(strings.TrimSpace(in.ChatName))) > 80 {
		return apperr.Invalidf("chat name must be at most 80 characters")
	}
	if strings.TrimSpace(in.Tagline) == "" {
		return apperr.Invalidf("bio is required")
	}
	if strings.TrimSpace(in.Personality) == "" {
		return apperr.Invalidf("personality is required")
	}
	if in.ContentRating != "limited" && in.ContentRating != "limitless" {
		return apperr.Invalidf("content_rating must be limited or limitless")
	}
	tags := cleanList(in.Tags)
	if len(tags) > 10 {
		return apperr.Invalidf("at most 10 tags")
	}
	for _, t := range tags {
		if !tagPattern.MatchString(t) {
			return apperr.Invalidf("tags use letters, numbers and spaces only, 3-21 characters")
		}
	}
	if len([]rune(in.Tagline)) > 160 {
		return apperr.Invalidf("tagline must be at most 160 characters")
	}
	if len(in.Greetings) == 0 {
		return apperr.Invalidf("at least one greeting is required")
	}
	if len(in.Greetings) > 10 {
		return apperr.Invalidf("at most 10 greetings")
	}
	return nil
}

func cleanList(items []string) []string {
	out := make([]string, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		it = strings.TrimSpace(it)
		k := strings.ToLower(it)
		if it == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, it)
	}
	return out
}
