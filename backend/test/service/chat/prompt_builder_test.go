package chat_test

import (
	"strings"
	"testing"

	"github.com/hafidluqman50/keplerai-backend/src/service/chat"
)

func baseInput() chat.PromptInput {
	return chat.PromptInput{
		CharName:    "Mira",
		Personality: "{{char}} is a barista who reads fortunes. She calls {{user}} by their drink.",
		Scenario:    "A cafe that only opens when it rains.",
		UserName:    "Luqman",
		PersonaText: "A quiet second-year student.",
		Lore: []chat.LoreEntry{
			{Title: "Kedai Senja", Content: "Two-floor wooden building.", AlwaysActive: true},
			{Title: "Ampas", Keys: []string{"ramal", "ampas"}, Content: "Cup turned three times."},
			{Title: "Nenek", Keys: []string{"nenek"}, Content: "Founded the cafe."},
		},
		MemoryFacts:     []string{"Prefers hot chocolate."},
		AuthorNote:      "Keep it warm.",
		AuthorNoteDepth: 2,
		ReplyLength:     "short",
		History: []chat.HistoryMessage{
			{Role: "assistant", Content: "*wipes the table* Sit down, {{user}}."},
			{Role: "user", Content: "Hi."},
			{Role: "assistant", Content: "Want a drink?"},
			{Role: "user", Content: "Bisa ramal nasibku?"},
		},
	}
}

