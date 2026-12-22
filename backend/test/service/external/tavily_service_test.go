package external_test

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/http/httptest"
    "testing"
)

func tavilyServer(t *testing.T, got *map[string]any, status int, body string) *external.TavilyService {
    t.Helper()
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        if request.Header.Get("Authorization") != "Bearer tvly-test" {
            t.Errorf("expected the bearer key, got %q", request.Header.Get("Authorization"))
        }

        decoded := map[string]any{"path": request.URL.Path}
        _ = json.NewDecoder(request.Body).Decode(&decoded)
        decoded["path"] = request.URL.Path
        *got = decoded
        responseWriter.WriteHeader(status)
        fmt.Fprint(responseWriter, body)
    }))
    t.Cleanup(server.Close)
    return external.NewTavilyServiceWith("tvly-test", server.URL, server.Client())
}

func TestTavilyService_Search(t *testing.T) {
    var got map[string]any
    client := tavilyServer(t, &got, 200, `{"query":"BBCA","results":[{"title":"BBCA","url":"https://idx.co.id/bbca","content":"Closed at 9,875","published_date":"2026-12-20"}]}`)
    results, err := client.Search(context.Background(), external.TavilySearch{Query: "BBCA", Topic: "finance", TimeRange: "month"})
    if err != nil || len(results.Results) != 1 || results.Results[0].URL != "https://idx.co.id/bbca" {
        t.Fatalf("expected one result, got %+v (%v)", results, err)
    }

    if got["path"] != "/search" || got["search_depth"] != "basic" || got["max_results"] != float64(5) || got["topic"] != "finance" || got["time_range"] != "month" {
        t.Fatalf("expected a basic finance search for 5 results, got %v", got)
    }
}

func TestTavilyService_Extract(t *testing.T) {
    var got map[string]any
    client := tavilyServer(t, &got, 200, `{"results":[{"url":"https://idx.co.id/bbca","raw_content":"# BBCA\nClosed at 9,875"}],"failed_results":[]}`)
    page, err := client.Extract(context.Background(), "https://idx.co.id/bbca")
    if err != nil || page.RawContent != "# BBCA\nClosed at 9,875" {
        t.Fatalf("expected the page text, got %+v (%v)", page, err)
    }

    urls, _ := got["urls"].([]any)
    if got["path"] != "/extract" || len(urls) != 1 || urls[0] != "https://idx.co.id/bbca" {
        t.Fatalf("expected one URL sent to /extract, got %v", got)
    }
}

func TestTavilyService_ExtractReportsFailedPage(t *testing.T) {
    var got map[string]any
    client := tavilyServer(t, &got, 200, `{"results":[],"failed_results":[{"url":"https://x.example","error":"blocked by robots"}]}`)
    _, err := client.Extract(context.Background(), "https://x.example")
    var tavilyError *external.TavilyError
    if !errors.As(err, &tavilyError) || tavilyError.Detail != "blocked by robots" {
        t.Fatalf("expected the failed page reason, got %v", err)
    }
}

func TestTavilyService_ReportsQuotaError(t *testing.T) {
    var got map[string]any
    client := tavilyServer(t, &got, 432, `{"detail":{"error":"usage limit exceeded"}}`)
    _, err := client.Search(context.Background(), external.TavilySearch{Query: "x"})
    if err == nil || err.Error() != "tavily: the plan's usage limit is reached" {
        t.Fatalf("expected the quota message, got %v", err)
    }
}
