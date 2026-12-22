package agent_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "strings"
    "testing"
)

func reasons(activation agent.LoreActivation) map[string]string {
    output := map[string]string{}
    for _, report := range activation.Reports {
        if !report.Dropped {
            output[report.Title] = report.Reason
        }
    }

    return output
}

func TestActivateLore_MatchesWholeWordsOnly(t *testing.T) {
    history := []agent.HistoryMessage{{Role: "user", Content: "That was nice, Diana. Pass the ICE, please."}}
    entries := []agent.LoreEntry{
        {Title: "Ice", Keys: []string{"ice"}, Content: "x"},
        {Title: "An", Keys: []string{"an"}, Content: "x"},
        {Title: "Dia", Keys: []string{"dia"}, Content: "x"},
    }

    got := reasons(agent.ActivateLore(entries, history, 4, 0))
    if len(got) != 1 || got["Ice"] != "key: ice" {
        t.Fatalf("expected only Ice by whole word, got %v", got)
    }
}

func TestActivateLore_MatchesPhrasesIndonesianAndJapanese(t *testing.T) {
    history := []agent.HistoryMessage{
        {Role: "user", Content: "Aku pakai Mata Sharingan-ku!"},
        {Role: "assistant", Content: "彼は写輪眼を使った。"},
    }

    entries := []agent.LoreEntry{
        {Title: "Sharingan", Keys: []string{"mata sharingan"}, Content: "x"},
        {Title: "写輪眼", Keys: []string{"写輪眼"}, Content: "x"},
        {Title: "Mata", Keys: []string{"matahari"}, Content: "x"},
    }

    got := reasons(agent.ActivateLore(entries, history, 4, 0))
    if got["Sharingan"] == "" || got["写輪眼"] == "" || got["Mata"] != "" {
        t.Fatalf("expected the phrase and the Japanese key only, got %v", got)
    }
}

func TestActivateLore_RecursesTwoRoundsOnly(t *testing.T) {
    history := []agent.HistoryMessage{{Role: "user", Content: "Use Amaterasu."}}
    entries := []agent.LoreEntry{
        {Title: "Amaterasu", Keys: []string{"amaterasu"}, Content: "Black flames that need a Mangekyo."},
        {Title: "Mangekyo", Keys: []string{"mangekyo"}, Content: "An evolved Sharingan of the Uchiha."},
        {Title: "Uchiha", Keys: []string{"uchiha"}, Content: "A clan whose power draws on chakra."},
        {Title: "Chakra", Keys: []string{"chakra"}, Content: "Body and spirit energy."},
        {Title: "Unrelated", Keys: []string{"amaterasu"}, Content: "Nothing else.", Priority: -1},
    }

    got := reasons(agent.ActivateLore(entries, history, 4, 0))
    if got["Amaterasu"] != "key: amaterasu" || got["Mangekyo"] != "via: Amaterasu" || got["Uchiha"] != "via: Mangekyo" {
        t.Fatalf("expected a two-round chain, got %v", got)
    }

    if _, ok := got["Chakra"]; ok {
        t.Fatalf("expected no third round, got %v", got)
    }

    if got["Unrelated"] != "key: amaterasu" {
        t.Errorf("expected an entry to activate once with its first reason, got %v", got)
    }
}

func TestActivateLore_BudgetDropsLowestPriorityWhole(t *testing.T) {
    long := strings.Repeat("word ", 200)
    entries := []agent.LoreEntry{
        {Title: "Rules", Content: "Chakra runs out.", AlwaysActive: true},
        {Title: "Keyed", Keys: []string{"war"}, Content: "Short.", Priority: 0},
        {Title: "Big", Keys: []string{"war"}, Content: long, Priority: -1},
        {Title: "Low", Keys: []string{"war"}, Content: "Tiny.", Priority: -2},
    }

    activation := agent.ActivateLore(entries, []agent.HistoryMessage{{Role: "user", Content: "The war began."}}, 4, 60)
    var order, dropped []string
    for _, report := range activation.Reports {
        order = append(order, report.Title)
        if report.Dropped {
            dropped = append(dropped, report.Title)
        }
    }

    if strings.Join(order, ",") != "Rules,Keyed,Big,Low" {
        t.Fatalf("expected always-active first at equal priority, got %v", order)
    }

    if strings.Join(dropped, ",") != "Big,Low" || len(activation.Kept) != 2 {
        t.Fatalf("expected Big and everything after it left out, got dropped %v kept %d", dropped, len(activation.Kept))
    }
}

