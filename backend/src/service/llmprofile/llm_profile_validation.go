package llmprofilesvc

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "net/url"
    "strings"
)

func normalizeURL(allowPrivate bool, raw string) (string, error) {
    raw = strings.TrimSpace(raw)
    raw = strings.TrimRight(raw, "/")
    raw = strings.TrimSuffix(raw, "/chat/completions")
    parsedURL, err := url.Parse(raw)
    if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") {
        return "", &apperr.AppError{Message: "llm_profile: base URL must look like https://api.example.com/v1", StatusCode: http.StatusBadRequest}
    }

    if parsedURL.Scheme == "http" && !allowPrivate {
        return "", &apperr.AppError{Message: "llm_profile: base URL must use https", StatusCode: http.StatusBadRequest}
    }

    if parsedURL.User != nil {
        return "", &apperr.AppError{Message: "llm_profile: put the key in the API key field, not in the URL", StatusCode: http.StatusBadRequest}
    }

    if len(raw) > 500 {
        return "", &apperr.AppError{Message: "llm_profile: base URL is too long", StatusCode: http.StatusBadRequest}
    }

    parsedURL.RawQuery, parsedURL.Fragment = "", ""
    return parsedURL.String(), nil
}
