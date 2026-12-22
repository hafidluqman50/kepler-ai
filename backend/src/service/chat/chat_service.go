package chat

// Owns: chat lifecycle and one reply turn.
// Does not own: prompt layout (prompt_builder.go), HTTP/SSE framing (http/handlers/chat).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/scripting"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "log/slog"
    "net/http"
    "strings"
    "unicode"
    "unicode/utf8"

    "github.com/cloudwego/eino/schema"
)

const maxImages = 4

type LLMSource interface {
    Active(ctx context.Context, userID int64) (ReplyModel, error)
}

type ToolSource interface {
    Tools(ctx context.Context, userID int64) (Toolbox, error)
}

type MediaSource interface {
    PublicURL(key string) string
    Delete(ctx context.Context, objectURL string) error
}

type PromptSource interface {
    Active(ctx context.Context, userID int64) (title, content string, ok bool, err error)
}

type ChatService struct {
    Chats *repository.ChatRepository
    Characters *repository.CharacterRepository
    Personas *repository.PersonaRepository
    Scripts *repository.ScriptRepository
    LLM LLMSource
    Prompts PromptSource
    Tools ToolSource
    Media MediaSource
    Transactions *repository.Transactions
}

type SendInput struct {
    Content string
    Images []string
}

type StartInput struct {
    CharacterID string
    PersonaID *int64
    GreetingIndex int
}

func (service *ChatService) Start(ctx context.Context, userID int64, startInput StartInput) (model.Chat, error) {
    character, ok, err := service.Characters.FindWithDefinition(ctx, startInput.CharacterID)
    if err != nil {
        return model.Chat{}, err
    }

    if !ok || (!character.IsPublic && character.CreatorID != userID) {
        return model.Chat{}, &apperr.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    personaID := startInput.PersonaID
    if personaID != nil {
        if _, ok, err := service.Personas.FindOwned(ctx, userID, *personaID); err != nil || !ok {
            return model.Chat{}, &apperr.AppError{Message: "chat: persona not found", StatusCode: http.StatusBadRequest}
        }
    } else if defaultPersona, ok, err := service.Personas.FindDefault(ctx, userID); err == nil && ok {
        personaID = &defaultPersona.ID
    }

    chat := model.Chat{
        UserID: userID, CharacterID: character.ID, PersonaID: personaID, Title: character.PromptName(),
        Temperature: 0.9, MaxTokens: 600, ContextSize: 32000, TopP: 0.95, RepetitionPenalty: 1.1, Reasoning: "off",
        AuthorNoteDepth: 4, ReplyLength: "medium", AutoMemory: true,
    }

    var first *model.ChatMessage
    if len(character.Greetings) > 0 {
        index := startInput.GreetingIndex
        if index < 0 || index >= len(character.Greetings) {
            index = 0
        }

        first = greetingMessage(character.Greetings, index)
    }

    err = service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.Create(ctx, &chat); err != nil {
            return err
        }

        if first == nil {
            return nil
        }

        first.ChatID = chat.ID
        return repositories.Chat.AddMessage(ctx, first)
    })

    if err != nil {
        return model.Chat{}, fmt.Errorf("chat: create chat: %w", err)
    }

    return chat, nil
}

func (service *ChatService) List(ctx context.Context, userID int64, filter repository.ChatFilter) ([]repository.ChatSummary, error) {
    return service.Chats.Summaries(ctx, userID, filter)
}

func (service *ChatService) ChattedCharacters(ctx context.Context, userID int64, query, sort string) ([]repository.CharacterChats, error) {
    switch sort {
    case "", "latest", "most", "name":
    default:
        return nil, &apperr.AppError{Message: "chat: sort must be latest, most or name", StatusCode: http.StatusBadRequest}
    }

    return service.Chats.CharacterGroups(ctx, userID, query, sort)
}

type ChatDetail struct {
    Chat model.Chat `json:"chat"`
    Messages []model.ChatMessage `json:"messages"`
    Memory MemoryState `json:"memory"`
    Totals ChatTotals `json:"totals"`
}

