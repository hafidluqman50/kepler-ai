package agent

// Owns: which lore entries are active for a turn (key match, recursion, budget) and why.
// Does not own: where active lore goes in the prompt (Build), loading scripts (chat_service.go).

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "sort"
    "strings"
    "unicode"
    "unicode/utf8"
)

const (
    LoreCanon = "Treat this world info as canon for this story: use it when it is relevant and never contradict it."
    LoreBudgetShare = 0.25
    loreRecursionRounds = 2
    maxInsertDepth = 10
    defaultScanMessages = 4
)

type LoreReport struct {
    Title string `json:"title"`
    Reason string `json:"reason"`
    Placement string `json:"placement"`
    InsertDepth int `json:"insert_depth,omitempty"`
    Tokens int `json:"tokens"`
    Dropped bool `json:"dropped,omitempty"`
}

type activeEntry struct {
    LoreEntry
    order int
    reason string
    tokens int
}

// Tier: per-request.
type LoreActivation struct {
    Kept []activeEntry
    Reports []LoreReport
}

func (activation LoreActivation) placed(placement string) []activeEntry {
    var output []activeEntry
    for _, entry := range activation.Kept {
        if entry.Placement == placement {
            output = append(output, entry)
        }
    }

    return output
}

func normalizeLore(entry LoreEntry) LoreEntry {
    if entry.Placement != model.LoreChat {
        entry.Placement = model.LoreWorld
        entry.InsertDepth = 0
    }

    if entry.InsertDepth < 0 {
        entry.InsertDepth = 0
    }

    if entry.InsertDepth > maxInsertDepth {
        entry.InsertDepth = maxInsertDepth
    }

    return entry
}

func loreBudget(input PromptInput) int {
    if input.ContextTokens <= 0 {
        return 0
    }

    budget := int(float64(input.ContextTokens-input.MaxReplyTokens) * LoreBudgetShare)
    if budget < 1 {
        budget = 1
    }

    return budget
}

func isWordRune(character rune) bool {
    return unicode.IsLetter(character) || unicode.IsDigit(character) || character == '_'
}

func unspaced(text string) bool {
    for _, character := range text {
        if unicode.In(character, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Thai) {
            return true
        }
    }

    return false
}

func matchKey(text, key string) bool {
    key = strings.ToLower(strings.TrimSpace(key))
    if key == "" {
        return false
    }

    if unspaced(key) {
        return strings.Contains(text, key)
    }

    for offset := 0; offset < len(text); {
        index := strings.Index(text[offset:], key)
        if index < 0 {
            return false
        }

        start, end := offset+index, offset+index+len(key)
        before, _ := utf8.DecodeLastRuneInString(text[:start])
        after, _ := utf8.DecodeRuneInString(text[end:])
        if (start == 0 || !isWordRune(before)) && (end == len(text) || !isWordRune(after)) {
            return true
        }

        offset = start + 1
    }

    return false
}

func firstKey(text string, keys []string) (string, bool) {
    for _, key := range keys {
        if matchKey(text, key) {
            return strings.TrimSpace(key), true
        }
    }

    return "", false
}

func ActivateLore(entries []LoreEntry, history []HistoryMessage, scanN, budget int) LoreActivation {
    if scanN <= 0 {
        scanN = defaultScanMessages
    }

    windows := map[int]string{}
    window := func(count int) string {
        if text, ok := windows[count]; ok {
            return text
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

    reasons := make([]string, len(entries))
    var fresh []int
    for index, entry := range entries {
        if entry.AlwaysActive {
            reasons[index] = "always"
            fresh = append(fresh, index)
            continue
        }

        depth := entry.Depth
        if depth <= 0 {
            depth = scanN
        }

        if key, ok := firstKey(window(depth), entry.Keys); ok {
            reasons[index] = "key: " + key
            fresh = append(fresh, index)
        }
    }

    for round := 0; round < loreRecursionRounds && len(fresh) > 0; round++ {
        sources := make([]string, len(fresh))
        for sourceIndex, index := range fresh {
            sources[sourceIndex] = strings.ToLower(entries[index].Content)
        }

        var next []int
        for index, entry := range entries {
            if reasons[index] != "" || len(entry.Keys) == 0 {
                continue
            }

            for sourceIndex, text := range sources {
                if _, ok := firstKey(text, entry.Keys); ok {
                    reasons[index] = "via: " + entries[fresh[sourceIndex]].Title
                    next = append(next, index)
                    break
                }
            }
        }

        fresh = next
    }

    var active []activeEntry
    for index, entry := range entries {
        if reasons[index] == "" {
            continue
        }

        entry = normalizeLore(entry)
        tokens := EstimateTokens(entry.Title + ": " + strings.TrimSpace(entry.Content))
        active = append(active, activeEntry{LoreEntry: entry, order: index, reason: reasons[index], tokens: tokens})
    }

    sort.SliceStable(active, func(index, otherIndex int) bool {
        left, right := active[index], active[otherIndex]
        if left.Priority != right.Priority {
            return left.Priority > right.Priority
        }

        if left.AlwaysActive != right.AlwaysActive {
            return left.AlwaysActive
        }

        return left.order < right.order
    })

    var activation LoreActivation
    used, full := 0, false
    for _, entry := range active {
        if !full && budget > 0 && used+entry.tokens > budget {
            full = true
        }

        report := LoreReport{Title: entry.Title, Reason: entry.reason, Placement: entry.Placement, InsertDepth: entry.InsertDepth, Tokens: entry.tokens, Dropped: full}
        activation.Reports = append(activation.Reports, report)
        if full {
            continue
        }

        used += entry.tokens
        activation.Kept = append(activation.Kept, entry)
    }

    return activation
}
