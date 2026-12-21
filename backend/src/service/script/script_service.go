package scriptsvc

// Owns: script validation, visibility and the editor dry-run.
// Does not own: the sandbox (src/scripting), applying scripts to a prompt (service/chat).

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/scripting"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "net/url"
    "strings"
    "time"
    "unicode/utf8"

    "github.com/lib/pq"
)

// Tier: per-process, read-only.
var Themes = map[string]bool{
    "purple": true, "indigo": true, "sky": true, "teal": true, "green": true, "emerald": true,
    "jade": true, "orange": true, "amber": true, "red": true, "pink": true,
}

const maxEntries = 200

type ScriptService struct {
    Scripts *repository.ScriptRepository
    Transactions *repository.Transactions
}

type EntryInput struct {
    Title string `json:"title"`
    Keys []string `json:"keys"`
    Content string `json:"content"`
    AlwaysActive bool `json:"always_active"`
    Enabled *bool `json:"enabled"`
    Priority int `json:"priority"`
}

type SaveInput struct {
    Name string `json:"name"`
    Kind string `json:"kind"`
    Theme string `json:"theme"`
    Description string `json:"description"`
    ImageURL *string `json:"image_url"`
    MessageDepth int `json:"message_depth"`
    LorePlacement string `json:"lore_placement"`
    InsertDepth *int `json:"insert_depth"`
    Code string `json:"code"`
    IsPublic bool `json:"is_public"`
    Entries []EntryInput `json:"entries"`
}

func (service *ScriptService) ListMine(ctx context.Context, userID int64) ([]model.Script, error) {
    return service.Scripts.ListByOwner(ctx, userID)
}

func (service *ScriptService) ListPublic(ctx context.Context, filter repository.ScriptFilter) ([]model.Script, error) {
    if filter.Kind != "" && filter.Kind != model.ScriptLorebook && filter.Kind != model.ScriptAdvanced {
        filter.Kind = ""
    }

    return service.Scripts.ListPublic(ctx, filter)
}

func (service *ScriptService) Get(ctx context.Context, viewerID, id int64) (model.Script, error) {
    script, ok, err := service.Scripts.Find(ctx, id)
    if err != nil {
        return model.Script{}, err
    }

    if !ok || (!script.IsPublic && script.OwnerID != viewerID) {
        return model.Script{}, &apperr.AppError{Message: "script: not found", StatusCode: http.StatusNotFound}
    }

    return script, nil
}

func (service *ScriptService) Save(ctx context.Context, userID, id int64, input SaveInput) (model.Script, error) {
    if err := validate(&input); err != nil {
        return model.Script{}, err
    }

    script := model.Script{OwnerID: userID}
    if id != 0 {
        existing, ok, err := service.Scripts.Find(ctx, id)
        if err != nil {
            return model.Script{}, err
        }

        if !ok {
            return model.Script{}, &apperr.AppError{Message: "script: not found", StatusCode: http.StatusNotFound}
        }

        if existing.OwnerID != userID {
            return model.Script{}, &apperr.AppError{Message: "script: forbidden", StatusCode: http.StatusForbidden}
        }

        script = existing
    }

    script.Name, script.Kind, script.Theme = strings.TrimSpace(input.Name), input.Kind, input.Theme
    script.Description, script.ImageURL, script.MessageDepth, script.IsPublic = strings.TrimSpace(input.Description), input.ImageURL, input.MessageDepth, input.IsPublic
    script.LorePlacement, script.InsertDepth = input.LorePlacement, *input.InsertDepth
    script.Code, script.Entries = "", nil
    if input.Kind == model.ScriptAdvanced {
        script.Code = input.Code
    } else {
        for _, entry := range input.Entries {
            enabled := entry.Enabled == nil || *entry.Enabled
            script.Entries = append(script.Entries, model.ScriptEntry{
                Title: strings.TrimSpace(entry.Title), Keys: cleanKeys(entry.Keys), Content: strings.TrimSpace(entry.Content),
                AlwaysActive: entry.AlwaysActive, Enabled: enabled, Priority: entry.Priority,
            })
        }
    }

    if err := service.saveWithEntries(ctx, &script); err != nil {
        return model.Script{}, err
    }

    return script, nil
}