func (service *ChatService) Get(ctx context.Context, userID int64, chatID string) (ChatDetail, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return ChatDetail{}, err
    }

    msgs, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        return ChatDetail{}, err
    }

    msgs = service.repairGreeting(ctx, chat, msgs)
    if len(msgs) > 0 && msgs[len(msgs)-1].ID > chat.ReadUntil {
        if err := service.Chats.MarkRead(ctx, chat.ID, msgs[len(msgs)-1].ID); err != nil {
            slog.WarnContext(ctx, "chat: mark read failed", "chat_id", chat.ID, "error", err)
        }
    }

    memory, err := service.MemoryState(ctx, chat, msgs)
    if err != nil {
        return ChatDetail{}, err
    }

    return ChatDetail{Chat: chat, Messages: msgs, Memory: memory, Totals: Totals(msgs, chat.MemoryUsage)}, nil
}

func greetingMessage(greetings []model.CharacterGreeting, index int) *model.ChatMessage {
    message := &model.ChatMessage{Role: model.RoleAssistant}
    if len(greetings) == 1 {
        message.Content = greetings[0].Content
        return message
    }

    for _, greeting := range greetings {
        message.Swipes = append(message.Swipes, model.Swipe{Content: greeting.Content})
    }

    message.Select(index)
    return message
}

func (service *ChatService) repairGreeting(ctx context.Context, chat model.Chat, messages []model.ChatMessage) []model.ChatMessage {
    if len(messages) != 1 || messages[0].Role != model.RoleAssistant || len(messages[0].Swipes) > 0 {
        return messages
    }

    character, ok, err := service.Characters.FindWithDefinition(ctx, chat.CharacterID)
    if err != nil || !ok || len(character.Greetings) < 2 {
        if err != nil {
            slog.Warn("greeting repair skipped", "chat_id", chat.ID, "error", err)
        }

        return messages
    }

    index := -1
    for greetingIndex, greeting := range character.Greetings {
        if strings.TrimSpace(greeting.Content) == strings.TrimSpace(messages[0].Content) {
            index = greetingIndex
            break
        }
    }

    if index < 0 {
        return messages
    }

    repaired := greetingMessage(character.Greetings, index)
    repaired.ID, repaired.ChatID, repaired.CreatedAt = messages[0].ID, messages[0].ChatID, messages[0].CreatedAt
    if err := service.updateMessage(ctx, repaired); err != nil {
        slog.Warn("greeting repair failed", "chat_id", chat.ID, "error", err)
        return messages
    }

    return []model.ChatMessage{*repaired}
}

type SettingsInput struct {
    PersonaID *int64 `json:"persona_id"`
    Temperature *float64 `json:"temperature"`
    MaxTokens *int `json:"max_tokens"`
    ContextSize *int `json:"context_size"`
    TopP *float64 `json:"top_p"`
    TopK *int `json:"top_k"`
    RepetitionPenalty *float64 `json:"repetition_penalty"`
    FrequencyPenalty *float64 `json:"frequency_penalty"`
    AuthorNote *string `json:"author_note"`
    AuthorNoteDepth *int `json:"author_note_depth"`
    ReplyLength *string `json:"reply_length"`
    Reasoning *string `json:"reasoning"`
    WebTools *bool `json:"web_tools"`
    AutoMemory *bool `json:"auto_memory"`
    NudgeAfterHours *int `json:"nudge_after_hours"`
}

