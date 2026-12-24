package agent_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "strings"
    "testing"
)

func baseInput() agent.PromptInput {
    return agent.PromptInput{
        CharName: "Mira",
        Personality: "{{char}} is a barista who reads fortunes. She calls {{user}} by their drink.",
        Scenario: "A cafe that only opens when it rains.",
        UserName: "Luqman",
        PersonaText: "A quiet second-year student.",
        Lore: []agent.LoreEntry{
            {Title: "Kedai Senja", Content: "Two-floor wooden building.", AlwaysActive: true},
            {Title: "Ampas", Keys: []string{"ramal", "ampas"}, Content: "Cup turned three times."},
            {Title: "Nenek", Keys: []string{"nenek"}, Content: "Founded the cafe."},
        },
        MemoryFacts: []string{"Prefers hot chocolate."},
        AuthorNote: "Keep it warm.",
        AuthorNoteDepth: 2,
        ReplyLength: "short",
        History: []agent.HistoryMessage{
            {Role: "assistant", Content: "*wipes the table* Sit down, {{user}}."},
            {Role: "user", Content: "Hi."},
            {Role: "assistant", Content: "Want a drink?"},
            {Role: "user", Content: "Bisa ramal nasibku?"},
        },
    }
}

func TestBuild_OrdersSectionsAndFillsPlaceholders(t *testing.T) {
    builtPrompt := agent.Build(baseInput())

    if builtPrompt.Messages[0].Role != "system" {
        t.Fatalf("expected the system message first, got %s", builtPrompt.Messages[0].Role)
    }

    sys := builtPrompt.Messages[0].Content
    for _, want := range []string{"Mira is a barista", "calls Luqman", "[Scenario]", "[About Luqman]", "Kedai Senja", "Ampas", "Prefers hot chocolate"} {
        if !strings.Contains(sys, want) {
            t.Errorf("expected the system prompt to contain %q, got it missing", want)
        }
    }

    if strings.Contains(sys, "Nenek") {
        t.Error("expected an untriggered lore entry left out, got it included")
    }

    if strings.Contains(sys, "{{") {
        t.Error("expected placeholders replaced, got raw {{char}}")
    }

    if got := builtPrompt.Messages[1].Content; got != "*wipes the table* Sit down, Luqman." {
        t.Errorf("expected the greeting placeholder filled, got %q", got)
    }

    last := builtPrompt.Messages[len(builtPrompt.Messages)-1]
    if last.Role != "user" || last.Content != "Bisa ramal nasibku?" {
        t.Errorf("expected the newest user message last, got %+v", last)
    }
}

func TestBuild_PlacesTheNewestOffScreenNotesWithTheAuthorNote(t *testing.T) {
    notes := func(names ...string) *model.Scene {
        scene := &model.Scene{}
        for _, name := range names {
            scene.OffScreen = append(scene.OffScreen, model.OffScreenPerson{Name: name, Place: "the roof", News: "the report is forged", Coming: true})
        }

        return scene
    }

    input := baseInput()
    input.AuthorNote, input.AuthorNoteDepth = "Keep it warm.", 1
    input.History = []agent.HistoryMessage{{Role: "assistant", Content: "one", Scene: notes("Nira")}, {Role: "user", Content: "two"}, {Role: "assistant", Content: "three", Scene: notes("Talia", "Damon")}, {Role: "user", Content: "four"}}
    built := agent.Build(input)
    placed := built.Messages[len(built.Messages)-2]
    if placed.Role != "system" || !strings.Contains(placed.Content, "- Talia (on the way); at: the roof; news to tell: the report is forged") || !strings.Contains(placed.Content, "- Damon (on the way)") || strings.Contains(placed.Content, "Nira") || !strings.Contains(placed.Content, "Keep it warm.") {
        t.Fatalf("expected the newest notes before the last message, got %+v", placed)
    }

    input.History = input.History[:2]
    if earlier := agent.Build(input); !strings.Contains(earlier.Messages[len(earlier.Messages)-2].Content, "Nira") {
        t.Fatal("expected the notes that belong to that point of the story")
    }

    input.History = []agent.HistoryMessage{{Role: "assistant", Content: "one", Scene: notes("Nira")}, {Role: "assistant", Content: "two", Scene: &model.Scene{}}, {Role: "user", Content: "three"}}
    if cleared := agent.Build(input); strings.Contains(cleared.Messages[len(cleared.Messages)-2].Content, "Off screen") {
        t.Fatal("expected cleared notes not to fall back to older ones")
    }
}