func TestBuild_PlacesChatLoreAtDepthWithCanon(t *testing.T) {
    input := baseInput()
    input.AuthorNote, input.ReplyLength = "", ""
    input.Lore = []agent.LoreEntry{
        {Title: "World", Content: "In the system.", AlwaysActive: true},
        {Title: "Near", Content: "Close to the end.", AlwaysActive: true, Placement: model.LoreChat, InsertDepth: 1},
        {Title: "Edge", Content: "At the very end.", AlwaysActive: true, Placement: model.LoreChat, InsertDepth: 0},
        {Title: "Deep", Content: "Before everything.", AlwaysActive: true, Placement: model.LoreChat, InsertDepth: 10},
    }

    got := agent.Build(input)
    system := got.Messages[0].Content
    if !strings.Contains(system, "World: In the system.\n\n"+agent.LoreCanon) || strings.Contains(system, "Near") {
        t.Fatalf("expected only world lore plus canon in the system message, got %q", system)
    }

    var roles []string
    for _, message := range got.Messages[1:] {
        label := message.Role
        if message.Role == "system" {
            label = strings.SplitN(strings.TrimPrefix(message.Content, "[World info]\n"), ":", 2)[0]
            if !strings.HasSuffix(message.Content, agent.LoreCanon) {
                t.Errorf("expected canon at the end of in-chat lore, got %q", message.Content)
            }
        }

        roles = append(roles, label)
    }

    if strings.Join(roles, ",") != "Deep,assistant,user,assistant,Near,user,Edge" {
        t.Fatalf("expected lore at depths 10, 1 and 0, got %v", roles)
    }

    if len(got.Lore) != 4 {
        t.Errorf("expected four lore reports, got %+v", got.Lore)
    }
}

func TestBuild_ChatLoreComesBeforeAuthorNoteAtSameDepth(t *testing.T) {
    input := baseInput()
    input.Lore = []agent.LoreEntry{{Title: "Near", Content: "x", AlwaysActive: true, Placement: model.LoreChat, InsertDepth: 2}}
    messages := agent.Build(input).Messages
    for index, message := range messages {
        if strings.HasPrefix(message.Content, "[World info]") {
            if !strings.HasPrefix(messages[index+1].Content, "Keep it warm.") {
                t.Fatalf("expected the author's note right after the lore, got %q", messages[index+1].Content)
            }

            return
        }
    }

    t.Fatal("expected an in-chat lore message")
}

func TestBuild_NoLoreMeansNoCanon(t *testing.T) {
    input := baseInput()
    input.Lore = nil
    if got := agent.Build(input); strings.Contains(got.Messages[0].Content, agent.LoreCanon) {
        t.Fatalf("expected no canon line without lore, got %q", got.Messages[0].Content)
    }
}

func TestBuild_HistoryShrinksBeforeLore(t *testing.T) {
    input := baseInput()
    input.ContextTokens, input.MaxReplyTokens = 400, 50
    input.Lore = []agent.LoreEntry{{Title: "Rules", Content: strings.Repeat("rule ", 40), AlwaysActive: true}}
    input.History = nil
    for index := 0; index < 30; index++ {
        input.History = append(input.History, agent.HistoryMessage{Role: "user", Content: strings.Repeat("talk ", 20)})
    }

    got := agent.Build(input)
    if got.DroppedMessages == 0 || len(got.ActiveLore) != 1 {
        t.Fatalf("expected history trimmed and lore kept, got dropped %d lore %v", got.DroppedMessages, got.ActiveLore)
    }
}