func (service *ChatService) UpdateSettings(ctx context.Context, userID int64, chatID string, settingsInput SettingsInput) (model.Chat, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return model.Chat{}, err
    }

    if settingsInput.PersonaID != nil {
        if _, ok, err := service.Personas.FindOwned(ctx, userID, *settingsInput.PersonaID); err != nil || !ok {
            return model.Chat{}, &apperr.AppError{Message: "chat: persona not found", StatusCode: http.StatusBadRequest}
        }

        chat.PersonaID = settingsInput.PersonaID
    }

    setFloat := func(target *float64, value *float64, low, high float64, name string) error {
        if value == nil {
            return nil
        }

        if *value < low || *value > high {
            return &apperr.AppError{StatusCode: http.StatusBadRequest, Message: fmt.Sprintf("chat: %s must be between %g and %g", name, low, high)}
        }

        *target = *value
        return nil
    }

    setInt := func(target *int, value *int, low, high int, name string) error {
        if value == nil {
            return nil
        }

        if *value < low || *value > high {
            return &apperr.AppError{StatusCode: http.StatusBadRequest, Message: fmt.Sprintf("chat: %s must be between %d and %d", name, low, high)}
        }

        *target = *value
        return nil
    }

    for _, err := range []error{
        setFloat(&chat.Temperature, settingsInput.Temperature, 0, 2, "temperature"),
        setInt(&chat.MaxTokens, settingsInput.MaxTokens, 0, 8000, "max_tokens"),
        setInt(&chat.ContextSize, settingsInput.ContextSize, 2000, MaxContextSize, "context_size"),
        setFloat(&chat.TopP, settingsInput.TopP, 0, 1, "top_p"),
        setInt(&chat.TopK, settingsInput.TopK, 0, 500, "top_k"),
        setFloat(&chat.RepetitionPenalty, settingsInput.RepetitionPenalty, 1, 2, "repetition_penalty"),
        setFloat(&chat.FrequencyPenalty, settingsInput.FrequencyPenalty, 0, 2, "frequency_penalty"),
        setInt(&chat.AuthorNoteDepth, settingsInput.AuthorNoteDepth, 0, 50, "author_note_depth"),
    } {
        if err != nil {
            return model.Chat{}, err
        }
    }

    if settingsInput.AuthorNote != nil {
        chat.AuthorNote = *settingsInput.AuthorNote
    }

    if settingsInput.ReplyLength != nil {
        if _, ok := replyLengthHint[*settingsInput.ReplyLength]; !ok {
            return model.Chat{}, &apperr.AppError{Message: "chat: reply_length must be short, medium or long", StatusCode: http.StatusBadRequest}
        }

        chat.ReplyLength = *settingsInput.ReplyLength
    }

    if settingsInput.Reasoning != nil {
        switch *settingsInput.Reasoning {
        case "off", "low", "medium", "high":
            chat.Reasoning = *settingsInput.Reasoning
        default:
            return model.Chat{}, &apperr.AppError{Message: "chat: reasoning must be off, low, medium or high", StatusCode: http.StatusBadRequest}
        }
    }

    if settingsInput.WebTools != nil {
        chat.WebTools = *settingsInput.WebTools
    }

    if settingsInput.AutoMemory != nil {
        chat.AutoMemory = *settingsInput.AutoMemory
    }

    if settingsInput.NudgeAfterHours != nil {
        switch *settingsInput.NudgeAfterHours {
        case 0, 6, 24, 72:
            chat.NudgeAfterHours = *settingsInput.NudgeAfterHours
        default:
            return model.Chat{}, &apperr.AppError{Message: "chat: nudge_after_hours must be 0, 6, 24 or 72", StatusCode: http.StatusBadRequest}
        }
    }

    if err := service.Chats.Update(ctx, &chat); err != nil {
        return model.Chat{}, err
    }

    return chat, nil
}

func (service *ChatService) Preview(ctx context.Context, userID int64, chatID string) (BuiltPrompt, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return BuiltPrompt{}, err
    }

    input, err := service.promptInput(ctx, chat)
    if err != nil {
        return BuiltPrompt{}, err
    }

    if !input.ShowDefinition {
        RedactDefinition(&input)
    }

    return Build(input), nil
}

func (service *ChatService) Reply(ctx context.Context, userID int64, chatID string, sendInput SendInput, events ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    images, err := OwnImages(service.Media, userID, sendInput.Images)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if content := strings.TrimSpace(sendInput.Content); content != "" || len(images) > 0 {
        if err := service.addMessage(ctx, &model.ChatMessage{ChatID: chatID, Role: model.RoleUser, Content: content, Images: images}); err != nil {
            return model.ChatMessage{}, fmt.Errorf("save user message: %w", err)
        }
    }

    return service.generate(ctx, chat, events, modeReply)
}