func (service *ScriptService) Delete(ctx context.Context, userID, id int64) error {
    deleted, err := service.Scripts.Delete(ctx, userID, id)
    if err != nil {
        return err
    }

    if !deleted {
        return &apperr.AppError{Message: "script: not found", StatusCode: http.StatusNotFound}
    }

    return nil
}

type RunInput struct {
    Code string `json:"code"`
    MessageDepth int `json:"message_depth"`
    CharName string `json:"char_name"`
    UserName string `json:"user_name"`
    Personality string `json:"personality"`
    Scenario string `json:"scenario"`
    Messages []scripting.Message `json:"messages"`
}

func (service *ScriptService) Run(runInput RunInput) (scripting.Output, error) {
    if len(runInput.Messages) > 20 {
        return scripting.Output{}, &apperr.AppError{Message: "script: at most 20 sample messages", StatusCode: http.StatusBadRequest}
    }

    for messageIndex, message := range runInput.Messages {
        if utf8.RuneCountInString(message.Text) > 4000 {
            return scripting.Output{}, &apperr.AppError{Message: "script: sample messages must be at most 4000 characters", StatusCode: http.StatusBadRequest}
        }

        if message.Role != "user" && message.Role != "char" {
            runInput.Messages[messageIndex].Role = "user"
        }
    }

    if len(runInput.Personality) > 20000 || len(runInput.Scenario) > 20000 {
        return scripting.Output{}, &apperr.AppError{Message: "script: sample personality and scenario must be at most 20000 characters", StatusCode: http.StatusBadRequest}
    }

    if runInput.MessageDepth < 1 || runInput.MessageDepth > 10 {
        runInput.MessageDepth = 3
    }

    msgs := runInput.Messages
    if len(msgs) > runInput.MessageDepth {
        msgs = msgs[len(msgs)-runInput.MessageDepth:]
    }

    return scripting.Run(runInput.Code, scripting.Input{
        CharName: orDefault(runInput.CharName, "Karakter"), UserName: orDefault(runInput.UserName, "Kamu"),
        Personality: runInput.Personality, Scenario: runInput.Scenario, Messages: msgs, MessageCount: len(runInput.Messages),
    }, 250*time.Millisecond), nil
}

