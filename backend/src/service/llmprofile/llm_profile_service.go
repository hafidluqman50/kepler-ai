// Package llmprofilesvc manages each user's LLM connection profiles.
package llmprofilesvc

// Owns: validating and storing profiles (API key encrypted), choosing the
// active one, testing a connection, listing a provider's models, and building
// the LLM client a chat reply uses.
// Does not own: the HTTP calls themselves (service/external).

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/secret"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
	"github.com/hafidluqman50/keplerai-backend/src/service/external"
)

const maxProfiles = 20

type LLMProfileService struct {
	Profiles *repository.LLMProfileRepository
	Box      *secret.Box
	// AllowPrivate lets base URLs point at localhost / LAN (development only).
	AllowPrivate bool
}

// View is what the API returns: never the key itself.
type View struct {
	model.LLMProfile
	HasAPIKey bool `json:"has_api_key"`
}

func view(p model.LLMProfile) View { return View{LLMProfile: p, HasAPIKey: p.HasAPIKey()} }

func (s *LLMProfileService) List(ctx context.Context, userID int64) ([]View, error) {
	list, err := s.Profiles.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(list))
	for i, p := range list {
		out[i] = view(p)
	}
	return out, nil
}

type SaveInput struct {
	Name    string
	BaseURL string
	// APIKey: nil keeps the stored key, "" removes it, anything else replaces it.
	APIKey       *string
	Model        string
	CustomPrompt string
	IsActive     bool
}

func (s *LLMProfileService) Save(ctx context.Context, userID, id int64, in SaveInput) (View, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return View{}, apperr.Invalidf("name must be 1-60 characters")
	}
	base, err := s.normalizeURL(in.BaseURL)
	if err != nil {
		return View{}, err
	}
	modelName := strings.TrimSpace(in.Model)
	if modelName == "" || len(modelName) > 200 {
		return View{}, apperr.Invalidf("model must be 1-200 characters")
	}
	if utf8.RuneCountInString(in.CustomPrompt) > 20000 {
		return View{}, apperr.Invalidf("custom prompt must be at most 20000 characters")
	}

	p := model.LLMProfile{UserID: userID}
	if id != 0 {
		existing, ok, err := s.Profiles.FindOwned(ctx, userID, id)
		if err != nil {
			return View{}, err
		}
		if !ok {
			return View{}, apperr.ErrNotFound
		}
		p = existing
	} else {
		n, err := s.Profiles.Count(ctx, userID)
		if err != nil {
			return View{}, err
		}
		if n >= maxProfiles {
			return View{}, apperr.Invalidf("you can keep at most 20 LLM profiles")
		}
		// The first profile becomes active so chat works right away.
		if n == 0 {
			in.IsActive = true
		}
	}
	if in.APIKey != nil {
		key := strings.TrimSpace(*in.APIKey)
		if len(key) > 1000 {
			return View{}, apperr.Invalidf("API key is too long")
		}
		if key == "" {
			p.APIKeyEnc, p.APIKeyHint = nil, ""
		} else {
			sealed, err := s.Box.Seal(key)
			if err != nil {
				return View{}, err
			}
			p.APIKeyEnc, p.APIKeyHint = sealed, hint(key)
		}
	}
	p.Name, p.BaseURL, p.Model, p.CustomPrompt = name, base, modelName, strings.TrimSpace(in.CustomPrompt)
	// Keeping an already-active profile active when the form sends false would
	// leave the user with none; only Activate or Delete move the flag away.
	p.IsActive = p.IsActive || in.IsActive
	if err := s.Profiles.Save(ctx, &p); err != nil {
		return View{}, err
	}
	return view(p), nil
}

func (s *LLMProfileService) Activate(ctx context.Context, userID, id int64) (View, error) {
	p, ok, err := s.Profiles.FindOwned(ctx, userID, id)
	if err != nil {
		return View{}, err
	}
	if !ok {
		return View{}, apperr.ErrNotFound
	}
	p.IsActive = true
	if err := s.Profiles.Save(ctx, &p); err != nil {
		return View{}, err
	}
	return view(p), nil
}

func (s *LLMProfileService) Delete(ctx context.Context, userID, id int64) error {
	return s.Profiles.Delete(ctx, userID, id)
}

// ErrNotConfigured means the user has no active profile yet.
var ErrNotConfigured = errors.New("llm not configured")

// Active returns a client for the user's active profile and its custom prompt.
func (s *LLMProfileService) Active(ctx context.Context, userID int64) (*external.LLMClient, string, error) {
	p, ok, err := s.Profiles.FindActive(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", ErrNotConfigured
	}
	c, err := s.client(p.BaseURL, p.APIKeyEnc, "", p.Model)
	return c, p.CustomPrompt, err
}