func OwnImages(media MediaSource, userID int64, urls []string) (model.Images, error) {
    if len(urls) == 0 {
        return model.Images{}, nil
    }

    if len(urls) > maxImages {
        return nil, &apperr.AppError{Message: fmt.Sprintf("chat: attach at most %d images", maxImages), StatusCode: http.StatusBadRequest}
    }

    if media == nil {
        return nil, &apperr.AppError{Message: "chat: image uploads are not configured", StatusCode: http.StatusServiceUnavailable}
    }

    prefix := media.PublicURL(fmt.Sprintf("u/%d/chat/", userID))
    images := model.Images{}
    for _, imageURL := range urls {
        imageURL = strings.TrimSpace(imageURL)
        if !strings.HasPrefix(imageURL, prefix) || strings.ContainsAny(imageURL[len(prefix):], "/?#") {
            return nil, &apperr.AppError{Message: "chat: images must be your own chat uploads", StatusCode: http.StatusBadRequest}
        }

        images = append(images, imageURL)
    }

    return images, nil
}

func (service *ChatService) Regenerate(ctx context.Context, userID int64, chatID string, events ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    return service.generate(ctx, chat, events, modeRegenerate)
}

func (service *ChatService) Continue(ctx context.Context, userID int64, chatID string, events ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    return service.generate(ctx, chat, events, modeContinue)
}

