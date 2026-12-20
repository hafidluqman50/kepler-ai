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
		func(d external.Delta) error { deltas = append(deltas, d.Text); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if full.Text != "Halo, Luqman." || len(deltas) != 3 || full.Truncated {
		t.Errorf("full=%+v deltas=%v", full, deltas)
	}
	if got["stream"] != true || got["model"] != "m" {
		t.Errorf("request body: %v", got)
	}
	if _, ok := got["reasoning_effort"]; ok {
		t.Error("reasoning off must send no reasoning field")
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

func streamServer(t *testing.T, got *map[string]any, chunks ...string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(got)
		w.Header().Set("Content-Type", "text/event-stream")
		for _, c := range chunks {
			fmt.Fprintf(w, "data: %s\n\n", c)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func collect(t *testing.T, c *external.LLMClient, p external.Params) (external.StreamResult, []external.Delta) {
	t.Helper()
	var ds []external.Delta
	res, err := c.Stream(context.Background(), []external.Message{{Role: "user", Content: "hi"}}, p,
		func(d external.Delta) error { ds = append(ds, d); return nil })
	if err != nil {
		t.Fatal(err)
	}
	return res, ds
}

func TestReasoningEffortParam(t *testing.T) {
	var got map[string]any
	srv := streamServer(t, &got, `{"choices":[{"delta":{"content":"ok"}}]}`)
	defer srv.Close()
	collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL, Model: "m"}), external.Params{Reasoning: "high"})
	if got["reasoning_effort"] != "high" {
		t.Errorf("reasoning_effort = %v", got["reasoning_effort"])
	}
	if _, ok := got["reasoning"]; ok {
		t.Error("non-OpenRouter providers must not get reasoning{}")
	}
}

func TestOpenRouterReasoningObject(t *testing.T) {
	// The base URL decides the shape; point an "openrouter.ai" URL at the test
	// server through a custom transport.
	var got map[string]any
	srv := streamServer(t, &got, `{"choices":[{"delta":{"content":"ok"}}]}`)
	defer srv.Close()
	hc := &http.Client{Transport: rewrite{to: srv.URL}}
	c := external.NewLLMClientWith(external.LLMConfig{BaseURL: "https://openrouter.ai/api/v1", Model: "m"}, hc)
	collect(t, c, external.Params{Reasoning: "low"})
	r, _ := got["reasoning"].(map[string]any)
	if r["effort"] != "low" {
		t.Errorf("reasoning = %v", got["reasoning"])
	}
	if _, ok := got["reasoning_effort"]; ok {
		t.Error("OpenRouter must not get reasoning_effort")
	}
}

type rewrite struct{ to string }

func (rw rewrite) RoundTrip(r *http.Request) (*http.Response, error) {
	u := *r.URL
	target, _ := http.NewRequest(r.Method, rw.to+u.Path, r.Body)
	target.Header = r.Header
	return http.DefaultTransport.RoundTrip(target)
}

func TestStreamReadsReasoningFieldsAndFinishReason(t *testing.T) {
	var got map[string]any
	srv := streamServer(t, &got,
		`{"choices":[{"delta":{"reasoning_content":"Hmm, "}}]}`,
		`{"choices":[{"delta":{"reasoning":"dia marah."}}]}`,
		`{"choices":[{"delta":{"content":"Halo."},"finish_reason":"length"}]}`)
	defer srv.Close()
	res, _ := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL, Model: "m"}), external.Params{})
	if res.Reasoning != "Hmm, dia marah." || res.Text != "Halo." || !res.Truncated {
		t.Errorf("got %+v", res)
	}
}

func TestStreamSplitsThinkTagsAcrossChunks(t *testing.T) {
	var got map[string]any
	parts := []string{"  <th", "ink>Pikir ", "dulu.</thi", "nk>\n\nJawab", "an."}
	var chunks []string
	for _, p := range parts {
		raw, _ := json.Marshal(p)
		chunks = append(chunks, fmt.Sprintf(`{"choices":[{"delta":{"content":%s}}]}`, raw))
	}
	srv := streamServer(t, &got, chunks...)
	defer srv.Close()
	res, ds := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL, Model: "m"}), external.Params{})
	if res.Reasoning != "Pikir dulu." || res.Text != "Jawaban." {
		t.Errorf("got %+v", res)
	}
	for _, d := range ds {
		if strings.Contains(d.Text, "<") || strings.Contains(d.Reasoning, "<") {
			t.Errorf("tag leaked: %+v", d)
		}
	}
}

func TestStreamWithoutThinkTagIsPlainText(t *testing.T) {
	var got map[string]any
	srv := streamServer(t, &got, `{"choices":[{"delta":{"content":"<b>"}}]}`, `{"choices":[{"delta":{"content":" tebal"}}]}`)
	defer srv.Close()
	res, _ := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL, Model: "m"}), external.Params{})
	if res.Text != "<b> tebal" || res.Reasoning != "" {
		t.Errorf("got %+v", res)
	}
}

func TestUnfinishedThinkBlockIsReasoning(t *testing.T) {
	var got map[string]any
	srv := streamServer(t, &got, `{"choices":[{"delta":{"content":"<think>masih mikir"}}]}`)
	defer srv.Close()
	res, _ := collect(t, external.NewLLMClient(external.LLMConfig{BaseURL: srv.URL, Model: "m"}), external.Params{})
	if res.Reasoning != "masih mikir" || res.Text != "" {
		t.Errorf("got %+v", res)
	}
}
