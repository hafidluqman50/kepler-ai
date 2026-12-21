package chat_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "strings"
    "testing"
)

func TestCompactionDue_AtFortyUncoveredWithAutoOn(t *testing.T) {
    on, off := model.Chat{AutoMemory: true}, model.Chat{}
    if chat.CompactionDue(on, chat.CompactAt-1) || !chat.CompactionDue(on, chat.CompactAt) || chat.CompactionDue(off, 100) {
        t.Fatal("expected due only at 40 uncovered messages with auto summary on")
    }
}

func TestParseChapter_ReadsJSONFencedJSONAndPlainText(t *testing.T) {
    chapter, facts := chat.ParseChapter(`{"chapter":"Raka met Mira.","facts":["Mira has a scar"]}`)
    if chapter != "Raka met Mira." || len(facts) != 1 {
        t.Fatalf("expected JSON parsed, got %q %v", chapter, facts)
    }

    chapter, facts = chat.ParseChapter("```json\n{\"chapter\": \"Hujan turun.\", \"facts\": []}\n```")
    if chapter != "Hujan turun." || len(facts) != 0 {
        t.Fatalf("expected fenced JSON parsed, got %q %v", chapter, facts)
    }

    chapter, facts = chat.ParseChapter("They walked home together.")
    if chapter != "They walked home together." || facts != nil {
        t.Fatalf("expected plain text kept as the chapter, got %q %v", chapter, facts)
    }
}

func TestParseStory_ReadsJSONOrText(t *testing.T) {
    if story := chat.ParseStory(`{"story":"So far, peace."}`); story != "So far, peace." {
        t.Fatalf("expected the story field, got %q", story)
    }

    if story := chat.ParseStory("Plain story."); story != "Plain story." {
        t.Fatalf("expected plain text, got %q", story)
    }
}

func TestTotals_CountsEverySwipeAndSummaryCalls(t *testing.T) {
    messages := []model.ChatMessage{
        {Role: model.RoleUser, Usage: model.TokenUsage{Input: 999}},
        {Role: model.RoleAssistant, Usage: model.TokenUsage{Input: 100, Output: 10}},
        {Role: model.RoleAssistant, Swipes: model.Swipes{
            {Usage: model.TokenUsage{Input: 200, Output: 20, Cached: 150}},
            {Usage: model.TokenUsage{Input: 210, Output: 30, Reasoning: 5, Estimated: true}},
        }},
    }

    totals := chat.Totals(messages, model.TokenUsage{Input: 50, Output: 5, Calls: 2})
    if totals.Input != 560 || totals.Output != 65 || totals.Cached != 150 || totals.Reasoning != 5 || totals.SummaryCalls != 2 || !totals.Estimated {
        t.Fatalf("expected assistant swipes and summary calls counted, got %+v", totals)
    }
}

func TestBuild_WritesMemoryLayersInOrder(t *testing.T) {
    input := baseInput()
    input.MemorySummary = "Raka arrived in Veyl."
    input.MemoryChapters = []chat.MemoryChapter{{Range: "Messages 1–20", Content: "They met at the gate."}, {Range: "Messages 21–40", Content: "They found the ring."}}
    input.MemoryFacts = []string{"Mira's scar is on her left hand"}
    input.CoveredMessages = 40
    got := chat.Build(input)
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