func (service *ChatService) SelectSwipe(ctx context.Context, userID int64, chatID string, messageID int64, index int) (model.ChatMessage, error) {
    if _, err := service.owned(ctx, userID, chatID); err != nil {
        return model.ChatMessage{}, err
    }

    last, ok, err := service.Chats.LastMessage(ctx, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if !ok || last.ID != messageID || last.Role != model.RoleAssistant {
        return model.ChatMessage{}, &apperr.AppError{Message: "chat: only the newest reply can be swiped", StatusCode: http.StatusBadRequest}
    }

    if index < 0 || index >= len(last.Swipes) {
        return model.ChatMessage{}, &apperr.AppError{Message: "chat: swipe index out of range", StatusCode: http.StatusBadRequest}
    }

    last.Select(index)
    if err := service.updateMessage(ctx, &last); err != nil {
        return model.ChatMessage{}, err
    }

    return last, nil
}

const MaxMessageRunes = 16000

func (service *ChatService) EditMessage(ctx context.Context, userID int64, chatID string, messageID int64, content string) (model.ChatMessage, error) {
    chat, err := service.owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    message, ok, err := service.Chats.FindMessage(ctx, chat.ID, messageID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if !ok {
        return model.ChatMessage{}, &apperr.AppError{Message: "chat: message not found", StatusCode: http.StatusNotFound}
    }

    content = strings.TrimSpace(content)
    if content == "" && (message.Role != model.RoleUser || len(message.Images) == 0) {
        return model.ChatMessage{}, &apperr.AppError{Message: "chat: message is empty", StatusCode: http.StatusBadRequest}
    }

    if utf8.RuneCountInString(content) > MaxMessageRunes {
        return model.ChatMessage{}, &apperr.AppError{Message: "chat: message is too long", StatusCode: http.StatusBadRequest}
    }

    if message.Role == model.RoleAssistant {
        swipe := message.Current()
        swipe.Content = content
        message.SetCurrent(swipe)
    } else {
        message.Content = content
    }

    if err := service.updateMessage(ctx, &message); err != nil {
        return model.ChatMessage{}, err
    }

    return message, nil
}

type genMode int

const (
    modeReply genMode = iota
    modeRegenerate
    modeContinue
)

func (service *ChatService) generate(ctx context.Context, chat model.Chat, events ReplyEvents, mode genMode) (model.ChatMessage, error) {
    replyModel, err := service.LLM.Active(ctx, chat.UserID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    var last model.ChatMessage
    hasLast := false
    if mode != modeReply {
        if last, hasLast, err = service.Chats.LastMessage(ctx, chat.ID); err != nil {
            return model.ChatMessage{}, err
        }

        hasLast = hasLast && last.Role == model.RoleAssistant
    }

    rewritesNudge := mode == modeRegenerate && hasLast && last.SilenceHours > 0
    if rewritesNudge {
        chat = nudgeLimits(chat)
    }

    input, err := service.promptInput(ctx, chat)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if rewritesNudge {
        input.SilenceHours = last.SilenceHours
    }

    switch mode {
    case modeRegenerate:
        if hasLast && len(input.History) > 0 {
            input.History = input.History[:len(input.History)-1]
        }
    case modeContinue:
        if !hasLast {
            return model.ChatMessage{}, &apperr.AppError{Message: "chat: there is no reply to continue", StatusCode: http.StatusBadRequest}
        }

        input.Continue = true
    }

    tools, err := service.toolsFor(ctx, chat, mode)
    if err != nil {
        return model.ChatMessage{}, err
    }

    input.ToolsOffered = len(tools.Definitions) > 0
    built := Build(input)
    result, err := RunReply(ctx, ReplyRun{Model: replyModel, Messages: SchemaMessages(built.Messages), Options: ModelOptions(chat, replyModel), Tools: tools, Events: events})
    if err != nil {
        return model.ChatMessage{}, err
    }

    saveCtx := context.WithoutCancel(ctx)
    version := model.Swipe{Content: strings.TrimSpace(result.Text), Reasoning: strings.TrimSpace(result.Reasoning), Truncated: result.Truncated, Tools: result.Activities, Usage: result.Usage}

    switch {
    case mode == modeContinue:
        swipe := last.Current()
        swipe.Content = joinContinuation(swipe.Content, result.Text)
        if reasoning := strings.TrimSpace(result.Reasoning); reasoning != "" {
            swipe.Reasoning = strings.TrimSpace(swipe.Reasoning + "\n\n" + reasoning)
        }

        swipe.Truncated = result.Truncated
        swipe.Usage = swipe.Usage.Add(result.Usage)
        last.SetCurrent(swipe)
        if err := service.updateMessage(saveCtx, &last); err != nil {
            return model.ChatMessage{}, fmt.Errorf("save continuation: %w", err)
        }

        return last, nil
    case mode == modeRegenerate && hasLast:
        last.AddSwipe(version)
        if err := service.updateMessage(saveCtx, &last); err != nil {
            return model.ChatMessage{}, fmt.Errorf("save swipe: %w", err)
        }

        return last, nil
    }

    reply := model.ChatMessage{ChatID: chat.ID, Role: model.RoleAssistant, Content: version.Content, Reasoning: version.Reasoning, Truncated: version.Truncated, Tools: version.Tools, Usage: version.Usage}
    if err := service.addMessage(saveCtx, &reply); err != nil {
        return model.ChatMessage{}, fmt.Errorf("save reply: %w", err)
    }

    return reply, nil
}

func (service *ChatService) toolsFor(ctx context.Context, chat model.Chat, mode genMode) (Toolbox, error) {
    if !chat.WebTools || mode == modeContinue || service.Tools == nil {
        return Toolbox{}, nil
    }

    return service.Tools.Tools(ctx, chat.UserID)
}

func SchemaMessages(messages []PromptMessage) []*schema.Message {
    output := make([]*schema.Message, 0, len(messages))
    for _, message := range messages {
        converted := &schema.Message{Role: schema.RoleType(message.Role), Content: message.Content}
        if len(message.Images) > 0 {
            if message.Content != "" {
                converted.UserInputMultiContent = append(converted.UserInputMultiContent, schema.MessageInputPart{Type: schema.ChatMessagePartTypeText, Text: message.Content})
            }

            for _, imageURL := range message.Images {
                address := imageURL
                converted.UserInputMultiContent = append(converted.UserInputMultiContent, schema.MessageInputPart{Type: schema.ChatMessagePartTypeImageURL, Image: &schema.MessageInputImage{MessagePartCommon: schema.MessagePartCommon{URL: &address}}})
            }

            converted.Content = ""
        }

        output = append(output, converted)
    }

    return output
}

// Tier: per-process, read-only.
var reasoningBudget = map[string]int{"low": 1024, "medium": 2048, "high": 4096}

func ReplyTokenLimit(chat model.Chat) int {
    if chat.MaxTokens <= 0 {
        return 0
    }

    return chat.MaxTokens + reasoningBudget[chat.Reasoning]
}

func joinContinuation(previous, next string) string {
    if previous == "" {
        return strings.TrimSpace(next)
    }

    next = strings.TrimRight(next, " \t\r\n")
    if next == "" {
        return previous
    }

    first, _ := utf8.DecodeRuneInString(next)
    lastR, _ := utf8.DecodeLastRuneInString(previous)
    if unicode.IsSpace(first) || unicode.IsSpace(lastR) || unicode.IsPunct(first) {
        return previous + next
    }

    return previous + " " + next
}

func (service *ChatService) promptInput(ctx context.Context, chat model.Chat) (PromptInput, error) {
    var promptTitle, globalPrompt string
    if service.Prompts != nil {
        title, content, ok, err := service.Prompts.Active(ctx, chat.UserID)
        if err != nil {
            return PromptInput{}, fmt.Errorf("load active prompt: %w", err)
        }

        if ok {
            promptTitle, globalPrompt = title, content
        }
    }

    character, ok, err := service.Characters.FindWithDefinition(ctx, chat.CharacterID)
    if err != nil {
        return PromptInput{}, err
    }

    if !ok {
        return PromptInput{}, &apperr.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    input := PromptInput{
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
        return PromptInput{}, err
    }

    msgs, err := service.Chats.Messages(ctx, chat.ID)
    if err != nil {
        return PromptInput{}, err
    }

    for _, memory := range mem {
        if memory.Kind == model.MemoryChapter {
            input.MemoryChapters = append(input.MemoryChapters, MemoryChapter{Range: chapterRange(memory, msgs), Content: memory.Content})
            continue
        }

        input.MemoryFacts = append(input.MemoryFacts, memory.Content)
    }

    for _, message := range msgs {
        if message.ID <= chat.CompactedUntil {
            input.CoveredMessages++
            continue
        }

        input.History = append(input.History, HistoryMessage{Role: message.Role, Content: message.Content, Images: message.Images})
    }

    scripts, err := service.Scripts.ForCharacter(ctx, character.ID)
    if err != nil {
        return PromptInput{}, err
    }

    applyScripts(ctx, &input, scripts)
    return input, nil
}

func applyScripts(ctx context.Context, input *PromptInput, scripts []model.Script) {
    for _, script := range scripts {
        input.Scripts = append(input.Scripts, ScriptReport{Name: script.Name, Kind: script.Kind})
        index := len(input.Scripts)
        switch script.Kind {
        case model.ScriptLorebook:
            for _, entry := range script.Entries {
                if !entry.Enabled {
                    continue
                }

                input.Lore = append(input.Lore, LoreEntry{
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

                input.Lore = append(input.Lore, LoreEntry{
                    Title: title, Content: entry, AlwaysActive: true, Script: index,
                    Placement: script.LorePlacement, InsertDepth: script.InsertDepth,
                })
            }
        }
    }
}

func scriptInput(input PromptInput, depth int) scripting.Input {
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

func (service *ChatService) owned(ctx context.Context, userID int64, chatID string) (model.Chat, error) {
    chat, ok, err := service.Chats.FindOwned(ctx, userID, chatID)
    if err != nil {
        return model.Chat{}, err
    }

    if !ok {
        return model.Chat{}, &apperr.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    return chat, nil
}

func (service *ChatService) addMessage(ctx context.Context, message *model.ChatMessage) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.AddMessage(ctx, message); err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, message.ChatID)
    })
}

func (service *ChatService) updateMessage(ctx context.Context, message *model.ChatMessage) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.UpdateMessage(ctx, message); err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, message.ChatID)
    })
}
