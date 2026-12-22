package scriptsvc

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/scripting"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "net/url"
    "strings"
    "unicode/utf8"
)

// Tier: per-process, read-only.
var Themes = map[string]bool{
    "purple": true, "indigo": true, "sky": true, "teal": true, "green": true, "emerald": true,
    "jade": true, "orange": true, "amber": true, "red": true, "pink": true,
}

const maxEntries = 200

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
