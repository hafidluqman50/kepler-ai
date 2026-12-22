package agent

// Owns: writing chapters and the merged story with the model: instructions, request text, parsing the answer.
// Does not own: when to summarize and what is stored (service/chat/chat_memory_service.go).

import (
    "context"
    "encoding/json"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "strings"

    einomodel "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino/schema"
)

const memoryTokens = 900

const CompactionPrompt = `You summarize part of a roleplay chat so the story can continue without the full messages.
Write in the same language as the messages.
Return only JSON: {"chapter": "...", "facts": ["..."]}
chapter: what happened in these messages, in past tense, in 3 to 8 sentences: events, decisions, changes in relationships, places, and anything promised or left unresolved. Use the characters' names. Add nothing that is not in the messages.
facts: up to 5 short lasting facts introduced in these messages (names, relationships, promises, injuries, items, secrets) that are not already in the existing facts. Use an empty list when there are none.`

const MergePrompt = `You merge summaries of a roleplay chat into one "story so far".
Write in the same language as the summaries.
Return only JSON: {"story": "..."}
Keep every important event, relationship, promise and unresolved thread, in order, in at most 12 sentences. Keep what the existing story so far says, including details a person added to it. Add nothing that is not in the input.`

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

    request.WriteString("\nMessages to summarize:\n")
    for _, message := range input.Messages {
        speaker := input.CharName
        if message.Role == model.RoleUser {
            speaker = input.UserName
        }

        content := strings.TrimSpace(message.Content)
        for range message.Images {
            content = strings.TrimSpace(content + " " + ImagePlaceholder)
        }

        request.WriteString(speaker + ": " + content + "\n\n")
    }

    return request.String()
}

func orNone(text string) string {
    if text = strings.TrimSpace(text); text == "" {
        return "(none)"
    }

    return text
}

func generateMemory(ctx context.Context, replyModel external.ReplyModel, instruction, request string) (string, model.TokenUsage, error) {
    sent := []*schema.Message{schema.SystemMessage(instruction), schema.UserMessage(request)}
    reply, err := replyModel.Model.Generate(ctx, sent, einomodel.WithTemperature(0.3), einomodel.WithMaxTokens(memoryTokens))
    if err != nil {
        return "", model.TokenUsage{}, external.ProviderError(err)
    }

    var reported *schema.TokenUsage
    if reply.ResponseMeta != nil {
        reported = reply.ResponseMeta.Usage
    }

    text := reply.Content
    if _, after, ok := strings.Cut(text, "</think>"); ok {
        text = after
    }

    usage := RoundUsage(reported, sent, reply.Content+reply.ReasoningContent, nil)
    usage.Calls = 1
    return strings.TrimSpace(text), usage, nil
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

    return strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "`")), nil
}

func ParseStory(text string) string {
    var parsed struct {
        Story string `json:"story"`
    }

    if raw := jsonObject(text); raw != nil && json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.Story) != "" {
        return strings.TrimSpace(parsed.Story)
    }

    return strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "`"))
}
