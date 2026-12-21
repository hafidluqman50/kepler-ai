package chat

// Owns: chat lifecycle (start, settings, memory) and one reply turn: save the
// user message, build the prompt, stream the model, save the reply.
// Does not own: prompt layout (prompt_builder.go) or the HTTP/SSE framing
// (http/handlers/chat).

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hafidluqman50/keplerai-backend/src/logger"
	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/scripting"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
	"github.com/hafidluqman50/keplerai-backend/src/service/external"
)

// LLMSource gives the client for a user's active LLM profile
// (service/llmprofile) and that profile's custom prompt ("" = default).
type LLMSource interface {
	Active(ctx context.Context, userID int64) (*external.LLMClient, error)
}

// PromptSource gives the user's active prompt; ok is false when none is
// active and DefaultGlobalPrompt applies. Implemented by promptsvc.
type PromptSource interface {
	Active(ctx context.Context, userID int64) (title, content string, ok bool, err error)
}

type ChatService struct {
	Chats      *repository.ChatRepository
	Characters *repository.CharacterRepository
	Personas   *repository.PersonaRepository
	Scripts    *repository.ScriptRepository
	LLM        LLMSource
	Prompts    PromptSource
}

type StartInput struct {
	CharacterID   string
	PersonaID     *int64
	GreetingIndex int
}

func (s *ChatService) Start(ctx context.Context, userID int64, in StartInput) (model.Chat, error) {
	character, ok, err := s.Characters.FindWithDefinition(ctx, in.CharacterID)
	if err != nil {
		return model.Chat{}, err
	}
	if !ok || (!character.IsPublic && character.CreatorID != userID) {
		return model.Chat{}, apperr.ErrNotFound
	}
	personaID := in.PersonaID
	if personaID != nil {
		if _, ok, err := s.Personas.FindOwned(ctx, userID, *personaID); err != nil || !ok {
			return model.Chat{}, apperr.Invalidf("persona not found")
		}
	} else if def, ok, err := s.Personas.FindDefault(ctx, userID); err == nil && ok {
		personaID = &def.ID
	}

	chat := model.Chat{
		UserID: userID, CharacterID: character.ID, PersonaID: personaID, Title: character.PromptName(),
		Temperature: 0.9, MaxTokens: 600, ContextSize: 32000, TopP: 0.95, RepetitionPenalty: 1.1, Reasoning: "off",
		AuthorNoteDepth: 4, ReplyLength: "medium",
	}
	var first *model.ChatMessage
	if len(character.Greetings) > 0 {
		idx := in.GreetingIndex
		if idx < 0 || idx >= len(character.Greetings) {
			idx = 0
		}
		first = &model.ChatMessage{Role: model.RoleAssistant, Content: character.Greetings[idx].Content}
	}
	if err := s.Chats.Create(ctx, &chat, first); err != nil {
		return model.Chat{}, fmt.Errorf("create chat: %w", err)
	}
	return chat, nil
}

// List returns the user's chat summaries (see repository.ChatFilter).
func (s *ChatService) List(ctx context.Context, userID int64, f repository.ChatFilter) ([]repository.ChatSummary, error) {
	return s.Chats.Summaries(ctx, userID, f)
}

// ChattedCharacters returns the characters the user has chatted with, with counts.
func (s *ChatService) ChattedCharacters(ctx context.Context, userID int64, q, sort string) ([]repository.CharacterChats, error) {
	switch sort {
	case "", "latest", "most", "name":
	default:
		return nil, apperr.Invalidf("sort must be latest, most or name")
	}
	return s.Chats.CharacterGroups(ctx, userID, q, sort)
}

type ChatDetail struct {
	Chat     model.Chat          `json:"chat"`
	Messages []model.ChatMessage `json:"messages"`
	Memory   []model.MemoryEntry `json:"memory"`
}

