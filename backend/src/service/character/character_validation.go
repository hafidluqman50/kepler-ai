package charactersvc

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "regexp"
    "strings"
)

var tagPattern = regexp.MustCompile(`^[\p{L}\p{N} ]{3,21}$`)

func validate(input SaveInput) error {
    if count := len([]rune(strings.TrimSpace(input.Name))); count == 0 || count > 80 {
        return &apperr.AppError{Message: "character: name must be 1-80 characters", StatusCode: http.StatusBadRequest}
    }

    if len([]rune(strings.TrimSpace(input.ChatName))) > 80 {
        return &apperr.AppError{Message: "character: chat name must be at most 80 characters", StatusCode: http.StatusBadRequest}
    }

    if strings.TrimSpace(input.Tagline) == "" {
        return &apperr.AppError{Message: "character: bio is required", StatusCode: http.StatusBadRequest}
    }

    if strings.TrimSpace(input.Personality) == "" {
        return &apperr.AppError{Message: "character: personality is required", StatusCode: http.StatusBadRequest}
    }

    if input.ContentRating != "limited" && input.ContentRating != "limitless" {
        return &apperr.AppError{Message: "character: content_rating must be limited or limitless", StatusCode: http.StatusBadRequest}
    }

    tags := cleanList(input.Tags)
    if len(tags) > 10 {
        return &apperr.AppError{Message: "character: at most 10 tags", StatusCode: http.StatusBadRequest}
    }

    for _, tag := range tags {
        if !tagPattern.MatchString(tag) {
            return &apperr.AppError{Message: "character: tags use letters, numbers and spaces only, 3-21 characters", StatusCode: http.StatusBadRequest}
        }
    }

    if len([]rune(input.Tagline)) > 160 {
        return &apperr.AppError{Message: "character: tagline must be at most 160 characters", StatusCode: http.StatusBadRequest}
    }

    if len(input.Greetings) == 0 {
        return &apperr.AppError{Message: "character: at least one greeting is required", StatusCode: http.StatusBadRequest}
    }

    if len(input.Greetings) > 10 {
        return &apperr.AppError{Message: "character: at most 10 greetings", StatusCode: http.StatusBadRequest}
    }

    return nil
}

func cleanList(items []string) []string {
    output := make([]string, 0, len(items))
    seen := map[string]bool{}
    for _, item := range items {
        item = strings.TrimSpace(item)
        key := strings.ToLower(item)
        if item == "" || seen[key] {
            continue
        }

        seen[key] = true
        output = append(output, item)
    }

    return output
}
