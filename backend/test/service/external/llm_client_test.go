package external_test

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/http/httptest"
    "net/netip"
    "strings"
    "testing"
    "time"
)

func TestLLMClient_StreamParsesSSEAndSendsParams(t *testing.T) {
    var got map[string]any
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        if request.URL.Path != "/v1/chat/completions" || request.Header.Get("Authorization") != "Bearer k" {
            t.Errorf("unexpected request %s %s", request.URL.Path, request.Header.Get("Authorization"))
        }

        _ = json.NewDecoder(request.Body).Decode(&got)
        responseWriter.Header().Set("Content-Type", "text/event-stream")
        for _, part := range []string{"Halo", ", ", "Luqman."} {
            fmt.Fprintf(responseWriter, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", part)
        }

        fmt.Fprint(responseWriter, "data: [DONE]\n\n")
    }))
    defer server.Close()

    llmClient := external.NewLLMClient(external.LLMConfig{BaseURL: server.URL + "/v1/", APIKey: "k", Model: "m"})
    var deltas []string
    full, err := llmClient.Stream(context.Background(), []external.Message{{Role: "user", Content: "hi"}},
        external.Params{Temperature: 0.9, MaxTokens: 600, TopP: 0.95, RepetitionPenalty: 1},
        func(delta external.Delta) error { deltas = append(deltas, delta.Text); return nil })
    if err != nil {
        t.Fatal(err)
    }

    if full.Text != "Halo, Luqman." || len(deltas) != 3 || full.Truncated {
        t.Errorf("expected the streamed text in order, got %+v (%v)", full, deltas)
    }

    if got["stream"] != true || got["model"] != "m" {
        t.Errorf("expected model and params in the request, got %v", got)
    }

    if _, ok := got["reasoning_effort"]; ok {
        t.Error("expected no reasoning field when off, got one")
    }

    if _, ok := got["repetition_penalty"]; ok {
        t.Error("expected a neutral repetition_penalty omitted, got it sent")
    }

    if !strings.Contains(fmt.Sprint(got["messages"]), "hi") {
        t.Error("expected messages in the request, got none")
    }
}

func TestLLMClient_SendsNoAuthorizationWithoutKey(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        if authorization := request.Header.Get("Authorization"); authorization != "" {
            t.Errorf("expected no Authorization without a key, got %q", authorization)
        }

        fmt.Fprint(responseWriter, `{"data":[{"id":"llama3"},{"id":"qwen"}]}`)
    }))
    defer server.Close()
    ids, err := external.NewLLMClient(external.LLMConfig{BaseURL: server.URL}).ListModels(context.Background())
    if err != nil || strings.Join(ids, ",") != "llama3,qwen" {
        t.Fatalf("expected model ids, got %v (%v)", ids, err)
    }
}

func TestLLMClient_UpstreamErrorUsesProviderMessage(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        responseWriter.WriteHeader(401)
        fmt.Fprint(responseWriter, `{"error":{"message":"Invalid API key"}}`)
    }))
    defer server.Close()
    _, err := external.NewLLMClient(external.LLMConfig{BaseURL: server.URL, APIKey: "bad", Model: "m"}).
        Complete(context.Background(), nil, external.Params{})
    var upstreamError *external.UpstreamError
    if !errors.As(err, &upstreamError) || upstreamError.Status != 401 || upstreamError.Detail != "Invalid API key" {
        t.Fatalf("expected an UpstreamError with the provider message, got %v", err)
    }
}

func TestSafeHTTPClient_BlocksLoopback(t *testing.T) {
    hits := 0
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        hits++
        fmt.Fprint(responseWriter, `{"data":[]}`)
    }))
    defer server.Close()
    llmClient := external.NewLLMClientWith(external.LLMConfig{BaseURL: server.URL}, external.SafeHTTPClient(false, 5*time.Second))
    if _, err := llmClient.ListModels(context.Background()); !errors.Is(err, external.ErrBlockedAddress) {
        t.Fatalf("expected ErrBlockedAddress, got %v", err)
    }

    if hits != 0 {
        t.Fatal("expected the blocked request stopped, got it at the server")
    }

    allowed := external.NewLLMClientWith(external.LLMConfig{BaseURL: server.URL}, external.SafeHTTPClient(true, 5*time.Second))
    if _, err := allowed.ListModels(context.Background()); err != nil || hits != 1 {
        t.Fatalf("expected loopback allowed in development, got %v", err)
    }
}

func TestIsPublicAddr_RejectsPrivateRanges(t *testing.T) {
    for addr, want := range map[string]bool{
        "8.8.8.8": true, "2606:4700::1111": true,
        "127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.16.0.1": false,
        "169.254.169.254": false, "100.64.0.1": false, "::1": false, "fd00::1": false,
        "::ffff:127.0.0.1": false, "0.0.0.0": false,
    } {
        if got := external.IsPublicAddr(netip.MustParseAddr(addr)); got != want {
            t.Errorf("expected %s public=%v, got %v", addr, want, got)
        }
    }
}