func (s *ChatService) Get(ctx context.Context, userID int64, chatID string) (ChatDetail, error) {
	chat, err := s.owned(ctx, userID, chatID)
	if err != nil {
		return ChatDetail{}, err
	}
	msgs, err := s.Chats.Messages(ctx, chatID)
	if err != nil {
		return ChatDetail{}, err
	}
	mem, err := s.Chats.Memories(ctx, chatID)
	if err != nil {
		return ChatDetail{}, err
	}
	return ChatDetail{Chat: chat, Messages: msgs, Memory: mem}, nil
}

type SettingsInput struct {
	PersonaID         *int64   `json:"persona_id"`
	Temperature       *float64 `json:"temperature"`
	MaxTokens         *int     `json:"max_tokens"`
	ContextSize       *int     `json:"context_size"`
	TopP              *float64 `json:"top_p"`
	TopK              *int     `json:"top_k"`
	RepetitionPenalty *float64 `json:"repetition_penalty"`
	FrequencyPenalty  *float64 `json:"frequency_penalty"`
	AuthorNote        *string  `json:"author_note"`
	AuthorNoteDepth   *int     `json:"author_note_depth"`
	ReplyLength       *string  `json:"reply_length"`
	Reasoning         *string  `json:"reasoning"`
}

func (s *ChatService) UpdateSettings(ctx context.Context, userID int64, chatID string, in SettingsInput) (model.Chat, error) {
	chat, err := s.owned(ctx, userID, chatID)
	if err != nil {
		return model.Chat{}, err
	}
	if in.PersonaID != nil {
		if _, ok, err := s.Personas.FindOwned(ctx, userID, *in.PersonaID); err != nil || !ok {
			return model.Chat{}, apperr.Invalidf("persona not found")
		}
		chat.PersonaID = in.PersonaID
	}
	setF := func(dst *float64, v *float64, lo, hi float64, name string) error {
		if v == nil {
			return nil
		}
		if *v < lo || *v > hi {
			return apperr.Invalidf(fmt.Sprintf("%s must be between %g and %g", name, lo, hi))
		}
		*dst = *v
		return nil
	}
	setI := func(dst *int, v *int, lo, hi int, name string) error {
		if v == nil {
			return nil
		}
		if *v < lo || *v > hi {
			return apperr.Invalidf(fmt.Sprintf("%s must be between %d and %d", name, lo, hi))
		}
		*dst = *v
		return nil
	}
	for _, err := range []error{
		setF(&chat.Temperature, in.Temperature, 0, 2, "temperature"),
		setI(&chat.MaxTokens, in.MaxTokens, 0, 8000, "max_tokens"),
		setI(&chat.ContextSize, in.ContextSize, 2000, 200000, "context_size"),
		setF(&chat.TopP, in.TopP, 0, 1, "top_p"),
		setI(&chat.TopK, in.TopK, 0, 500, "top_k"),
		setF(&chat.RepetitionPenalty, in.RepetitionPenalty, 1, 2, "repetition_penalty"),
		setF(&chat.FrequencyPenalty, in.FrequencyPenalty, 0, 2, "frequency_penalty"),
		setI(&chat.AuthorNoteDepth, in.AuthorNoteDepth, 0, 50, "author_note_depth"),
	} {
		if err != nil {
			return model.Chat{}, err
		}
	}
	if in.AuthorNote != nil {
		chat.AuthorNote = *in.AuthorNote
	}
	if in.ReplyLength != nil {
		if _, ok := replyLengthHint[*in.ReplyLength]; !ok {
			return model.Chat{}, apperr.Invalidf("reply_length must be short, medium or long")
		}
		chat.ReplyLength = *in.ReplyLength
	}
	if in.Reasoning != nil {
		switch *in.Reasoning {
		case "off", "low", "medium", "high":
			chat.Reasoning = *in.Reasoning
		default:
			return model.Chat{}, apperr.Invalidf("reasoning must be off, low, medium or high")
		}
	}
	if err := s.Chats.Update(ctx, &chat); err != nil {
		return model.Chat{}, err
	}
	return chat, nil
}

