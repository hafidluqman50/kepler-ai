package chat

// Owns: prompt order, {{char}}/{{user}} replacement, lore activation, author's note, truncation.
// Does not own: any I/O.

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "regexp"
    "sort"
    "strings"
)

const DefaultGlobalPrompt = `You are {{char}} in an ongoing collaborative story with {{user}}.
Stay in character and write only {{char}}'s actions, thoughts and dialogue. Never speak or act for {{user}}.
Write actions and narration in *italics* and dialogue in plain text.
Reply in the same language {{user}} writes in.`

// Tier: per-process, read-only.
var replyLengthHint = map[string]string{
    "short": "Keep this reply short: one or two paragraphs.",
    "medium": "Keep this reply to about three paragraphs.",
    "long": "Write a long, detailed reply of four or more paragraphs.",
}

type LoreEntry struct {
    Title string
    Keys []string
    Content string
    AlwaysActive bool
    Priority int
    Depth int
    Script int
}

type ScriptReport struct {
    Name string `json:"name"`
    Kind string `json:"kind"`
    Active []string `json:"active,omitempty"`
    Error string `json:"error,omitempty"`
    Logs []string `json:"logs,omitempty"`
    DurationMS int64 `json:"duration_ms,omitempty"`
}

type HistoryMessage struct {
    Role string
    Content string
}

type PromptInput struct {
    GlobalPrompt string
    PromptTitle string
    CharName string
    Personality string
    Scenario string
    ExampleDialogue string
    UserName string
    PersonaText string
    Lore []LoreEntry
    MemorySummary string
    MemoryFacts []string
    History []HistoryMessage
    AuthorNote string
    AuthorNoteDepth int
    ReplyLength string
    ContextTokens int
    MaxReplyTokens int
    LoreScanMessages int
    Scripts []ScriptReport
    Continue bool
}

const ContinueInstruction = "Your previous reply was cut off. Continue it exactly where it stopped, in the same language and style. Do not repeat what is already written and do not start over."

type PromptSection struct {
    Name string `json:"name"`
    Tokens int `json:"tokens"`
}

const DefaultPromptTitle = "Kepler default"

type BuiltPrompt struct {
    PromptTitle string `json:"prompt_title"`
    Messages []external.Message `json:"messages"`
    Sections []PromptSection `json:"sections"`
    TotalTokens int `json:"total_tokens"`
    DroppedMessages int `json:"dropped_messages"`
    ActiveLore []string `json:"active_lore"`
    Scripts []ScriptReport `json:"scripts"`
}

func EstimateTokens(text string) int {
    count := len([]rune(text))
    if count == 0 {
        return 0
    }

    return count/4 + 1
}

var (
    charTag = regexp.MustCompile(`(?i)\{\{\s*char\s*\}\}`)
    userTag = regexp.MustCompile(`(?i)\{\{\s*user\s*\}\}`)
)

func fill(text, char, user string) string {
    return userTag.ReplaceAllString(charTag.ReplaceAllString(text, char), user)
}

func activeLore(entries []LoreEntry, history []HistoryMessage, scanN int) []LoreEntry {
    if scanN <= 0 {
        scanN = 4
    }

    windows := map[int]string{}
    window := func(count int) string {
        if word, ok := windows[count]; ok {
            return word
        }

        start := len(history) - count
        if start < 0 {
            start = 0
        }

        var builder strings.Builder
        for _, message := range history[start:] {
            builder.WriteString(strings.ToLower(message.Content))
            builder.WriteByte('\n')
        }

        windows[count] = builder.String()
        return windows[count]
    }

    var output []LoreEntry
    for _, entry := range entries {
        if entry.AlwaysActive {
            output = append(output, entry)
            continue
        }

        depth := entry.Depth
        if depth <= 0 {
            depth = scanN
        }

        text := window(depth)
        for _, key := range entry.Keys {
            key = strings.ToLower(strings.TrimSpace(key))
            if key != "" && strings.Contains(text, key) {
                output = append(output, entry)
                break
            }
        }
    }

    sort.SliceStable(output, func(index, otherIndex int) bool { return output[index].Priority > output[otherIndex].Priority })
    return output
}

var exampleSep = regexp.MustCompile(`(?mi)^\s*(END_OF_DIALOG|<START>)\s*$`)

func splitExamples(text string) []string {
    var output []string
    for _, part := range exampleSep.Split(text, -1) {
        if trimmed := strings.TrimSpace(part); trimmed != "" {
            output = append(output, trimmed)
        }
    }

    return output
}

func section(builder *strings.Builder, title, body string) {
    body = strings.TrimSpace(body)
    if body == "" {
        return
    }

    if builder.Len() > 0 {
        builder.WriteString("\n\n")
    }

    builder.WriteString("[" + title + "]\n" + body)
}