func validate(input *SaveInput) error {
    if count := utf8.RuneCountInString(strings.TrimSpace(input.Name)); count == 0 || count > 100 {
        return &apperr.AppError{Message: "script: name must be 1-100 characters", StatusCode: http.StatusBadRequest}
    }

    if input.Kind != model.ScriptLorebook && input.Kind != model.ScriptAdvanced {
        return &apperr.AppError{Message: "script: kind must be lorebook or advanced", StatusCode: http.StatusBadRequest}
    }

    if input.Theme == "" {
        input.Theme = "purple"
    }

    if !Themes[input.Theme] {
        return &apperr.AppError{Message: "script: unknown theme", StatusCode: http.StatusBadRequest}
    }

    if utf8.RuneCountInString(input.Description) > 500 {
        return &apperr.AppError{Message: "script: description must be at most 500 characters", StatusCode: http.StatusBadRequest}
    }

    if input.MessageDepth == 0 {
        input.MessageDepth = 3
    }

    if input.MessageDepth < 1 || input.MessageDepth > 10 {
        return &apperr.AppError{Message: "script: message depth must be 1-10", StatusCode: http.StatusBadRequest}
    }

    if input.LorePlacement == "" {
        input.LorePlacement = model.LoreWorld
    }

    if input.LorePlacement != model.LoreWorld && input.LorePlacement != model.LoreChat {
        return &apperr.AppError{Message: "script: lore placement must be world or chat", StatusCode: http.StatusBadRequest}
    }

    if input.InsertDepth == nil {
        insertDepth := 2
        input.InsertDepth = &insertDepth
    }

    if *input.InsertDepth < 0 || *input.InsertDepth > 10 {
        return &apperr.AppError{Message: "script: insert depth must be 0-10", StatusCode: http.StatusBadRequest}
    }

    if input.ImageURL != nil {
        value := strings.TrimSpace(*input.ImageURL)
        if value == "" {
            input.ImageURL = nil
        } else if parsedURL, err := url.Parse(value); err != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") || parsedURL.Host == "" || len(value) > 2000 {
            return &apperr.AppError{Message: "script: image must be an http(s) URL", StatusCode: http.StatusBadRequest}
        } else {
            input.ImageURL = &value
        }
    }

    if input.Kind == model.ScriptAdvanced {
        if err := scripting.Validate(input.Code); err != nil {
            return &apperr.AppError{Message: "script: " + err.Error(), StatusCode: http.StatusBadRequest, Cause: err}
        }

        return nil
    }

    if len(input.Entries) > maxEntries {
        return &apperr.AppError{Message: "script: at most 200 entries", StatusCode: http.StatusBadRequest}
    }

    for _, entry := range input.Entries {
        if titleLength := utf8.RuneCountInString(strings.TrimSpace(entry.Title)); titleLength == 0 || titleLength > 120 {
            return &apperr.AppError{Message: "script: every entry needs a title of at most 120 characters", StatusCode: http.StatusBadRequest}
        }

        if strings.TrimSpace(entry.Content) == "" || utf8.RuneCountInString(entry.Content) > 8000 {
            return &apperr.AppError{Message: "script: entry content must be 1-8000 characters", StatusCode: http.StatusBadRequest}
        }

        keys := cleanKeys(entry.Keys)
        if len(keys) > 20 {
            return &apperr.AppError{Message: "script: an entry can have at most 20 keys", StatusCode: http.StatusBadRequest}
        }

        for _, key := range keys {
            if utf8.RuneCountInString(key) > 60 {
                return &apperr.AppError{Message: "script: keys must be at most 60 characters", StatusCode: http.StatusBadRequest}
            }
        }

        if !entry.AlwaysActive && len(keys) == 0 {
            return &apperr.AppError{Message: "script: an entry needs at least one key unless it is always active", StatusCode: http.StatusBadRequest}
        }

        if entry.Priority < -100 || entry.Priority > 100 {
            return &apperr.AppError{Message: "script: priority must be between -100 and 100", StatusCode: http.StatusBadRequest}
        }
    }

    return nil
}

func RedactFor(viewerID int64, list []model.Script) []model.Script {
    output := make([]model.Script, len(list))
    for scriptIndex, script := range list {
        if !script.IsPublic && script.OwnerID != viewerID {
            script.Code = ""
            entries := make([]model.ScriptEntry, len(script.Entries))
            for entryIndex, entry := range script.Entries {
                entries[entryIndex] = model.ScriptEntry{Title: entry.Title, Keys: pq.StringArray{}, Enabled: entry.Enabled}
            }

            script.Entries = entries
        }

        output[scriptIndex] = script
    }

    return output
}

func cleanKeys(keys []string) []string {
    output := make([]string, 0, len(keys))
    seen := map[string]bool{}
    for _, key := range keys {
        key = strings.TrimSpace(key)
        if key == "" || seen[strings.ToLower(key)] {
            continue
        }

        seen[strings.ToLower(key)] = true
        output = append(output, key)
    }

    return output
}

func orDefault(value, fallback string) string {
    if strings.TrimSpace(value) == "" {
        return fallback
    }

    return value
}

func (service *ScriptService) saveWithEntries(ctx context.Context, script *model.Script) error {
    entries := script.Entries
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Script.Save(ctx, script); err != nil {
            return err
        }

        if err := repositories.Script.DeleteEntries(ctx, script.ID); err != nil {
            return err
        }

        for position := range entries {
            entries[position].ID = 0
            entries[position].ScriptID = script.ID
            entries[position].Position = position
        }

        return repositories.Script.CreateEntries(ctx, entries)
    })

    if err != nil {
        return err
    }

    script.Entries, script.EntryCount = entries, len(entries)
    return nil
}