func (s *ChatService) SaveMemory(ctx context.Context, userID int64, chatID string, summary string, facts []string) error {
	if _, err := s.owned(ctx, userID, chatID); err != nil {
		return err
	}
	entries := make([]model.MemoryEntry, 0, len(facts))
	for _, f := range facts {
		if f = strings.TrimSpace(f); f != "" {
			entries = append(entries, model.MemoryEntry{Content: f})
		}
	}
	return s.Chats.ReplaceMemory(ctx, chatID, strings.TrimSpace(summary), entries)
}

// Preview builds the prompt that the next reply would send, without calling the model.
func (s *ChatService) Preview(ctx context.Context, userID int64, chatID string) (BuiltPrompt, error) {
	chat, err := s.owned(ctx, userID, chatID)
	if err != nil {
		return BuiltPrompt{}, err
	}
	in, err := s.promptInput(ctx, chat)
	if err != nil {
		return BuiltPrompt{}, err
	}
	return Build(in), nil
}

// Reply saves content as the user's message (skipped when empty), streams
// the model's answer through onDelta and saves it.
func (s *ChatService) Reply(ctx context.Context, userID int64, chatID string, content string, onDelta func(external.Delta) error) (model.ChatMessage, error) {
	chat, err := s.owned(ctx, userID, chatID)
	if err != nil {
		return model.ChatMessage{}, err
	}
	if content = strings.TrimSpace(content); content != "" {
		if err := s.Chats.AddMessage(ctx, &model.ChatMessage{ChatID: chatID, Role: model.RoleUser, Content: content}); err != nil {
			return model.ChatMessage{}, fmt.Errorf("save user message: %w", err)
		}
	}
	return s.generate(ctx, chat, onDelta, modeReply)
}

// Regenerate writes another version (swipe) of the newest assistant message
// and selects it; earlier versions stay. After a user message it simply
// answers it. A provider error leaves the chat as it was.
func (s *ChatService) Regenerate(ctx context.Context, userID int64, chatID string, onDelta func(external.Delta) error) (model.ChatMessage, error) {
	chat, err := s.owned(ctx, userID, chatID)
	if err != nil {
		return model.ChatMessage{}, err
	}
	return s.generate(ctx, chat, onDelta, modeRegenerate)
}

// Continue asks the model to carry on the newest assistant message (for a
// reply cut off at max_tokens) and appends the text to its selected version.
func (s *ChatService) Continue(ctx context.Context, userID int64, chatID string, onDelta func(external.Delta) error) (model.ChatMessage, error) {
	chat, err := s.owned(ctx, userID, chatID)
	if err != nil {
		return model.ChatMessage{}, err
	}
	return s.generate(ctx, chat, onDelta, modeContinue)
}

// SelectSwipe shows version index of the newest assistant message.
func (s *ChatService) SelectSwipe(ctx context.Context, userID int64, chatID string, messageID int64, index int) (model.ChatMessage, error) {
	if _, err := s.owned(ctx, userID, chatID); err != nil {
		return model.ChatMessage{}, err
	}
	last, ok, err := s.Chats.LastMessage(ctx, chatID)
	if err != nil {
		return model.ChatMessage{}, err
	}
	if !ok || last.ID != messageID || last.Role != model.RoleAssistant {
		return model.ChatMessage{}, apperr.Invalidf("only the newest reply can be swiped")
	}
	if index < 0 || index >= len(last.Swipes) {
		return model.ChatMessage{}, apperr.Invalidf("swipe index out of range")
	}
	last.Select(index)
	if err := s.Chats.UpdateMessage(ctx, &last); err != nil {
		return model.ChatMessage{}, err
	}
	return last, nil
}

type genMode int

const (
	modeReply genMode = iota
	modeRegenerate
	modeContinue
)

