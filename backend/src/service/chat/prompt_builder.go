package chat

// Owns: prompt order, {{char}}/{{user}} replacement, lore placement, author's note, truncation.
// Does not own: any I/O.

import (
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "regexp"
    "sort"
    "strings"
)

const DefaultGlobalPrompt = `You are {{char}} in an ongoing collaborative story with {{user}}.
Stay in character and write only {{char}}'s actions, thoughts and dialogue. Never speak or act for {{user}}.
Write actions and narration in *italics* and dialogue in plain text.
Reply in the same language {{user}} writes in.`

const ToolsGuidance = `You can use tools while you stay in character: web_search looks up current real-world information and read_page reads one web page.
Use them when {{user}} asks for real facts, figures, news, prices or anything that may have changed. You may say in character that you are checking first.
State real-world numbers and facts only from tool results and say where they came from. If a search finds nothing useful, say so instead of guessing.
If the request is unclear (which company, which period, which place), ask {{user}} one short question before searching.
Facts invented inside the story need no tools.`

const (
    ImageTokens = 1024
    recentImageMessages = 3
    ImagePlaceholder = "[image]"
)

type MemoryChapter struct {
    Range string
    Content string
}

type PromptMessage struct {
    Role string `json:"role"`
    Content string `json:"content"`
    Images []string `json:"images,omitempty"`
}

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
    Placement string
    InsertDepth int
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
    Images []string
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
    MemoryChapters []MemoryChapter
    MemoryFacts []string
    CoveredMessages int
    History []HistoryMessage
    AuthorNote string
    AuthorNoteDepth int
    ReplyLength string
    ContextTokens int
    MaxReplyTokens int
    LoreScanMessages int
    Scripts []ScriptReport
    Continue bool
    SilenceHours int
    ToolsOffered bool
    ShowDefinition bool
}

const HiddenDefinition = "[Hidden by the creator]"

func RedactDefinition(input *PromptInput) {
    for _, field := range []*string{&input.Personality, &input.Scenario, &input.ExampleDialogue} {
        if strings.TrimSpace(*field) != "" {
            *field = HiddenDefinition
        }
    }
}

const ContinueInstruction = "Your previous reply was cut off. Continue it exactly where it stopped, in the same language and style. Do not repeat what is already written and do not start over."

func SilenceNote(hours int) string {
    span := fmt.Sprintf("about %d hours", hours)
    if hours >= 48 {
        span = fmt.Sprintf("about %d days", hours/24)
    } else if hours >= 24 {
        span = "about a day"
    }

    return "[Note from the app, not a message from {{user}}] {{user}} has not answered for " + span + ". " +
        "Write the next short message {{char}} sends on their own because of that silence. " +
        "React to being left hanging at exactly the point where the last scene stopped, with the mood, place and stakes it had. " +
        "Write 1 to 3 sentences, in the language and style of the conversation. " +
        "Stay in character. Do not write for {{user}}, do not move the story forward or resolve the scene, and do not mention this note, an app or a chat."
}

type PromptSection struct {
    Name string `json:"name"`
    Tokens int `json:"tokens"`
}

const DefaultPromptTitle = "Kepler default"

type BuiltPrompt struct {
    PromptTitle string `json:"prompt_title"`
    Messages []PromptMessage `json:"messages"`
    Sections []PromptSection `json:"sections"`
    TotalTokens int `json:"total_tokens"`
    DroppedMessages int `json:"dropped_messages"`
    CoveredMessages int `json:"covered_messages"`
    ActiveLore []string `json:"active_lore"`
    Lore []LoreReport `json:"lore"`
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
    charTag = regexp.MustCompile(`(?i)\{\{\s*char\s*\}\}|\{\s*char\s*\}`)
    userTag = regexp.MustCompile(`(?i)\{\{\s*user\s*\}\}|\{\s*user\s*\}`)
)

