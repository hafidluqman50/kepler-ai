package external_test

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/cloudwego/eino/schema"
)

func TestLLMService_SendsNoAuthorizationWithoutKey(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        if authorization := request.Header.Get("Authorization"); authorization != "" {
            t.Errorf("expected no Authorization without a key, got %q", authorization)
        }

        fmt.Fprint(responseWriter, `{"data":[{"id":"llama3"},{"id":"qwen"}]}`)
    }))
    defer server.Close()
    ids, err := (&external.LLMService{AllowPrivate: true}).ListModels(context.Background(), external.LLMConnection{BaseURL: server.URL})
    if err != nil || strings.Join(ids, ",") != "llama3,qwen" {
        t.Fatalf("expected model ids, got %v (%v)", ids, err)
    }
}

func TestLLMService_UpstreamErrorUsesProviderMessage(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        responseWriter.WriteHeader(401)
        fmt.Fprint(responseWriter, `{"error":{"message":"Invalid API key"}}`)
    }))
    defer server.Close()
    replyModel, err := (&external.LLMService{AllowPrivate: true}).ReplyModel(context.Background(), external.LLMConnection{BaseURL: server.URL, APIKey: "bad", Model: "m"})
    if err != nil {
        t.Fatalf("expected a model, got %v", err)
    }

    _, err = replyModel.Model.Generate(context.Background(), []*schema.Message{schema.UserMessage("hi")})
    err = external.ProviderError(err)
    var upstreamError *external.UpstreamError
    if !errors.As(err, &upstreamError) || upstreamError.Status != 401 || upstreamError.Detail != "Invalid API key" {
        t.Fatalf("expected an UpstreamError with the provider message, got %v", err)
    }
}

func TestLLMService_RefusesPrivateAddresses(t *testing.T) {
    hits := 0
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        hits++
        fmt.Fprint(responseWriter, `{"data":[]}`)
    }))
    defer server.Close()
    connection := external.LLMConnection{BaseURL: server.URL}
    if _, err := (&external.LLMService{}).ListModels(context.Background(), connection); !errors.Is(err, config.ErrBlockedAddress) {
        t.Fatalf("expected ErrBlockedAddress, got %v", err)
    }

    if hits != 0 {
        t.Fatal("expected the blocked request stopped, got it at the server")
    }

    if _, err := (&external.LLMService{AllowPrivate: true}).ListModels(context.Background(), connection); err != nil || hits != 1 {
        t.Fatalf("expected loopback allowed in development, got %v", err)
    }
}

type recordingTransport struct{ headers []http.Header }

func (transport *recordingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
    transport.headers = append(transport.headers, request.Header)
    return httptest.NewRecorder().Result(), nil
}

func TestWithSessionID_OnlyCommandCodeSeesTheSession(t *testing.T) {
    for address, want := range map[string]string{
        "https://api.commandcode.ai/provider/v1/chat/completions": "chat-1",
        "https://API.CommandCode.ai:443/provider/v1/chat/completions": "chat-1",
        "https://commandcode.ai/v1": "chat-1",
        "https://openrouter.ai/api/v1/chat/completions": "",
        "https://notcommandcode.ai/v1": "",
        "https://commandcode.ai.example.com/v1": "",
    } {
        next := &recordingTransport{}
        request := httptest.NewRequest(http.MethodPost, address, nil)
        _, _ = external.WithSessionID(next, "chat-1").RoundTrip(request)
        if got := next.headers[0].Get("CommandCode-Session-Id"); got != want {
            t.Errorf("%s: expected %q, got %q", address, want, got)
        }

        if request.Header.Get("CommandCode-Session-Id") != "" {
            t.Errorf("%s: expected the caller's request untouched", address)
        }
    }
}

func TestWithSessionID_WithoutAChatUsesOneRandomValue(t *testing.T) {
    next := &recordingTransport{}
    transport := external.WithSessionID(next, "")
    for range 2 {
        _, _ = transport.RoundTrip(httptest.NewRequest(http.MethodPost, "https://api.commandcode.ai/provider/v1/chat/completions", nil))
    }

    first := next.headers[0].Get("CommandCode-Session-Id")
    if first == "" || len(first) > 256 || first != next.headers[1].Get("CommandCode-Session-Id") {
        t.Fatalf("expected one stable value, got %q", first)
    }
}

func TestLLMService_KnowsTheWordForNoThinking(t *testing.T) {
    service := &external.LLMService{}
    for _, expected := range []struct{ baseURL, modelName, word string }{
        {"https://api.commandcode.ai/provider/v1", "deepseek/deepseek-v4.1-flash", "off"},
        {"https://api.commandcode.ai/provider/v1", "deepseek/deepseek-v4-flash-fast", ""},
        {"https://api.commandcode.ai/provider/v1", "google/gemini-3.8-flash", ""},
        {"https://api.deepseek.com", "deepseek-flash", "none"},
        {"https://openrouter.ai/api/v1", "deepseek/deepseek-v4.1-flash", "none"},
        {"https://commandcode.ai.example.com/v1", "deepseek-flash", "none"},
    } {
        replyModel, err := service.ReplyModel(context.Background(), external.LLMConnection{BaseURL: expected.baseURL, APIKey: "k", Model: expected.modelName})
        if err != nil || replyModel.ThinkingOff != expected.word || (len(replyModel.WithoutThinking()) == 0) != (expected.word == "") {
            t.Fatalf("expected %q for %s at %s, got %q (%v)", expected.word, expected.modelName, expected.baseURL, replyModel.ThinkingOff, err)
        }
    }
}
