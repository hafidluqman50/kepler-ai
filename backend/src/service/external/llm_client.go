// Package external holds clients for services outside this process.
package external

// Owns: talking to an OpenAI-compatible /chat/completions endpoint (DeepSeek,
// OpenRouter, Command Code, a self-hosted vLLM, ...), streamed or not.
// Does not own: building the prompt (service/chat/prompt_builder.go).

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// LLMConfig comes from the user's active LLM profile (see service/llmprofile).
type LLMConfig struct {
	BaseURL string // e.g. https://api.deepseek.com/v1 ; "/chat/completions" is appended
	APIKey  string // empty for endpoints that need no key (a local server)
	Model   string
}

type LLMClient struct {
	cfg  LLMConfig
	http *http.Client
}

// NewLLMClient uses a plain HTTP client. Requests to user-supplied URLs must
// go through NewLLMClientWith(cfg, SafeHTTPClient(...)) instead.
func NewLLMClient(cfg LLMConfig) *LLMClient {
	return NewLLMClientWith(cfg, &http.Client{Timeout: 5 * time.Minute})
}

func NewLLMClientWith(cfg LLMConfig, hc *http.Client) *LLMClient {
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	return &LLMClient{cfg: cfg, http: hc}
}

// UpstreamError is a non-2xx answer from the provider. Its text is safe to
// show to the user who owns the key (it is their own provider talking).
type UpstreamError struct {
	Status int
	Detail string
}

func (e *UpstreamError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("provider answered %d", e.Status)
	}
	return fmt.Sprintf("provider answered %d: %s", e.Status, e.Detail)
}

func upstreamError(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	detail := strings.TrimSpace(string(raw))
	var j struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &j) == nil {
		if j.Error.Message != "" {
			detail = j.Error.Message
		} else if j.Message != "" {
			detail = j.Message
		}
	}
	if strings.HasPrefix(detail, "<") {
		detail = "" // an HTML error page says nothing useful in a toast
	}
	if r := []rune(detail); len(r) > 300 {
		detail = string(r[:300]) + "…"
	}
	return &UpstreamError{Status: resp.StatusCode, Detail: detail}
}

