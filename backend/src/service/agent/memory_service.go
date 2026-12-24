package agent

// Owns: writing chapters and the merged story with the model: instructions, request text, parsing the answer.
// Does not own: when to summarize and what is stored (service/chat/chat_memory_service.go).

import (
    "context"
    "encoding/json"
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "net/http"
    "slices"
    "strings"

    einomodel "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino/schema"
)

const memoryTokens = 8192

type ChapterRequest struct {
    Story string
    Entries []model.MemoryEntry
    Messages []model.ChatMessage
    CharName string
    UserName string
}

type ChapterDraft struct {
    Chapter string
    Facts []string
    Usage model.TokenUsage
}

func WriteChapter(ctx context.Context, replyModel external.ReplyModel, request ChapterRequest) (ChapterDraft, error) {
    text, usage, err := generateMemory(ctx, replyModel, CompactionPrompt, chapterRequestText(request))
    if err != nil {
        return ChapterDraft{}, err
    }

    chapter, facts := ParseChapter(text)
    return ChapterDraft{Chapter: chapter, Facts: facts, Usage: usage}, nil
}

func WriteStory(ctx context.Context, replyModel external.ReplyModel, story string, chapters []model.MemoryEntry) (string, model.TokenUsage, error) {
    var request strings.Builder
    request.WriteString("Existing story so far:\n")
    request.WriteString(orNone(story))
    request.WriteString("\n\nSummaries to merge, oldest first:\n")
    for _, chapter := range chapters {
        request.WriteString("- " + chapter.Content + "\n")
    }

    text, usage, err := generateMemory(ctx, replyModel, MergePrompt, request.String())
    if err != nil {
        return "", model.TokenUsage{}, err
    }

    return ParseStory(text), usage, nil
}

func chapterRequestText(input ChapterRequest) string {
    var request strings.Builder
    request.WriteString("Story so far:\n" + orNone(input.Story) + "\n\nExisting facts:\n")
    facts := 0
    for _, entry := range input.Entries {
        if entry.Kind == model.MemoryFact {
            request.WriteString("- " + entry.Content + "\n")
            facts++
        }
    }

    if facts == 0 {
        request.WriteString("(none)\n")
    }

    request.WriteString("\nMessages to summarize:\n" + spokenLines(input.Messages, input.CharName, input.UserName))
    return request.String()
}

func spokenLines(messages []model.ChatMessage, charName, userName string) string {
    var lines strings.Builder
    for _, message := range messages {
        speaker := charName
        if message.Role == model.RoleUser {
            speaker = userName
        }

        content := strings.TrimSpace(message.Content)
        for range message.Images {
            content = strings.TrimSpace(content + " " + ImagePlaceholder)
        }

        lines.WriteString(speaker + ": " + content + "\n\n")
    }

    return lines.String()
}

func orNone(text string) string {
    if text = strings.TrimSpace(text); text == "" {
        return "(none)"
    }

    return text
}

func generateMemory(ctx context.Context, replyModel external.ReplyModel, instruction, request string, options ...einomodel.Option) (string, model.TokenUsage, error) {
    sent := []*schema.Message{schema.SystemMessage(instruction), schema.UserMessage(request)}
    text, usage, finished, err := askMemory(ctx, replyModel, sent, append(slices.Clone(options), einomodel.WithMaxTokens(memoryTokens))...)
    if err != nil && !limitRefused(err) {
        return "", model.TokenUsage{}, err
    }

    if err == nil && finished {
        return text, usage, nil
    }

    if err != nil {
        options = nil
    }

    slog.WarnContext(ctx, "agent: summary retried without an output limit", "output_tokens", usage.Output, "error", err)
    text, retryUsage, finished, err := askMemory(ctx, replyModel, sent, options...)
    if err != nil {
        return "", model.TokenUsage{}, err
    }

    if !finished {
        return "", model.TokenUsage{}, &core.AppError{Message: "agent: the model ran out of output tokens before finishing the summary; nothing was changed", StatusCode: http.StatusBadGateway}
    }

    return text, usage.Add(retryUsage), nil
}

func limitRefused(err error) bool {
    var upstream *external.UpstreamError
    return errors.As(err, &upstream) && (upstream.Status == http.StatusBadRequest || upstream.Status == http.StatusUnprocessableEntity)
}

func askMemory(ctx context.Context, replyModel external.ReplyModel, sent []*schema.Message, options ...einomodel.Option) (string, model.TokenUsage, bool, error) {
    reply, err := replyModel.Model.Generate(ctx, sent, append(options, einomodel.WithTemperature(0.3))...)
    if err != nil {
        return "", model.TokenUsage{}, false, external.ProviderError(err)
    }

    var reported *schema.TokenUsage
    finished := true
    if reply.ResponseMeta != nil {
        reported = reply.ResponseMeta.Usage
        finished = reply.ResponseMeta.FinishReason != "length"
    }

    text := reply.Content
    if _, after, ok := strings.Cut(text, "</think>"); ok {
        text = after
    }

    usage := RoundUsage(reported, sent, reply.Content+reply.ReasoningContent, nil)
    usage.Calls = 1
    return strings.TrimSpace(text), usage, finished, nil
}

func jsonObject(text string) []byte {
    start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
    if start < 0 || end <= start {
        return nil
    }

    return []byte(text[start : end+1])
}

func ParseChapter(text string) (string, []string) {
    var parsed struct {
        Chapter string `json:"chapter"`
        Facts []string `json:"facts"`
    }

    if raw := jsonObject(text); raw != nil && json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.Chapter) != "" {
        return strings.TrimSpace(parsed.Chapter), parsed.Facts
    }

    return plainAnswer(text, "chapter"), nil
}

func ParseStory(text string) string {
    var parsed struct {
        Story string `json:"story"`
    }

    if raw := jsonObject(text); raw != nil && json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.Story) != "" {
        return strings.TrimSpace(parsed.Story)
    }

    return plainAnswer(text, "story")
}

func plainAnswer(text, key string) string {
    text = strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "`"))
    if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "json") || strings.Contains(text, `"`+key+`"`) {
        return ""
    }

    return text
}
