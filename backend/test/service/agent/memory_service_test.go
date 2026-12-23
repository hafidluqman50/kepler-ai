package agent_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "testing"
)

func TestParseChapter_ReadsJSONFencedJSONAndPlainText(t *testing.T) {
    chapter, facts := agent.ParseChapter(`{"chapter":"Raka met Mira.","facts":["Mira has a scar"]}`)
    if chapter != "Raka met Mira." || len(facts) != 1 {
        t.Fatalf("expected JSON parsed, got %q %v", chapter, facts)
    }

    chapter, facts = agent.ParseChapter("```json\n{\"chapter\": \"Hujan turun.\", \"facts\": []}\n```")
    if chapter != "Hujan turun." || len(facts) != 0 {
        t.Fatalf("expected fenced JSON parsed, got %q %v", chapter, facts)
    }

    chapter, facts = agent.ParseChapter("They walked home together.")
    if chapter != "They walked home together." || facts != nil {
        t.Fatalf("expected plain text kept as the chapter, got %q %v", chapter, facts)
    }
}

func TestParseStory_ReadsJSONOrText(t *testing.T) {
    if story := agent.ParseStory(`{"story":"So far, peace."}`); story != "So far, peace." {
        t.Fatalf("expected the story field, got %q", story)
    }

    if story := agent.ParseStory("Plain story."); story != "Plain story." {
        t.Fatalf("expected plain text, got %q", story)
    }
}

func TestParseMemory_RejectsBrokenJSON(t *testing.T) {
    for _, text := range []string{
        "```json\n{\n  \"chapter\": \"Luqman turun tangan menyelamatkan Nira dari perund",
        `{"chapter": "Raka met Mira.", "facts": ["Mira has`,
        `Here it is: {"chapter": "Raka met`,
        "```json\n{",
    } {
        if chapter, facts := agent.ParseChapter(text); chapter != "" || facts != nil {
            t.Fatalf("expected broken JSON rejected, got %q %v", chapter, facts)
        }
    }

    if story := agent.ParseStory(`{"story": "So far, pea`); story != "" {
        t.Fatalf("expected a broken story rejected, got %q", story)
    }
}