func TestBuild_PlacesAuthorNoteAtDepth(t *testing.T) {
    builtPrompt := agent.Build(baseInput())
    if len(builtPrompt.Messages) != 6 {
        t.Fatalf("expected 6 messages, got %d", len(builtPrompt.Messages))
    }

    note := builtPrompt.Messages[3]
    if note.Role != "system" || !strings.Contains(note.Content, "Keep it warm.") || !strings.Contains(note.Content, "short") {
        t.Errorf("expected the author note at depth 2, got %+v", note)
    }
}

func TestBuild_TruncatesOldestHistoryFirst(t *testing.T) {
    input := baseInput()
    input.AuthorNote, input.ReplyLength = "", ""
    long := strings.Repeat("kata ", 400)
    input.History = []agent.HistoryMessage{
        {Role: "user", Content: "OLDEST " + long},
        {Role: "assistant", Content: "MIDDLE " + long},
        {Role: "user", Content: "NEWEST"},
    }

    input.ContextTokens = 900
    input.MaxReplyTokens = 100

    builtPrompt := agent.Build(input)
    if builtPrompt.DroppedMessages == 0 {
        t.Fatal("expected some history to be dropped")
    }

    for _, message := range builtPrompt.Messages {
        if strings.HasPrefix(message.Content, "OLDEST") {
            t.Error("expected the oldest message dropped first, got it kept")
        }
    }

    if builtPrompt.Messages[len(builtPrompt.Messages)-1].Content != "NEWEST" {
        t.Error("expected the newest message kept, got it dropped")
    }

    if builtPrompt.Messages[0].Role != "system" {
        t.Error("expected the system prompt kept, got it dropped")
    }
}

func TestBuild_SplitsAndFillsExampleDialogs(t *testing.T) {
    input := baseInput()
    input.ExampleDialogue = "{{user}}: Hi\n{{char}}: Hello.\nEND_OF_DIALOG\n<START>\n{{char}}: *bows*\nEND_OF_DIALOG\n"
    sys := agent.Build(input).Messages[0].Content
    if strings.Contains(sys, "END_OF_DIALOG") || strings.Contains(sys, "<START>") {
        t.Error("expected <START> separators removed, got them in the prompt")
    }

    if !strings.Contains(sys, "Luqman: Hi\nMira: Hello.") || !strings.Contains(sys, "Mira: *bows*") {
        t.Errorf("expected example dialogs filled, got %s", sys)
    }
}

func TestBuild_ActivatesLoreByDepthAndPriorityPerScript(t *testing.T) {
    input := agent.PromptInput{
        CharName: "Mira", Personality: "Hangat.",
        History: []agent.HistoryMessage{
            {Role: "user", Content: "Dulu aku lihat naga."},
            {Role: "assistant", Content: "Oh ya?"},
            {Role: "user", Content: "Ceritakan soal kedai."},
        },
        Lore: []agent.LoreEntry{
            {Title: "Naga (depth 1)", Keys: []string{"naga"}, Content: "x", Depth: 1},
            {Title: "Naga (depth 3)", Keys: []string{"naga"}, Content: "x", Depth: 3, Priority: 1},
            {Title: "Kedai", Keys: []string{"kedai"}, Content: "x", Depth: 1, Priority: 5},
        },
        Scripts: []agent.ScriptReport{{Name: "Dunia", Kind: "lorebook"}},
    }

    input.Lore[1].Script, input.Lore[2].Script = 1, 1
    got := agent.Build(input)
    if strings.Join(got.ActiveLore, ",") != "Kedai,Naga (depth 3)" {
        t.Fatalf("expected lore in priority order within depth, got %v", got.ActiveLore)
    }

    if len(got.Scripts) != 1 || strings.Join(got.Scripts[0].Active, ",") != "Kedai,Naga (depth 3)" {
        t.Errorf("expected both scripts reported, got %+v", got.Scripts)
    }
}