func (s *ChatService) generate(ctx context.Context, chat model.Chat, onDelta func(external.Delta) error, mode genMode) (model.ChatMessage, error) {
	llm, err := s.LLM.Active(ctx, chat.UserID)
	if err != nil {
		return model.ChatMessage{}, err
	}
	in, err := s.promptInput(ctx, chat)
	if err != nil {
		return model.ChatMessage{}, err
	}
	var last model.ChatMessage
	hasLast := false
	if mode != modeReply {
		if last, hasLast, err = s.Chats.LastMessage(ctx, chat.ID); err != nil {
			return model.ChatMessage{}, err
		}
		hasLast = hasLast && last.Role == model.RoleAssistant
	}
	switch mode {
	case modeRegenerate:
		// The version being replaced is left out of the prompt.
		if hasLast && len(in.History) > 0 {
			in.History = in.History[:len(in.History)-1]
		}
	case modeContinue:
		if !hasLast {
			return model.ChatMessage{}, apperr.Invalidf("there is no reply to continue")
		}
		in.Continue = true
	}
	built := Build(in)
	res, err := llm.Stream(ctx, built.Messages, external.Params{
		Temperature: chat.Temperature, MaxTokens: chat.MaxTokens, TopP: chat.TopP, TopK: chat.TopK,
		RepetitionPenalty: chat.RepetitionPenalty, FrequencyPenalty: chat.FrequencyPenalty,
		Reasoning: chat.Reasoning,
	}, onDelta)
	if err != nil {
		return model.ChatMessage{}, err
	}
	// Save with a fresh context so a client that disconnects after the last
	// chunk does not lose the reply it already received.
	saveCtx := context.WithoutCancel(ctx)
	version := model.Swipe{Content: strings.TrimSpace(res.Text), Reasoning: strings.TrimSpace(res.Reasoning), Truncated: res.Truncated}

	switch {
	case mode == modeContinue:
		cur := last.Current()
		cur.Content = joinContinuation(cur.Content, res.Text)
		if r := strings.TrimSpace(res.Reasoning); r != "" {
			cur.Reasoning = strings.TrimSpace(cur.Reasoning + "\n\n" + r)
		}
		cur.Truncated = res.Truncated
		last.SetCurrent(cur)
		if err := s.Chats.UpdateMessage(saveCtx, &last); err != nil {
			return model.ChatMessage{}, fmt.Errorf("save continuation: %w", err)
		}
		return last, nil
	case mode == modeRegenerate && hasLast:
		last.AddSwipe(version)
		if err := s.Chats.UpdateMessage(saveCtx, &last); err != nil {
			return model.ChatMessage{}, fmt.Errorf("save swipe: %w", err)
		}
		return last, nil
	}
	reply := model.ChatMessage{ChatID: chat.ID, Role: model.RoleAssistant, Content: version.Content, Reasoning: version.Reasoning, Truncated: version.Truncated}
	if err := s.Chats.AddMessage(saveCtx, &reply); err != nil {
		return model.ChatMessage{}, fmt.Errorf("save reply: %w", err)
	}
	return reply, nil
}

// joinContinuation appends a continuation to a cut-off reply. A space is
// added between two words; a continuation that starts with punctuation or
// whitespace is joined as it is.
func joinContinuation(prev, next string) string {
	if prev == "" {
		return strings.TrimSpace(next)
	}
	next = strings.TrimRight(next, " \t\r\n")
	if next == "" {
		return prev
	}
	first, _ := utf8.DecodeRuneInString(next)
	lastR, _ := utf8.DecodeLastRuneInString(prev)
	if unicode.IsSpace(first) || unicode.IsSpace(lastR) || unicode.IsPunct(first) {
		return prev + next
	}
	return prev + " " + next
}