func Build(input PromptInput) BuiltPrompt {
    char, user := input.CharName, input.UserName
    if user == "" {
        user = "User"
    }

    global, promptTitle := input.GlobalPrompt, strings.TrimSpace(input.PromptTitle)
    if strings.TrimSpace(global) == "" {
        global, promptTitle = DefaultGlobalPrompt, DefaultPromptTitle
    } else if promptTitle == "" {
        promptTitle = "Custom prompt"
    }

    lore := activeLore(input.Lore, input.History, input.LoreScanMessages)
    var loreText strings.Builder
    var loreNames []string
    reports := append([]ScriptReport(nil), input.Scripts...)
    for _, entry := range lore {
        loreNames = append(loreNames, entry.Title)
        if entry.Script > 0 && entry.Script <= len(reports) {
            reports[entry.Script-1].Active = append(reports[entry.Script-1].Active, entry.Title)
        }

        if loreText.Len() > 0 {
            loreText.WriteString("\n\n")
        }

        loreText.WriteString(entry.Title + ": " + strings.TrimSpace(entry.Content))
    }

    var memory strings.Builder
    memory.WriteString(strings.TrimSpace(input.MemorySummary))
    for _, memoryFact := range input.MemoryFacts {
        if memory.Len() > 0 {
            memory.WriteString("\n")
        }

        memory.WriteString("- " + strings.TrimSpace(memoryFact))
    }

    examples := strings.Join(splitExamples(input.ExampleDialogue), "\n\n---\n\n")

    parts := []struct{ name, title, body string }{
        {"global_prompt", "", global},
        {"personality", "Character: " + char, input.Personality},
        {"scenario", "Scenario", input.Scenario},
        {"persona", "About " + user, input.PersonaText},
        {"lorebook", "World info", loreText.String()},
        {"memory", "Memory", memory.String()},
        {"example_dialogue", "Example dialogue (style reference, not part of the story)", examples},
    }

    var sys strings.Builder
    var sections []PromptSection
    for _, block := range parts {
        body := fill(block.body, char, user)
        if strings.TrimSpace(body) == "" {
            continue
        }

        before := sys.Len()
        if block.title == "" {
            sys.WriteString(strings.TrimSpace(body))
        } else {
            section(&sys, block.title, body)
        }

        sections = append(sections, PromptSection{Name: block.name, Tokens: EstimateTokens(sys.String()[before:])})
    }

    system := external.Message{Role: "system", Content: sys.String()}

    note := strings.TrimSpace(fill(input.AuthorNote, char, user))
    if hint, ok := replyLengthHint[input.ReplyLength]; ok {
        if note != "" {
            note += "\n"
        }

        note += hint
    }

    history := make([]external.Message, len(input.History))
    for historyIndex, message := range input.History {
        history[historyIndex] = external.Message{Role: message.Role, Content: fill(message.Content, char, user)}
    }

    budget := input.ContextTokens - input.MaxReplyTokens
    if input.ContextTokens <= 0 {
        budget = 1 << 30
    }

    fixed := EstimateTokens(system.Content) + EstimateTokens(note)
    used := fixed
    keepFrom := len(history)
    for historyIndex := len(history) - 1; historyIndex >= 0; historyIndex-- {
        tokens := EstimateTokens(history[historyIndex].Content)
        if used+tokens > budget && historyIndex != len(history)-1 {
            break
        }

        used += tokens
        keepFrom = historyIndex
    }

    kept := history[keepFrom:]

    msgs := []external.Message{system}
    depth := input.AuthorNoteDepth
    if depth < 0 {
        depth = 0
    }

    insertAt := len(kept) - depth
    if insertAt < 0 {
        insertAt = 0
    }

    for keptIndex, message := range kept {
        if note != "" && keptIndex == insertAt {
            msgs = append(msgs, external.Message{Role: "system", Content: note})
        }

        msgs = append(msgs, message)
    }

    if note != "" && insertAt >= len(kept) {
        msgs = append(msgs, external.Message{Role: "system", Content: note})
    }

    if input.Continue {
        msgs = append(msgs, external.Message{Role: "system", Content: ContinueInstruction})
        sections = append(sections, PromptSection{Name: "continue", Tokens: EstimateTokens(ContinueInstruction)})
    }

    historyTokens := used - fixed
    sections = append(sections, PromptSection{Name: "history", Tokens: historyTokens})
    if note != "" {
        sections = append(sections, PromptSection{Name: "author_note", Tokens: EstimateTokens(note)})
    }

    return BuiltPrompt{
        PromptTitle: promptTitle,
        Messages: msgs,
        Sections: sections,
        TotalTokens: used,
        DroppedMessages: keepFrom,
        ActiveLore: loreNames,
        Scripts: reports,
    }
}