func (c *LLMClient) authorize(req *http.Request) {
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Params are the generation settings a chat stores. Zero values for the
// non-standard ones (TopK, RepetitionPenalty) are left out of the request,
// because providers that do not know them may reject the field.
type Params struct {
	Temperature       float64
	MaxTokens         int
	TopP              float64
	TopK              int
	RepetitionPenalty float64
	FrequencyPenalty  float64
	// Reasoning is the thinking effort: "" or "off" sends nothing; "low",
	// "medium" or "high" ask a reasoning model to think first.
	Reasoning string
}

// Delta is one streamed chunk: answer text, thinking text, or both.
type Delta struct {
	Text      string
	Reasoning string
}

// StreamResult is the whole streamed reply.
type StreamResult struct {
	Text      string
	Reasoning string
	// Truncated: the provider stopped at max_tokens (finish_reason "length").
	Truncated bool
}

type openRouterReasoning struct {
	Effort string `json:"effort"`
}

type completionRequest struct {
	Model             string    `json:"model"`
	Messages          []Message `json:"messages"`
	Temperature       float64   `json:"temperature"`
	MaxTokens         int       `json:"max_tokens,omitempty"`
	TopP              float64   `json:"top_p,omitempty"`
	TopK              int       `json:"top_k,omitempty"`
	RepetitionPenalty float64   `json:"repetition_penalty,omitempty"`
	FrequencyPenalty  float64   `json:"frequency_penalty,omitempty"`
	// OpenRouter takes reasoning: {effort}; other OpenAI-compatible APIs
	// (OpenAI, DeepSeek, Groq, xAI, vLLM) take reasoning_effort.
	ReasoningEffort string               `json:"reasoning_effort,omitempty"`
	Reasoning       *openRouterReasoning `json:"reasoning,omitempty"`
	Stream          bool                 `json:"stream"`
}

func (c *LLMClient) isOpenRouter() bool {
	return strings.Contains(strings.ToLower(c.cfg.BaseURL), "openrouter.ai")
}

func (c *LLMClient) newRequest(ctx context.Context, msgs []Message, p Params, stream bool) (*http.Request, error) {
	body := completionRequest{
		Model: c.cfg.Model, Messages: msgs, Stream: stream,
		Temperature: p.Temperature, MaxTokens: p.MaxTokens, TopP: p.TopP,
		TopK: p.TopK, FrequencyPenalty: p.FrequencyPenalty,
	}
	if p.RepetitionPenalty != 0 && p.RepetitionPenalty != 1 {
		body.RepetitionPenalty = p.RepetitionPenalty
	}
	switch p.Reasoning {
	case "low", "medium", "high":
		if c.isOpenRouter() {
			body.Reasoning = &openRouterReasoning{Effort: p.Reasoning}
		} else {
			body.ReasoningEffort = p.Reasoning
		}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.authorize(req)
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	return req, nil
}

// Stream sends the request with stream=true and calls onDelta for every chunk
// as it arrives: answer text in Delta.Text, thinking in Delta.Reasoning
// (from delta.reasoning_content, delta.reasoning, or a leading <think> block
// in the content). It returns the whole reply once the stream ends.
func (c *LLMClient) Stream(ctx context.Context, msgs []Message, p Params, onDelta func(Delta) error) (StreamResult, error) {
	var res StreamResult
	req, err := c.newRequest(ctx, msgs, p, true)
	if err != nil {
		return res, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return res, fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return res, upstreamError(resp)
	}

	var text, thought strings.Builder
	split := thinkSplitter{}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
					Reasoning        string `json:"reasoning"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil || len(chunk.Choices) == 0 {
			continue
		}
		ch := chunk.Choices[0]
		if ch.FinishReason == "length" {
			res.Truncated = true
		}
		d := split.feed(ch.Delta.Content)
		d.Reasoning = ch.Delta.ReasoningContent + ch.Delta.Reasoning + d.Reasoning
		if d.Text == "" && d.Reasoning == "" {
			continue
		}
		text.WriteString(d.Text)
		thought.WriteString(d.Reasoning)
		if err := onDelta(d); err != nil {
			res.Text, res.Reasoning = text.String(), thought.String()
			return res, err
		}
	}
	if rest := split.flush(); rest.Text != "" || rest.Reasoning != "" {
		text.WriteString(rest.Text)
		thought.WriteString(rest.Reasoning)
		_ = onDelta(rest)
	}
	res.Text, res.Reasoning = text.String(), thought.String()
	if err := scanner.Err(); err != nil {
		return res, fmt.Errorf("read stream: %w", err)
	}
	return res, nil
}

// thinkSplitter moves a <think>…</think> block at the start of the content
// (DeepSeek R1 distills, Qwen3 and other local models) into Reasoning. It
// holds back text while a tag might still be arriving across chunks.
// Per-request state.
type thinkSplitter struct {
	buf   string
	state int // 0 = before any text, 1 = inside <think>, 2 = answer
}

const (
	thinkOpen  = "<think>"
	thinkClose = "</think>"
)

func (t *thinkSplitter) feed(s string) Delta {
	if t.state == 2 {
		return Delta{Text: s}
	}
	t.buf += s
	var out Delta
	for {
		switch t.state {
		case 0:
			trimmed := strings.TrimLeft(t.buf, " \t\r\n")
			if trimmed == "" || strings.HasPrefix(thinkOpen, trimmed) {
				return out // not enough to decide yet
			}
			if strings.HasPrefix(trimmed, thinkOpen) {
				t.buf, t.state = trimmed[len(thinkOpen):], 1
				continue
			}
			out.Text, t.buf, t.state = t.buf, "", 2
			return out
		case 1:
			if i := strings.Index(t.buf, thinkClose); i >= 0 {
				out.Reasoning += t.buf[:i]
				out.Text = strings.TrimLeft(t.buf[i+len(thinkClose):], " \t\r\n")
				t.buf, t.state = "", 2
				return out
			}
			// Keep a tail that could be the start of </think>.
			keep := 0
			for k := len(thinkClose) - 1; k > 0; k-- {
				if strings.HasSuffix(t.buf, thinkClose[:k]) {
					keep = k
					break
				}
			}
			out.Reasoning += t.buf[:len(t.buf)-keep]
			t.buf = t.buf[len(t.buf)-keep:]
			return out
		default:
			return out
		}
	}
}

// flush returns what is still held back when the stream ends.
func (t *thinkSplitter) flush() Delta {
	defer func() { t.buf = "" }()
	switch t.state {
	case 1:
		return Delta{Reasoning: t.buf}
	case 0:
		return Delta{Text: t.buf}
	}
	return Delta{}
}

// Complete sends one non-streamed request and returns the reply text. Used by
// the "test connection" button.
func (c *LLMClient) Complete(ctx context.Context, msgs []Message, p Params) (string, error) {
	req, err := c.newRequest(ctx, msgs, p, false)
	if err != nil {
		return "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", upstreamError(resp)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", fmt.Errorf("decode reply: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", nil
	}
	return out.Choices[0].Message.Content, nil
}

// ListModels calls GET {base}/models, which most OpenAI-compatible providers offer.
func (c *LLMClient) ListModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BaseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	c.authorize(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list models: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, upstreamError(resp)
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode models: %w", err)
	}
	ids := make([]string, 0, len(out.Data))
	for _, m := range out.Data {
		if m.ID != "" {
			ids = append(ids, m.ID)
		}
	}
	return ids, nil
}
