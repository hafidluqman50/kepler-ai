package chat

// Owns: turning a chat's stored state into the ordered message list sent to
// the model, and fitting it into the context budget.
// Does not own: any I/O. Everything it needs comes in through PromptInput, so
// it is tested without a database (test/service/chat/prompt_builder_test.go).

import (
	"regexp"
	"sort"
	"strings"

	"github.com/hafidluqman50/keplerai-backend/src/service/external"
)

// DefaultGlobalPrompt is used when the active LLM profile has no custom prompt. It describes the
// roleplay format only; it does not try to change the model's safety rules.
const DefaultGlobalPrompt = `You are {{char}} in an ongoing collaborative story with {{user}}.
Stay in character and write only {{char}}'s actions, thoughts and dialogue. Never speak or act for {{user}}.
Write actions and narration in *italics* and dialogue in plain text.
Reply in the same language {{user}} writes in.`

var replyLengthHint = map[string]string{
	"short":  "Keep this reply short: one or two paragraphs.",
	"medium": "Keep this reply to about three paragraphs.",
	"long":   "Write a long, detailed reply of four or more paragraphs.",
}

type LoreEntry struct {
	Title        string
	Keys         []string
	Content      string
	AlwaysActive bool
	Priority     int // higher goes first
	Depth        int // messages scanned for Keys; 0 = PromptInput.LoreScanMessages
	Script       int // 1-based index into PromptInput.Scripts it came from; 0 = none
}

// ScriptReport says what each script did for one prompt, for the preview.
type ScriptReport struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Active     []string `json:"active,omitempty"` // lorebook entries that fired
	Error      string   `json:"error,omitempty"`  // advanced script failure (the reply still goes out)
	Logs       []string `json:"logs,omitempty"`
	DurationMS int64    `json:"duration_ms,omitempty"`
}

type HistoryMessage struct {
	Role    string // "user" | "assistant"
	Content string
}

type PromptInput struct {
	GlobalPrompt string
	// PromptTitle names the user's active prompt for the preview; ignored
	// when GlobalPrompt is empty.
	PromptTitle      string
	CharName         string
	Personality      string
	Scenario         string
	ExampleDialogue  string
	UserName         string
	PersonaText      string
	Lore             []LoreEntry
	MemorySummary    string
	MemoryFacts      []string
	History          []HistoryMessage // oldest first; includes the greeting and the newest user message
	AuthorNote       string
	AuthorNoteDepth  int
	ReplyLength      string
	ContextTokens    int
	MaxReplyTokens   int
	LoreScanMessages int // default scan window for entries without Depth; default 4
	Scripts          []ScriptReport
	// Continue: the newest history message is an unfinished assistant reply;
	// ContinueInstruction is added after the history.
	Continue bool
}

// ContinueInstruction asks the model to carry on a reply that was cut off.
// It describes the task only; what the character says is up to the model.
const ContinueInstruction = "Your previous reply was cut off. Continue it exactly where it stopped, in the same language and style. Do not repeat what is already written and do not start over."

type PromptSection struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
}

// DefaultPromptTitle is shown in the preview when no prompt of the user is active.
const DefaultPromptTitle = "Kepler default"

type BuiltPrompt struct {
	// PromptTitle is the system prompt in use: the user's active prompt or
	// DefaultPromptTitle.
	PromptTitle     string             `json:"prompt_title"`
	Messages        []external.Message `json:"messages"`
	Sections        []PromptSection    `json:"sections"`
	TotalTokens     int                `json:"total_tokens"`
	DroppedMessages int                `json:"dropped_messages"`
	ActiveLore      []string           `json:"active_lore"`
	Scripts         []ScriptReport     `json:"scripts"`
}

// EstimateTokens is a rough count (about four characters per token). It is
// only used to stay under the context size, never for billing.
func EstimateTokens(s string) int {
	n := len([]rune(s))
	if n == 0 {
		return 0
	}
	return n/4 + 1
}

var (
	charTag = regexp.MustCompile(`(?i)\{\{\s*char\s*\}\}`)
	userTag = regexp.MustCompile(`(?i)\{\{\s*user\s*\}\}`)
)

func fill(s, char, user string) string {
	return userTag.ReplaceAllString(charTag.ReplaceAllString(s, char), user)
}