func TestBuild_ContinueAddsInstructionAfterHistory(t *testing.T) {
    input := agent.PromptInput{
        CharName: "Ava", UserName: "Luqman",
        History: []agent.HistoryMessage{{Role: "user", Content: "Hai"}, {Role: "assistant", Content: "Halo, aku"}},
        AuthorNote: "Catatan", Continue: true,
    }

    got := agent.Build(input).Messages
    last := got[len(got)-1]
    if last.Role != "system" || last.Content != agent.ContinueInstruction {
        t.Fatalf("expected the continue instruction last, got %+v", last)
    }

    var lastTurn string
    for _, message := range got {
        if message.Role != "system" {
            lastTurn = message.Content
        }
    }

    if lastTurn != "Halo, aku" {
        t.Fatalf("expected the unfinished reply as the newest turn, got %+v", got)
    }

    input.Continue = false
    for _, message := range agent.Build(input).Messages {
        if message.Content == agent.ContinueInstruction {
            t.Fatal("expected no continue instruction, got one")
        }
    }
}

func TestBuild_ReportsPromptTitle(t *testing.T) {
    base := agent.PromptInput{CharName: "Ava", UserName: "Luqman"}
    if got := agent.Build(base).PromptTitle; got != agent.DefaultPromptTitle {
        t.Errorf("expected %q without a prompt, got %q", agent.DefaultPromptTitle, got)
    }

    base.PromptTitle = "Ignored"
    if got := agent.Build(base).PromptTitle; got != agent.DefaultPromptTitle {
        t.Errorf("expected an empty title to fall back, got %q", got)
    }

    base.GlobalPrompt, base.PromptTitle = "Narrate like a storyteller.", "Uchiha combat"
    built := agent.Build(base)
    if built.PromptTitle != "Uchiha combat" {
        t.Errorf("expected the active prompt title, got %q", built.PromptTitle)
    }

    if !strings.HasPrefix(built.Messages[0].Content, "Narrate like a storyteller.") {
        t.Errorf("expected the active prompt first in the system message, got %q", built.Messages[0].Content[:40])
    }
}

func TestBuild_AddsToolsSectionOnlyWhenOffered(t *testing.T) {
    input := baseInput()
    without := agent.Build(input)
    if strings.Contains(without.Messages[0].Content, "web_search") {
        t.Fatal("expected no tools guidance without tools, got it")
    }

    input.ToolsOffered = true
    with := agent.Build(input)
    if !strings.Contains(with.Messages[0].Content, "web_search") || !strings.Contains(with.Messages[0].Content, "ask Luqman one short question") {
        t.Fatalf("expected the tools guidance with the user's name, got %q", with.Messages[0].Content)
    }

    found := false
    for _, section := range with.Sections {
        found = found || section.Name == "tools"
    }

    if !found {
        t.Fatalf("expected a tools section in the preview, got %+v", with.Sections)
    }
}

func TestBuild_SendsOnlyRecentImages(t *testing.T) {
    input := baseInput()
    input.History = nil
    for index := 0; index < 5; index++ {
        input.History = append(input.History, agent.HistoryMessage{Role: "user", Content: "lihat", Images: []string{"https://media.example/a.webp"}})
    }

    built := agent.Build(input)
    withImages, placeholders := 0, 0
    for _, message := range built.Messages {
        if len(message.Images) > 0 {
            withImages++
        }

        if strings.HasPrefix(message.Content, agent.ImagePlaceholder) {
            placeholders++
        }
    }

    if withImages != 3 || placeholders != 2 {
        t.Fatalf("expected 3 messages with images and 2 placeholders, got %d and %d", withImages, placeholders)
    }

    last := built.Messages[len(built.Messages)-1]
    if len(last.Images) != 1 {
        t.Fatalf("expected the newest message to keep its image, got %+v", last)
    }
}

