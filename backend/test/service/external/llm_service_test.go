package external_test

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/http/httptest"
    "net/netip"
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

func TestSafeHTTPClient_BlocksLoopback(t *testing.T) {
    hits := 0
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        hits++
        fmt.Fprint(responseWriter, `{"data":[]}`)
    }))
    defer server.Close()
    connection := external.LLMConnection{BaseURL: server.URL}
    if _, err := (&external.LLMService{}).ListModels(context.Background(), connection); !errors.Is(err, external.ErrBlockedAddress) {
        t.Fatalf("expected ErrBlockedAddress, got %v", err)
    }

    if hits != 0 {
        t.Fatal("expected the blocked request stopped, got it at the server")
    }

    if _, err := (&external.LLMService{AllowPrivate: true}).ListModels(context.Background(), connection); err != nil || hits != 1 {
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