// ActivePrompt is the custom prompt of the active profile, "" when none.
func (s *LLMProfileService) ActivePrompt(ctx context.Context, userID int64) string {
	if p, ok, err := s.Profiles.FindActive(ctx, userID); err == nil && ok {
		return p.CustomPrompt
	}
	return ""
}

// ProbeInput describes a connection to try. When ProfileID is set and APIKey
// is nil, the stored key of that profile is used, so the form can be tested
// without typing the key again.
type ProbeInput struct {
	ProfileID int64
	BaseURL   string
	APIKey    *string
	Model     string
}

type TestResult struct {
	Reply     string `json:"reply"`
	LatencyMS int64  `json:"latency_ms"`
}

func (s *LLMProfileService) Test(ctx context.Context, userID int64, in ProbeInput) (TestResult, error) {
	c, err := s.probeClient(ctx, userID, in, true)
	if err != nil {
		return TestResult{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	start := time.Now()
	reply, err := c.Complete(ctx, []external.Message{{Role: "user", Content: "Reply with the single word: OK"}},
		external.Params{Temperature: 0, MaxTokens: 8})
	if err != nil {
		return TestResult{}, providerError(err)
	}
	if r := []rune(strings.TrimSpace(reply)); len(r) > 80 {
		reply = string(r[:80]) + "…"
	}
	return TestResult{Reply: strings.TrimSpace(reply), LatencyMS: time.Since(start).Milliseconds()}, nil
}

func (s *LLMProfileService) Models(ctx context.Context, userID int64, in ProbeInput) ([]string, error) {
	c, err := s.probeClient(ctx, userID, in, false)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	ids, err := c.ListModels(ctx)
	if err != nil {
		return nil, providerError(err)
	}
	return ids, nil
}

func (s *LLMProfileService) probeClient(ctx context.Context, userID int64, in ProbeInput, needModel bool) (*external.LLMClient, error) {
	base, err := s.normalizeURL(in.BaseURL)
	if err != nil {
		return nil, err
	}
	modelName := strings.TrimSpace(in.Model)
	if needModel && modelName == "" {
		return nil, apperr.Invalidf("choose a model first")
	}
	var sealed []byte
	plain := ""
	switch {
	case in.APIKey != nil:
		plain = strings.TrimSpace(*in.APIKey)
	case in.ProfileID != 0:
		p, ok, err := s.Profiles.FindOwned(ctx, userID, in.ProfileID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, apperr.ErrNotFound
		}
		sealed = p.APIKeyEnc
	}
	return s.client(base, sealed, plain, modelName)
}

func (s *LLMProfileService) client(base string, sealed []byte, plain, modelName string) (*external.LLMClient, error) {
	key := plain
	if len(sealed) > 0 {
		k, err := s.Box.Open(sealed)
		if err != nil {
			return nil, err
		}
		key = k
	}
	return external.NewLLMClientWith(
		external.LLMConfig{BaseURL: base, APIKey: key, Model: modelName},
		external.SafeHTTPClient(s.AllowPrivate, 5*time.Minute),
	), nil
}

// normalizeURL accepts what people paste: with or without /chat/completions,
// with a trailing slash. Outside development it must be https.
func (s *LLMProfileService) normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimRight(raw, "/")
	raw = strings.TrimSuffix(raw, "/chat/completions")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", apperr.Invalidf("base URL must look like https://api.example.com/v1")
	}
	if u.Scheme == "http" && !s.AllowPrivate {
		return "", apperr.Invalidf("base URL must use https")
	}
	if u.User != nil {
		return "", apperr.Invalidf("put the key in the API key field, not in the URL")
	}
	if len(raw) > 500 {
		return "", apperr.Invalidf("base URL is too long")
	}
	u.RawQuery, u.Fragment = "", ""
	return u.String(), nil
}

// providerError turns network and provider failures into messages the user can act on.
func providerError(err error) error {
	var up *external.UpstreamError
	switch {
	case errors.As(err, &up):
		return apperr.Invalidf(up.Error())
	case errors.Is(err, external.ErrBlockedAddress):
		return apperr.Invalidf(external.ErrBlockedAddress.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return apperr.Invalidf("the provider did not answer in time")
	default:
		return apperr.Invalidf("could not reach the provider: check the base URL")
	}
}

// ProviderError is exported for the chat service, which streams replies.
func ProviderError(err error) error { return providerError(err) }

func hint(key string) string {
	r := []rune(key)
	if len(r) < 10 {
		return "••••"
	}
	return string(r[:3]) + "…" + string(r[len(r)-4:])
}