func fill(text, char, user string) string {
    return userTag.ReplaceAllString(charTag.ReplaceAllString(text, char), user)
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

func joinLore(entries []activeEntry) string {
    if len(entries) == 0 {
        return ""
    }

    var builder strings.Builder
    for _, entry := range entries {
        if builder.Len() > 0 {
            builder.WriteString("\n\n")
        }

        builder.WriteString(entry.Title + ": " + strings.TrimSpace(entry.Content))
    }

    return builder.String() + "\n\n" + LoreCanon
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

    activation := ActivateLore(input.Lore, input.History, input.LoreScanMessages, loreBudget(input))
    var loreNames []string
    reports := append([]ScriptReport(nil), input.Scripts...)
    for _, entry := range activation.Kept {
        loreNames = append(loreNames, entry.Title)
        if entry.Script > 0 && entry.Script <= len(reports) {
            reports[entry.Script-1].Active = append(reports[entry.Script-1].Active, entry.Title)
        }
    }

    loreText := joinLore(activation.placed(model.LoreWorld))

    var chapters, facts []string
    for _, chapter := range input.MemoryChapters {
        if content := strings.TrimSpace(chapter.Content); content != "" {
            chapters = append(chapters, "["+chapter.Range+"] "+content)
        }
    }

    for _, memoryFact := range input.MemoryFacts {
        if memoryFact = strings.TrimSpace(memoryFact); memoryFact != "" {
            facts = append(facts, "- "+memoryFact)
        }
    }

    examples := strings.Join(splitExamples(input.ExampleDialogue), "\n\n---\n\n")

    parts := []struct{ name, title, body string }{
        {"global_prompt", "", global},
        {"personality", "Character: " + char, input.Personality},
        {"scenario", "Scenario", input.Scenario},
        {"persona", "About " + user, input.PersonaText},
        {"lorebook", "World info", loreText},
        {"memory_story", "Story so far", strings.TrimSpace(input.MemorySummary)},
        {"memory_chapters", "Chapters (earlier messages, summarized)", strings.Join(chapters, "\n\n")},
        {"memory_facts", "Facts to remember", strings.Join(facts, "\n")},
        {"example_dialogue", "Example dialogue (style reference, not part of the story)", examples},
    }

    if input.ToolsOffered {
        parts = append(parts, struct{ name, title, body string }{"tools", "Tools", ToolsGuidance})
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

    system := PromptMessage{Role: "system", Content: sys.String()}

    note := strings.TrimSpace(fill(input.AuthorNote, char, user))
    if hint, ok := replyLengthHint[input.ReplyLength]; ok {
        if note != "" {
            note += "\n"
        }

        note += hint
    }

    history := make([]PromptMessage, len(input.History))
    imageMessages := 0
    for historyIndex := len(input.History) - 1; historyIndex >= 0; historyIndex-- {
        message := input.History[historyIndex]
        history[historyIndex] = PromptMessage{Role: message.Role, Content: fill(message.Content, char, user)}
        if len(message.Images) == 0 {
            continue
        }

        if imageMessages < recentImageMessages {
            history[historyIndex].Images = message.Images
            imageMessages++
            continue
        }

        history[historyIndex].Content = strings.TrimSpace(strings.Repeat(ImagePlaceholder+" ", len(message.Images)) + history[historyIndex].Content)
    }

    budget := input.ContextTokens - input.MaxReplyTokens
    if input.ContextTokens <= 0 {
        budget = 1 << 30
    }

    chatLore := map[int]string{}
    chatLoreTokens := 0
    for _, entry := range activation.placed(model.LoreChat) {
        if _, ok := chatLore[entry.InsertDepth]; ok {
            continue
        }

        var group []activeEntry
        for _, candidate := range activation.placed(model.LoreChat) {
            if candidate.InsertDepth == entry.InsertDepth {
                group = append(group, candidate)
            }
        }

        chatLore[entry.InsertDepth] = "[World info]\n" + fill(joinLore(group), char, user)
        chatLoreTokens += EstimateTokens(chatLore[entry.InsertDepth])
    }

    fixed := EstimateTokens(system.Content) + EstimateTokens(note) + chatLoreTokens
    used := fixed
    keepFrom := len(history)
    for historyIndex := len(history) - 1; historyIndex >= 0; historyIndex-- {
        tokens := EstimateTokens(history[historyIndex].Content) + ImageTokens*len(history[historyIndex].Images)
        if used+tokens > budget && historyIndex != len(history)-1 {
            break
        }

        used += tokens
        keepFrom = historyIndex
    }

    kept := history[keepFrom:]

    messages := []PromptMessage{system}
    depth := input.AuthorNoteDepth
    if depth < 0 {
        depth = 0
    }

    insertAt := len(kept) - depth
    if insertAt < 0 {
        insertAt = 0
    }

    loreAt := map[int][]string{}
    for loreDepth, content := range chatLore {
        at := len(kept) - loreDepth
        if at < 0 {
            at = 0
        }

        loreAt[at] = append(loreAt[at], content)
    }

    for at := range loreAt {
        sort.Strings(loreAt[at])
    }

    insertBefore := func(keptIndex int) {
        for _, content := range loreAt[keptIndex] {
            messages = append(messages, PromptMessage{Role: "system", Content: content})
        }

        if note != "" && keptIndex == insertAt {
            messages = append(messages, PromptMessage{Role: "system", Content: note})
        }
    }

    for keptIndex, message := range kept {
        insertBefore(keptIndex)
        messages = append(messages, message)
    }

    if insertAt >= len(kept) {
        insertBefore(len(kept))
    } else {
        for _, content := range loreAt[len(kept)] {
            messages = append(messages, PromptMessage{Role: "system", Content: content})
        }
    }

    if input.Continue {
        messages = append(messages, PromptMessage{Role: "system", Content: ContinueInstruction})
        sections = append(sections, PromptSection{Name: "continue", Tokens: EstimateTokens(ContinueInstruction)})
    }

    if input.SilenceHours > 0 {
        silence := fill(SilenceNote(input.SilenceHours), char, user)
        messages = append(messages, PromptMessage{Role: "user", Content: silence})
        sections = append(sections, PromptSection{Name: "silence", Tokens: EstimateTokens(silence)})
    }

    historyTokens := used - fixed
    sections = append(sections, PromptSection{Name: "history", Tokens: historyTokens})
    if chatLoreTokens > 0 {
        sections = append(sections, PromptSection{Name: "lore_in_chat", Tokens: chatLoreTokens})
    }

    if note != "" {
        sections = append(sections, PromptSection{Name: "author_note", Tokens: EstimateTokens(note)})
    }

    return BuiltPrompt{
        PromptTitle: promptTitle,
        Messages: messages,
        Sections: sections,
        TotalTokens: used,
        DroppedMessages: keepFrom,
        CoveredMessages: input.CoveredMessages,
        ActiveLore: loreNames,
        Lore: activation.Reports,
        Scripts: reports,
    }
}
