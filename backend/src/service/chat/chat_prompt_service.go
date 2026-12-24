package chat

// Owns: loading everything one prompt needs, and running the character's scripts on it.
// Does not own: the layout of the prompt (service/agent/prompt_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/scripting"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "log/slog"
    "net/http"
)

type PromptSource interface {
    Active(ctx context.Context, userID int64) (title, content string, ok bool, err error)
}

type ChatPromptService struct {
    Chats *repository.ChatRepository
    Characters *repository.CharacterRepository
    Personas *repository.PersonaRepository
    Scripts *repository.ScriptRepository
    Prompts PromptSource
}

func (service *ChatPromptService) Load(ctx context.Context, chat model.Chat) (agent.PromptInput, error) {
    var promptTitle, globalPrompt string
    if service.Prompts != nil {
        title, content, ok, err := service.Prompts.Active(ctx, chat.UserID)
        if err != nil {
            return agent.PromptInput{}, fmt.Errorf("load active prompt: %w", err)
        }

        if ok {
            promptTitle, globalPrompt = title, content
        }
    }

    character, ok, err := service.Characters.FindWithDefinition(ctx, chat.CharacterID)
    if err != nil {
        return agent.PromptInput{}, err
    }

    if !ok {
        return agent.PromptInput{}, &core.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    input := agent.PromptInput{
        GlobalPrompt: globalPrompt, PromptTitle: promptTitle, CharName: character.PromptName(), Personality: character.Personality,
        Scenario: character.Scenario, ExampleDialogue: character.ExampleDialogue,
        MemorySummary: chat.MemorySummary, AuthorNote: chat.AuthorNote, AuthorNoteDepth: chat.AuthorNoteDepth,
        ReplyLength: chat.ReplyLength, ContextTokens: chat.ContextSize, MaxReplyTokens: ReplyTokenLimit(chat),
        ShowDefinition: character.DefinitionVisible || character.CreatorID == chat.UserID,
    }

    if chat.PersonaID != nil {
        if persona, ok, err := service.Personas.FindOwned(ctx, chat.UserID, *chat.PersonaID); err == nil && ok {
            input.UserName, input.PersonaText = persona.Name, persona.Description
        }
    }

    mem, err := service.Chats.Memories(ctx, chat.ID)
    if err != nil {
        return agent.PromptInput{}, err
    }

    msgs, err := service.Chats.Messages(ctx, chat.ID)
    if err != nil {
        return agent.PromptInput{}, err
    }

    for _, memory := range mem {
        if memory.Kind == model.MemoryChapter {
            input.MemoryChapters = append(input.MemoryChapters, agent.MemoryChapter{Range: chapterRange(memory, msgs), Content: memory.Content})
            continue
        }

        input.MemoryFacts = append(input.MemoryFacts, memory.Content)
    }

    for _, message := range msgs {
        if message.ID <= chat.CompactedUntil {
            input.CoveredMessages++
            continue
        }

        entry := agent.HistoryMessage{Role: message.Role, Content: message.Content, Images: message.Images}
        if chat.SceneStatus && chat.OffScreen {
            entry.Scene = message.Scene
        }

        input.History = append(input.History, entry)
    }

    scripts, err := service.Scripts.ForCharacter(ctx, character.ID)
    if err != nil {
        return agent.PromptInput{}, err
    }

    applyScripts(ctx, &input, scripts)
    return input, nil
}

func applyScripts(ctx context.Context, input *agent.PromptInput, scripts []model.Script) {
    for _, script := range scripts {
        input.Scripts = append(input.Scripts, agent.ScriptReport{Name: script.Name, Kind: script.Kind})
        index := len(input.Scripts)
        switch script.Kind {
        case model.ScriptLorebook:
            for _, entry := range script.Entries {
                if !entry.Enabled {
                    continue
                }

                input.Lore = append(input.Lore, agent.LoreEntry{
                    Title: entry.Title, Keys: entry.Keys, Content: entry.Content, AlwaysActive: entry.AlwaysActive,
                    Priority: entry.Priority, Depth: script.MessageDepth, Script: index,
                    Placement: script.LorePlacement, InsertDepth: script.InsertDepth,
                })
            }
        case model.ScriptAdvanced:
            output := scripting.Run(script.Code, scriptInput(*input, script.MessageDepth), 0)
            report := &input.Scripts[index-1]
            report.Logs, report.DurationMS, report.Error = output.Logs, output.DurationMS, output.Error
            if output.Error != "" {
                slog.WarnContext(ctx, "chat: script failed", "script_id", script.ID, "error", output.Error)
                continue
            }

            input.Personality, input.Scenario = output.Personality, output.Scenario
            for entryIndex, entry := range output.WorldInfo {
                title := script.Name
                if len(output.WorldInfo) > 1 {
                    title = fmt.Sprintf("%s #%d", script.Name, entryIndex+1)
                }

                input.Lore = append(input.Lore, agent.LoreEntry{
                    Title: title, Content: entry, AlwaysActive: true, Script: index,
                    Placement: script.LorePlacement, InsertDepth: script.InsertDepth,
                })
            }
        }
    }
}

func scriptInput(input agent.PromptInput, depth int) scripting.Input {
    start := len(input.History) - depth
    if start < 0 {
        start = 0
    }

    msgs := make([]scripting.Message, 0, len(input.History)-start)
    for _, message := range input.History[start:] {
        role := "user"
        if message.Role == model.RoleAssistant {
            role = "char"
        }

        msgs = append(msgs, scripting.Message{Role: role, Text: message.Content})
    }

    user := input.UserName
    if user == "" {
        user = "You"
    }

    return scripting.Input{
        CharName: input.CharName, UserName: user, Personality: input.Personality, Scenario: input.Scenario,
        Messages: msgs, MessageCount: len(input.History),
    }
}