func TestBuild_CountsImageTokens(t *testing.T) {
    input := baseInput()
    plain := agent.Build(input).TotalTokens
    input.History[len(input.History)-1].Images = []string{"https://media.example/a.webp"}
    if got := agent.Build(input).TotalTokens; got != plain+agent.ImageTokens {
        t.Fatalf("expected %d tokens with one image, got %d", plain+agent.ImageTokens, got)
    }
}

func TestRedactDefinition_HidesOnlyFilledFields(t *testing.T) {
    input := baseInput()
    input.ExampleDialogue = ""
    agent.RedactDefinition(&input)
    if input.Personality != agent.HiddenDefinition || input.Scenario != agent.HiddenDefinition || input.ExampleDialogue != "" {
        t.Fatalf("expected filled fields hidden and empty ones kept, got %q %q %q", input.Personality, input.Scenario, input.ExampleDialogue)
    }

    built := agent.Build(input)
    if strings.Contains(built.Messages[0].Content, "barista") {
        t.Fatalf("expected the personality out of the preview, got %q", built.Messages[0].Content)
    }
}

func TestBuild_ReplacesSingleAndDoubleBraceNames(t *testing.T) {
    input := baseInput()
    input.Scenario = "{user} meets {CHAR}; {{ user }} waves at {{char}}; keep {username} and {chars}."
    system := agent.Build(input).Messages[0].Content
    if strings.Contains(system, "{user}") || strings.Contains(system, "{CHAR}") || strings.Contains(system, "{{ user }}") || !strings.Contains(system, "{username}") || !strings.Contains(system, "{chars}") {
        t.Fatalf("expected single and double brace names replaced only, got %q", system)
    }
}

func TestBuild_SilenceNoteIsLastAndOnlyAfterASilence(t *testing.T) {
    input := agent.PromptInput{CharName: "Mira", UserName: "Raka", ContextTokens: 8000, History: []agent.HistoryMessage{{Role: "user", Content: "Draw your sword."}, {Role: "assistant", Content: "*She lunges.*"}}}
    plain := agent.Build(input)
    if last := plain.Messages[len(plain.Messages)-1]; last.Content != "*She lunges.*" {
        t.Fatalf("expected no note without a silence, got %q", last.Content)
    }

    input.SilenceHours = 26
    built := agent.Build(input)
    last := built.Messages[len(built.Messages)-1]
    if last.Role != "user" || !strings.Contains(last.Content, "Raka has not answered for about a day") || !strings.Contains(last.Content, "Mira sends") {
        t.Fatalf("expected the silence note last with names filled, got %+v", last)
    }
}

func TestBuild_WritesMemoryLayersInOrder(t *testing.T) {
    input := baseInput()
    input.MemorySummary = "Raka arrived in Veyl."
    input.MemoryChapters = []agent.MemoryChapter{{Range: "Messages 1–20", Content: "They met at the gate."}, {Range: "Messages 21–40", Content: "They found the ring."}}
    input.MemoryFacts = []string{"Mira's scar is on her left hand"}
    input.CoveredMessages = 40
    got := agent.Build(input)
    system := got.Messages[0].Content
    story := strings.Index(system, "[Story so far]\nRaka arrived in Veyl.")
    first := strings.Index(system, "[Messages 1–20] They met at the gate.")
    second := strings.Index(system, "[Messages 21–40] They found the ring.")
    facts := strings.Index(system, "- Mira's scar is on her left hand")
    if story < 0 || first < story || second < first || facts < second {
        t.Fatalf("expected story, chapters, facts in order, got %q", system)
    }

    names := map[string]bool{}
    for _, section := range got.Sections {
        names[section.Name] = true
    }

    if !names["memory_story"] || !names["memory_chapters"] || !names["memory_facts"] || got.CoveredMessages != 40 {
        t.Fatalf("expected three memory sections and covered messages, got %+v %d", got.Sections, got.CoveredMessages)
    }
}