func TestBuildOrderAndPlaceholders(t *testing.T) {
	out := chat.Build(baseInput())

	if out.Messages[0].Role != "system" {
		t.Fatalf("first message must be system, got %s", out.Messages[0].Role)
	}
	sys := out.Messages[0].Content
	for _, want := range []string{"Mira is a barista", "calls Luqman", "[Scenario]", "[About Luqman]", "Kedai Senja", "Ampas", "Prefers hot chocolate"} {
		if !strings.Contains(sys, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}
	if strings.Contains(sys, "Nenek") {
		t.Error("lore entry whose key never appeared must not be included")
	}
	if strings.Contains(sys, "{{") {
		t.Error("placeholders must be replaced")
	}
	if got := out.Messages[1].Content; got != "*wipes the table* Sit down, Luqman." {
		t.Errorf("greeting placeholder not filled: %q", got)
	}
	last := out.Messages[len(out.Messages)-1]
	if last.Role != "user" || last.Content != "Bisa ramal nasibku?" {
		t.Errorf("newest user message must be last, got %+v", last)
	}
}

func TestAuthorNoteDepth(t *testing.T) {
	out := chat.Build(baseInput())
	// system + 4 history + 1 note; depth 2 puts the note before the last two history messages.
	if len(out.Messages) != 6 {
		t.Fatalf("want 6 messages, got %d", len(out.Messages))
	}
	note := out.Messages[3]
	if note.Role != "system" || !strings.Contains(note.Content, "Keep it warm.") || !strings.Contains(note.Content, "short") {
		t.Errorf("author note not at depth 2: %+v", note)
	}
}

func TestTruncatesOldestHistoryFirst(t *testing.T) {
	in := baseInput()
	in.AuthorNote, in.ReplyLength = "", ""
	long := strings.Repeat("kata ", 400) // about 500 tokens each
	in.History = []chat.HistoryMessage{
		{Role: "user", Content: "OLDEST " + long},
		{Role: "assistant", Content: "MIDDLE " + long},
		{Role: "user", Content: "NEWEST"},
	}
	in.ContextTokens = 900
	in.MaxReplyTokens = 100

	out := chat.Build(in)
	if out.DroppedMessages == 0 {
		t.Fatal("expected some history to be dropped")
	}
	for _, m := range out.Messages {
		if strings.HasPrefix(m.Content, "OLDEST") {
			t.Error("oldest message should be dropped first")
		}
	}
	if out.Messages[len(out.Messages)-1].Content != "NEWEST" {
		t.Error("newest message must always be kept")
	}
	if out.Messages[0].Role != "system" {
		t.Error("system prompt must never be dropped")
	}
}

func TestExampleDialogsSplitAndFilled(t *testing.T) {
	in := baseInput()
	in.ExampleDialogue = "{{user}}: Hi\n{{char}}: Hello.\nEND_OF_DIALOG\n<START>\n{{char}}: *bows*\nEND_OF_DIALOG\n"
	sys := chat.Build(in).Messages[0].Content
	if strings.Contains(sys, "END_OF_DIALOG") || strings.Contains(sys, "<START>") {
		t.Error("separators must be removed")
	}
	if !strings.Contains(sys, "Luqman: Hi\nMira: Hello.") || !strings.Contains(sys, "Mira: *bows*") {
		t.Errorf("examples not filled: %s", sys)
	}
}

func TestLoreDepthAndPriorityPerScript(t *testing.T) {
	in := chat.PromptInput{
		CharName: "Mira", Personality: "Hangat.",
		History: []chat.HistoryMessage{
			{Role: "user", Content: "Dulu aku lihat naga."}, // 3rd from the end
			{Role: "assistant", Content: "Oh ya?"},
			{Role: "user", Content: "Ceritakan soal kedai."},
		},
		Lore: []chat.LoreEntry{
			{Title: "Naga (depth 1)", Keys: []string{"naga"}, Content: "x", Depth: 1},
			{Title: "Naga (depth 3)", Keys: []string{"naga"}, Content: "x", Depth: 3, Priority: 1},
			{Title: "Kedai", Keys: []string{"kedai"}, Content: "x", Depth: 1, Priority: 5},
		},
		Scripts: []chat.ScriptReport{{Name: "Dunia", Kind: "lorebook"}},
	}
	in.Lore[1].Script, in.Lore[2].Script = 1, 1
	got := chat.Build(in)
	if strings.Join(got.ActiveLore, ",") != "Kedai,Naga (depth 3)" {
		t.Fatalf("active lore (priority order, depth respected): %v", got.ActiveLore)
	}
	if len(got.Scripts) != 1 || strings.Join(got.Scripts[0].Active, ",") != "Kedai,Naga (depth 3)" {
		t.Errorf("script report: %+v", got.Scripts)
	}
}

func TestContinueAddsInstructionAfterHistory(t *testing.T) {
	in := chat.PromptInput{
		CharName: "Ava", UserName: "Luqman",
		History:    []chat.HistoryMessage{{Role: "user", Content: "Hai"}, {Role: "assistant", Content: "Halo, aku"}},
		AuthorNote: "Catatan", Continue: true,
	}
	got := chat.Build(in).Messages
	last := got[len(got)-1]
	if last.Role != "system" || last.Content != chat.ContinueInstruction {
		t.Fatalf("last message = %+v", last)
	}
	var lastTurn string
	for _, m := range got {
		if m.Role != "system" {
			lastTurn = m.Content
		}
	}
	if lastTurn != "Halo, aku" {
		t.Fatalf("the unfinished reply must be the newest turn: %+v", got)
	}
	in.Continue = false
	for _, m := range chat.Build(in).Messages {
		if m.Content == chat.ContinueInstruction {
			t.Fatal("instruction sent without Continue")
		}
	}
}

func TestPromptTitle(t *testing.T) {
	base := chat.PromptInput{CharName: "Ava", UserName: "Luqman"}
	if got := chat.Build(base).PromptTitle; got != chat.DefaultPromptTitle {
		t.Errorf("no prompt: title %q, want %q", got, chat.DefaultPromptTitle)
	}
	base.PromptTitle = "Ignored"
	if got := chat.Build(base).PromptTitle; got != chat.DefaultPromptTitle {
		t.Errorf("title without content must fall back: %q", got)
	}
	base.GlobalPrompt, base.PromptTitle = "Narrate like a storyteller.", "Uchiha combat"
	built := chat.Build(base)
	if built.PromptTitle != "Uchiha combat" {
		t.Errorf("title %q", built.PromptTitle)
	}
	if !strings.HasPrefix(built.Messages[0].Content, "Narrate like a storyteller.") {
		t.Errorf("the active prompt must open the system message: %q", built.Messages[0].Content[:40])
	}
}