func streamServer(t *testing.T, got *map[string]any, chunks ...string) *httptest.Server {
    t.Helper()
    return httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        _ = json.NewDecoder(request.Body).Decode(got)
        responseWriter.Header().Set("Content-Type", "text/event-stream")
        for _, chunk := range chunks {
            fmt.Fprintf(responseWriter, "data: %s\n\n", chunk)
        }

        fmt.Fprint(responseWriter, "data: [DONE]\n\n")
    }))
}

func collect(t *testing.T, llmClient *external.LLMClient, params external.Params) (external.StreamResult, []external.Delta) {
    t.Helper()
    var deltas []external.Delta
    result, err := llmClient.Stream(context.Background(), []external.Message{{Role: "user", Content: "hi"}}, params,
        func(delta external.Delta) error { deltas = append(deltas, delta); return nil })
    if err != nil {
        t.Fatal(err)
    }

    return result, deltas
}

func TestLLMClient_SendsReasoningEffort(t *testing.T) {
    var got map[string]any
    server := streamServer(t, &got, `{"choices":[{"delta":{"content":"ok"}}]}`)
    defer server.Close()
    collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: server.URL, Model: "m"}), external.Params{Reasoning: "high"})
    if got["reasoning_effort"] != "high" {
        t.Errorf("expected reasoning_effort high, got %v", got["reasoning_effort"])
    }

    if _, ok := got["reasoning"]; ok {
        t.Error("expected no reasoning object outside OpenRouter, got one")
    }
}

func TestLLMClient_SendsOpenRouterReasoningObject(t *testing.T) {
    var got map[string]any
    server := streamServer(t, &got, `{"choices":[{"delta":{"content":"ok"}}]}`)
    defer server.Close()
    client := &http.Client{Transport: rewrite{to: server.URL}}
    llmClient := external.NewLLMClientWith(external.LLMConfig{BaseURL: "https://openrouter.ai/api/v1", Model: "m"}, client)
    collect(t, llmClient, external.Params{Reasoning: "low"})
    payload, _ := got["reasoning"].(map[string]any)
    if payload["effort"] != "low" {
        t.Errorf("expected the OpenRouter reasoning object, got %v", got["reasoning"])
    }

    if _, ok := got["reasoning_effort"]; ok {
        t.Error("expected no reasoning_effort for OpenRouter, got one")
    }
}

type rewrite struct{ to string }

func (rewrite rewrite) RoundTrip(request *http.Request) (*http.Response, error) {
    address := *request.URL
    target, _ := http.NewRequest(request.Method, rewrite.to+address.Path, request.Body)
    target.Header = request.Header
    return http.DefaultTransport.RoundTrip(target)
}

func TestLLMClient_StreamReadsReasoningAndFinishReason(t *testing.T) {
    var got map[string]any
    server := streamServer(t, &got,
        `{"choices":[{"delta":{"reasoning_content":"Hmm, "}}]}`,
        `{"choices":[{"delta":{"reasoning":"dia marah."}}]}`,
        `{"choices":[{"delta":{"content":"Halo."},"finish_reason":"length"}]}`)
    defer server.Close()
    result, _ := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: server.URL, Model: "m"}), external.Params{})
    if result.Reasoning != "Hmm, dia marah." || result.Text != "Halo." || !result.Truncated {
        t.Errorf("expected the stream split into text and reasoning, got %+v", result)
    }
}

func TestLLMClient_StreamSplitsThinkTagsAcrossChunks(t *testing.T) {
    var got map[string]any
    parts := []string{"  <th", "ink>Pikir ", "dulu.</thi", "nk>\n\nJawab", "an."}
    var chunks []string
    for _, part := range parts {
        raw, _ := json.Marshal(part)
        chunks = append(chunks, fmt.Sprintf(`{"choices":[{"delta":{"content":%s}}]}`, raw))
    }

    server := streamServer(t, &got, chunks...)
    defer server.Close()
    result, deltas := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: server.URL, Model: "m"}), external.Params{})
    if result.Reasoning != "Pikir dulu." || result.Text != "Jawaban." {
        t.Errorf("expected the stream split into text and reasoning, got %+v", result)
    }

    for _, delta := range deltas {
        if strings.Contains(delta.Text, "<") || strings.Contains(delta.Reasoning, "<") {
            t.Errorf("expected think tags hidden, got %+v", delta)
        }
    }
}

func TestLLMClient_StreamWithoutThinkTagIsPlainText(t *testing.T) {
    var got map[string]any
    server := streamServer(t, &got, `{"choices":[{"delta":{"content":"<b>"}}]}`, `{"choices":[{"delta":{"content":" tebal"}}]}`)
    defer server.Close()
    result, _ := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: server.URL, Model: "m"}), external.Params{})
    if result.Text != "<b> tebal" || result.Reasoning != "" {
        t.Errorf("expected the stream split into text and reasoning, got %+v", result)
    }
}

func TestLLMClient_UnfinishedThinkBlockIsReasoning(t *testing.T) {
    var got map[string]any
    server := streamServer(t, &got, `{"choices":[{"delta":{"content":"<think>masih mikir"}}]}`)
    defer server.Close()
    result, _ := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: server.URL, Model: "m"}), external.Params{})
    if result.Reasoning != "masih mikir" || result.Text != "" {
        t.Errorf("expected the stream split into text and reasoning, got %+v", result)
    }
}