func (s *ChatService) promptInput(ctx context.Context, chat model.Chat) (PromptInput, error) {
	var promptTitle, globalPrompt string
	if s.Prompts != nil {
		title, content, ok, err := s.Prompts.Active(ctx, chat.UserID)
		if err != nil {
			return PromptInput{}, fmt.Errorf("load active prompt: %w", err)
		}
		if ok {
			promptTitle, globalPrompt = title, content
		}
	}
	character, ok, err := s.Characters.FindWithDefinition(ctx, chat.CharacterID)
	if err != nil {
		return PromptInput{}, err
	}
	if !ok {
		return PromptInput{}, apperr.ErrNotFound
	}
	in := PromptInput{
		GlobalPrompt: globalPrompt, PromptTitle: promptTitle, CharName: character.PromptName(), Personality: character.Personality,
		Scenario: character.Scenario, ExampleDialogue: character.ExampleDialogue,
		MemorySummary: chat.MemorySummary, AuthorNote: chat.AuthorNote, AuthorNoteDepth: chat.AuthorNoteDepth,
		ReplyLength: chat.ReplyLength, ContextTokens: chat.ContextSize, MaxReplyTokens: chat.MaxTokens,
	}
	if chat.PersonaID != nil {
		if p, ok, err := s.Personas.FindOwned(ctx, chat.UserID, *chat.PersonaID); err == nil && ok {
			in.UserName, in.PersonaText = p.Name, p.Description
		}
	}
	mem, err := s.Chats.Memories(ctx, chat.ID)
	if err != nil {
		return PromptInput{}, err
	}
	for _, m := range mem {
		in.MemoryFacts = append(in.MemoryFacts, m.Content)
	}
	msgs, err := s.Chats.Messages(ctx, chat.ID)
	if err != nil {
		return PromptInput{}, err
	}
	for _, m := range msgs {
		in.History = append(in.History, HistoryMessage{Role: m.Role, Content: m.Content})
	}
	scripts, err := s.Scripts.ForCharacter(ctx, character.ID)
	if err != nil {
		return PromptInput{}, err
	}
	applyScripts(&in, scripts)
	return in, nil
}

// applyScripts adds lorebook entries and runs advanced scripts, in the
// character's order: each advanced script sees what the previous ones did.
// A failing script is skipped (and reported), never fatal to the reply.
func applyScripts(in *PromptInput, scripts []model.Script) {
	for _, sc := range scripts {
		in.Scripts = append(in.Scripts, ScriptReport{Name: sc.Name, Kind: sc.Kind})
		idx := len(in.Scripts)
		switch sc.Kind {
		case model.ScriptLorebook:
			for _, e := range sc.Entries {
				if !e.Enabled {
					continue
				}
				in.Lore = append(in.Lore, LoreEntry{
					Title: e.Title, Keys: e.Keys, Content: e.Content, AlwaysActive: e.AlwaysActive,
					Priority: e.Priority, Depth: sc.MessageDepth, Script: idx,
				})
			}
		case model.ScriptAdvanced:
			out := scripting.Run(sc.Code, scriptInput(*in, sc.MessageDepth), 0)
			rep := &in.Scripts[idx-1]
			rep.Logs, rep.DurationMS, rep.Error = out.Logs, out.DurationMS, out.Error
			if out.Error != "" {
				logger.L.Warn("script failed", slog.Int64("script_id", sc.ID), slog.String("error", out.Error))
				continue
			}
			in.Personality, in.Scenario = out.Personality, out.Scenario
			for i, w := range out.WorldInfo {
				title := sc.Name
				if len(out.WorldInfo) > 1 {
					title = fmt.Sprintf("%s #%d", sc.Name, i+1)
				}
				in.Lore = append(in.Lore, LoreEntry{Title: title, Content: w, AlwaysActive: true, Script: idx})
			}
		}
	}
}

func scriptInput(in PromptInput, depth int) scripting.Input {
	start := len(in.History) - depth
	if start < 0 {
		start = 0
	}
	msgs := make([]scripting.Message, 0, len(in.History)-start)
	for _, m := range in.History[start:] {
		role := "user"
		if m.Role == model.RoleAssistant {
			role = "char"
		}
		msgs = append(msgs, scripting.Message{Role: role, Text: m.Content})
	}
	user := in.UserName
	if user == "" {
		user = "You"
	}
	return scripting.Input{
		CharName: in.CharName, UserName: user, Personality: in.Personality, Scenario: in.Scenario,
		Messages: msgs, MessageCount: len(in.History),
	}
}

func (s *ChatService) owned(ctx context.Context, userID int64, chatID string) (model.Chat, error) {
	chat, ok, err := s.Chats.FindOwned(ctx, userID, chatID)
	if err != nil {
		return model.Chat{}, err
	}
	if !ok {
		return model.Chat{}, apperr.ErrNotFound
	}
	return chat, nil
}
