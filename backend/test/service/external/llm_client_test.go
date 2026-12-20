package external_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/hafidluqman50/keplerai-backend/src/service/external"
)

func TestStreamParsesSSEAndSendsParams(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("unexpected request %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "text/event-stream")
		for _, part := range []string{"Halo", ", ", "Luqman."} {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", part)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	c := external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL + "/v1/", APIKey: "k", Model: "m"})
	var deltas []string
	full, err := c.Stream(context.Background(), []external.Message{{Role: "user", Content: "hi"}},
		external.Params{Temperature: 0.9, MaxTokens: 600, TopP: 0.95, RepetitionPenalty: 1},
		func(d string) error { deltas = append(deltas, d); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if full != "Halo, Luqman." || len(deltas) != 3 {
		t.Errorf("full=%q deltas=%v", full, deltas)
	}
	if got["stream"] != true || got["model"] != "m" {
		t.Errorf("request body: %v", got)
	}
	if _, ok := got["repetition_penalty"]; ok {
		t.Error("repetition_penalty of 1 (neutral) must be omitted")
	}
	if !strings.Contains(fmt.Sprint(got["messages"]), "hi") {
		t.Error("messages not sent")
	}
}

func TestNoKeyMeansNoAuthorizationHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h := r.Header.Get("Authorization"); h != "" {
			t.Errorf("Authorization sent without a key: %q", h)
		}
		fmt.Fprint(w, `{"data":[{"id":"llama3"},{"id":"qwen"}]}`)
	}))
	defer srv.Close()
	ids, err := external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL}).ListModels(context.Background())
	if err != nil || strings.Join(ids, ",") != "llama3,qwen" {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
}

func TestUpstreamErrorUsesProviderMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		fmt.Fprint(w, `{"error":{"message":"Invalid API key"}}`)
	}))
	defer srv.Close()
	_, err := external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL, APIKey: "bad", Model: "m"}).
		Complete(context.Background(), nil, external.Params{})
	var up *external.UpstreamError
	if !errors.As(err, &up) || up.Status != 401 || up.Detail != "Invalid API key" {
		t.Fatalf("got %v", err)
	}
}

func TestSafeClientBlocksLoopback(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		fmt.Fprint(w, `{"data":[]}`)
	}))
	defer srv.Close()
	c := external.NewLLMClientWith(external.LLMConfig{BaseURL: srv.URL}, external.SafeHTTPClient(false, 5*time.Second))
	if _, err := c.ListModels(context.Background()); !errors.Is(err, external.ErrBlockedAddress) {
		t.Fatalf("want ErrBlockedAddress, got %v", err)
	}
	if hits != 0 {
		t.Fatal("blocked request reached the server")
	}
	allowed := external.NewLLMClientWith(external.LLMConfig{BaseURL: srv.URL}, external.SafeHTTPClient(true, 5*time.Second))
	if _, err := allowed.ListModels(context.Background()); err != nil || hits != 1 {
		t.Fatalf("development mode must allow loopback: %v", err)
	}
}

func TestIsPublicAddr(t *testing.T) {
	for addr, want := range map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.16.0.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "::1": false, "fd00::1": false,
		"::ffff:127.0.0.1": false, "0.0.0.0": false,
	} {
		if got := external.IsPublicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("%s: got %v want %v", addr, got, want)
		}
	}
}