// activeLore returns entries that are always on or whose key appears
// (case-insensitively) in the last Depth messages, highest priority first.
func activeLore(entries []LoreEntry, history []HistoryMessage, scanN int) []LoreEntry {
	if scanN <= 0 {
		scanN = 4
	}
	windows := map[int]string{}
	window := func(n int) string {
		if w, ok := windows[n]; ok {
			return w
		}
		start := len(history) - n
		if start < 0 {
			start = 0
		}
		var b strings.Builder
		for _, m := range history[start:] {
			b.WriteString(strings.ToLower(m.Content))
			b.WriteByte('\n')
		}
		windows[n] = b.String()
		return windows[n]
	}

	var out []LoreEntry
	for _, e := range entries {
		if e.AlwaysActive {
			out = append(out, e)
			continue
		}
		depth := e.Depth
		if depth <= 0 {
			depth = scanN
		}
		text := window(depth)
		for _, k := range e.Keys {
			k = strings.ToLower(strings.TrimSpace(k))
			if k != "" && strings.Contains(text, k) {
				out = append(out, e)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority > out[j].Priority })
	return out
}

var exampleSep = regexp.MustCompile(`(?mi)^\s*(END_OF_DIALOG|<START>)\s*$`)

// splitExamples splits example dialogs on END_OF_DIALOG or <START> lines,
// the two separators used by Janitor and Tavern cards.
func splitExamples(s string) []string {
	var out []string
	for _, part := range exampleSep.Split(s, -1) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func section(b *strings.Builder, title, body string) {
	body = strings.TrimSpace(body)
	if body == "" {
		return
	}
	if b.Len() > 0 {
		b.WriteString("\n\n")
	}
	b.WriteString("[" + title + "]\n" + body)
}

// Build assembles the request. Order: one system message (global prompt,
// character, scenario, persona, lore, memory, example dialogue), then the
// history, with the author's note and reply-length hint inserted as a system
// message AuthorNoteDepth messages from the end. When the budget is exceeded
// the oldest history messages are dropped; the system message never is.
func Build(in PromptInput) BuiltPrompt {
	char, user := in.CharName, in.UserName
	if user == "" {
		user = "User"
	}
	global, promptTitle := in.GlobalPrompt, strings.TrimSpace(in.PromptTitle)
	if strings.TrimSpace(global) == "" {
		global, promptTitle = DefaultGlobalPrompt, DefaultPromptTitle
	} else if promptTitle == "" {
		promptTitle = "Custom prompt"
	}

	lore := activeLore(in.Lore, in.History, in.LoreScanMessages)
	var loreText strings.Builder
	var loreNames []string
	reports := append([]ScriptReport(nil), in.Scripts...)
	for _, e := range lore {
		loreNames = append(loreNames, e.Title)
		if e.Script > 0 && e.Script <= len(reports) {
			reports[e.Script-1].Active = append(reports[e.Script-1].Active, e.Title)
		}
		if loreText.Len() > 0 {
			loreText.WriteString("\n\n")
		}
		loreText.WriteString(e.Title + ": " + strings.TrimSpace(e.Content))
	}
	var memory strings.Builder
	memory.WriteString(strings.TrimSpace(in.MemorySummary))
	for _, f := range in.MemoryFacts {
		if memory.Len() > 0 {
			memory.WriteString("\n")
		}
		memory.WriteString("- " + strings.TrimSpace(f))
	}

	examples := strings.Join(splitExamples(in.ExampleDialogue), "\n\n---\n\n")

	parts := []struct{ name, title, body string }{
		{"global_prompt", "", global},
		{"personality", "Character: " + char, in.Personality},
		{"scenario", "Scenario", in.Scenario},
		{"persona", "About " + user, in.PersonaText},
		{"lorebook", "World info", loreText.String()},
		{"memory", "Memory", memory.String()},
		{"example_dialogue", "Example dialogue (style reference, not part of the story)", examples},
	}
	var sys strings.Builder
	var sections []PromptSection
	for _, p := range parts {
		body := fill(p.body, char, user)
		if strings.TrimSpace(body) == "" {
			continue
		}
		before := sys.Len()
		if p.title == "" {
			sys.WriteString(strings.TrimSpace(body))
		} else {
			section(&sys, p.title, body)
		}
		sections = append(sections, PromptSection{Name: p.name, Tokens: EstimateTokens(sys.String()[before:])})
	}
	system := external.Message{Role: "system", Content: sys.String()}

	note := strings.TrimSpace(fill(in.AuthorNote, char, user))
	if hint, ok := replyLengthHint[in.ReplyLength]; ok {
		if note != "" {
			note += "\n"
		}
		note += hint
	}

	history := make([]external.Message, len(in.History))
	for i, m := range in.History {
		history[i] = external.Message{Role: m.Role, Content: fill(m.Content, char, user)}
	}

	budget := in.ContextTokens - in.MaxReplyTokens
	if in.ContextTokens <= 0 {
		budget = 1 << 30
	}
	fixed := EstimateTokens(system.Content) + EstimateTokens(note)
	used := fixed
	keepFrom := len(history)
	for i := len(history) - 1; i >= 0; i-- {
		t := EstimateTokens(history[i].Content)
		// Always keep the newest message, even if it alone overflows.
		if used+t > budget && i != len(history)-1 {
			break
		}
		used += t
		keepFrom = i
	}
	kept := history[keepFrom:]

	msgs := []external.Message{system}
	depth := in.AuthorNoteDepth
	if depth < 0 {
		depth = 0
	}
	insertAt := len(kept) - depth
	if insertAt < 0 {
		insertAt = 0
	}
	for i, m := range kept {
		if note != "" && i == insertAt {
			msgs = append(msgs, external.Message{Role: "system", Content: note})
		}
		msgs = append(msgs, m)
	}
	if note != "" && insertAt >= len(kept) {
		msgs = append(msgs, external.Message{Role: "system", Content: note})
	}
	if in.Continue {
		msgs = append(msgs, external.Message{Role: "system", Content: ContinueInstruction})
		sections = append(sections, PromptSection{Name: "continue", Tokens: EstimateTokens(ContinueInstruction)})
	}

	historyTokens := used - fixed
	sections = append(sections, PromptSection{Name: "history", Tokens: historyTokens})
	if note != "" {
		sections = append(sections, PromptSection{Name: "author_note", Tokens: EstimateTokens(note)})
	}

	return BuiltPrompt{
		PromptTitle:     promptTitle,
		Messages:        msgs,
		Sections:        sections,
		TotalTokens:     used,
		DroppedMessages: keepFrom,
		ActiveLore:      loreNames,
		Scripts:         reports,
	}
}
