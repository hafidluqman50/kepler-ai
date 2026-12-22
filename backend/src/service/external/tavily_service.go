package external

// Owns: Tavily search and page extraction, its request format and its errors.
// Does not own: whose key is used (service/websearch), what the model may ask for (service/agent/tools_service.go).

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

const tavilyBaseURL = "https://api.tavily.com"

type TavilyService struct {
    apiKey string
    baseURL string
    httpClient *http.Client
}

func NewTavilyService(apiKey string) *TavilyService {
    return NewTavilyServiceWith(apiKey, tavilyBaseURL, &http.Client{Timeout: 15 * time.Second})
}

func NewTavilyServiceWith(apiKey, baseURL string, httpClient *http.Client) *TavilyService {
    return &TavilyService{apiKey: apiKey, baseURL: strings.TrimRight(baseURL, "/"), httpClient: httpClient}
}

type TavilySearch struct {
    Query string `json:"query"`
    Topic string `json:"topic,omitempty"`
    TimeRange string `json:"time_range,omitempty"`
    SearchDepth string `json:"search_depth"`
    MaxResults int `json:"max_results"`
}

type TavilyResult struct {
    Title string `json:"title"`
    URL string `json:"url"`
    Content string `json:"content"`
    PublishedDate string `json:"published_date"`
}

type TavilyResults struct {
    Query string `json:"query"`
    Results []TavilyResult `json:"results"`
}

type TavilyPage struct {
    URL string `json:"url"`
    RawContent string `json:"raw_content"`
}

type TavilyError struct {
    Status int
    Detail string
}

func (tavilyError *TavilyError) Error() string {
    switch tavilyError.Status {
    case http.StatusUnauthorized:
        return "tavily: the API key is invalid"
    case http.StatusTooManyRequests:
        return "tavily: rate limited, try again shortly"
    case 432, 433:
        return "tavily: the plan's usage limit is reached"
    }

    if tavilyError.Detail != "" {
        return fmt.Sprintf("tavily: %s (status %d)", tavilyError.Detail, tavilyError.Status)
    }

    return fmt.Sprintf("tavily: request failed (status %d)", tavilyError.Status)
}

func (service *TavilyService) Search(ctx context.Context, search TavilySearch) (TavilyResults, error) {
    if search.SearchDepth == "" {
        search.SearchDepth = "basic"
    }

    if search.MaxResults <= 0 {
        search.MaxResults = 5
    }

    var results TavilyResults
    err := service.post(ctx, "/search", search, &results)
    return results, err
}

func (service *TavilyService) Extract(ctx context.Context, pageURL string) (TavilyPage, error) {
    var payload struct {
        Results []TavilyPage `json:"results"`
        FailedResults []struct {
            URL string `json:"url"`
            Error string `json:"error"`
        } `json:"failed_results"`
    }

    body := map[string]any{"urls": []string{pageURL}, "extract_depth": "basic", "format": "markdown"}
    if err := service.post(ctx, "/extract", body, &payload); err != nil {
        return TavilyPage{}, err
    }

    if len(payload.Results) > 0 {
        return payload.Results[0], nil
    }

    detail := "the page could not be read"
    if len(payload.FailedResults) > 0 && payload.FailedResults[0].Error != "" {
        detail = payload.FailedResults[0].Error
    }

    return TavilyPage{}, &TavilyError{Status: http.StatusUnprocessableEntity, Detail: detail}
}

// path: endpoint path below the base URL, such as /search.
// body: request body, encoded as JSON.
// target: where the decoded response goes.
func (service *TavilyService) post(ctx context.Context, path string, body any, target any) error {
    raw, err := json.Marshal(body)
    if err != nil {
        return fmt.Errorf("tavily: encode request: %w", err)
    }

    request, err := http.NewRequestWithContext(ctx, http.MethodPost, service.baseURL+path, bytes.NewReader(raw))
    if err != nil {
        return err
    }

    request.Header.Set("Content-Type", "application/json")
    request.Header.Set("Authorization", "Bearer "+service.apiKey)
    response, err := service.httpClient.Do(request)
    if err != nil {
        return fmt.Errorf("tavily: request: %w", err)
    }

    defer response.Body.Close()
    payload, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
    if err != nil {
        return fmt.Errorf("tavily: read response: %w", err)
    }

    if response.StatusCode >= 300 {
        var failure struct {
            Detail struct {
                Error string `json:"error"`
            } `json:"detail"`
        }

        _ = json.Unmarshal(payload, &failure)
        return &TavilyError{Status: response.StatusCode, Detail: failure.Detail.Error}
    }

    if err := json.Unmarshal(payload, target); err != nil {
        return fmt.Errorf("tavily: decode response: %w", err)
    }

    return nil
}
