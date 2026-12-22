package agent_test

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "net/http/httptest"
    "strings"
    "sync"
    "testing"

    "github.com/cloudwego/eino-ext/components/model/openai"
    "github.com/cloudwego/eino/schema"
)

type fakeProvider struct {
    mutex sync.Mutex
    requests []map[string]any
    rounds [][]string
}

func (provider *fakeProvider) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
    provider.mutex.Lock()
    var body map[string]any
    _ = json.NewDecoder(request.Body).Decode(&body)
    provider.requests = append(provider.requests, body)
    round := len(provider.requests) - 1
    chunks := provider.rounds[len(provider.rounds)-1]
    if round < len(provider.rounds) {
        chunks = provider.rounds[round]
    }

    provider.mutex.Unlock()
    responseWriter.Header().Set("Content-Type", "text/event-stream")
    for _, chunk := range chunks {
        fmt.Fprintf(responseWriter, "data: %s\n\n", chunk)
    }

    fmt.Fprint(responseWriter, "data: [DONE]\n\n")
}

func content(text string) string {
    raw, _ := json.Marshal(text)
    return fmt.Sprintf(`{"choices":[{"index":0,"delta":{"content":%s}}]}`, raw)
}

func newReplyModel(t *testing.T, provider *fakeProvider, openRouter bool) external.ReplyModel {
    t.Helper()
    server := httptest.NewServer(provider)
    t.Cleanup(server.Close)
    chatModel, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{APIKey: "k", BaseURL: server.URL + "/v1", Model: "m"})
    if err != nil {
        t.Fatalf("expected a model, got %v", err)
    }

    return external.ReplyModel{Model: chatModel, OpenRouter: openRouter}
}

func runReply(t *testing.T, replyModel external.ReplyModel, settings model.Chat, tools agent.Toolbox) (agent.ReplyResult, []agent.Delta, []model.ToolActivity) {
    t.Helper()
    var deltas []agent.Delta
    var events []model.ToolActivity
    result, err := agent.RunReply(context.Background(), agent.ReplyRun{
        Model: replyModel,
        Messages: agent.SchemaMessages([]agent.PromptMessage{{Role: "system", Content: "sys"}, {Role: "user", Content: "hi"}}),
        Options: replyModel.Options(chat.ReplyParams(settings)),
        Tools: tools,
        Events: agent.ReplyEvents{
            OnDelta: func(delta agent.Delta) error { deltas = append(deltas, delta); return nil },
            OnTool: func(activity model.ToolActivity) error { events = append(events, activity); return nil },
        },
    })
    if err != nil {
        t.Fatalf("expected a reply, got %v", err)
    }

    return result, deltas, events
}

func TestReplyGraph_StreamsTextAndSendsSettings(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("Halo"), content(", "), content("Luqman.")}}}
    result, deltas, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{Temperature: 0.9, MaxTokens: 600, TopP: 0.95, TopK: 40, RepetitionPenalty: 1.1, Reasoning: "off"}, agent.Toolbox{})
    if result.Text != "Halo, Luqman." || len(deltas) != 3 || result.Truncated {
        t.Fatalf("expected the streamed text in order, got %+v (%v)", result, deltas)
    }

    body := provider.requests[0]
    if body["stream"] != true || body["model"] != "m" || body["max_tokens"] != float64(600) || body["top_k"] != float64(40) || body["repetition_penalty"] != 1.1 {
        t.Fatalf("expected the chat settings in the request, got %v", body)
    }

    if _, ok := body["reasoning_effort"]; ok {
        t.Fatalf("expected no reasoning_effort when off, got %v", body["reasoning_effort"])
    }

    if _, ok := body["tools"]; ok {
        t.Fatalf("expected no tools without a toolbox, got %v", body["tools"])
    }
}

func TestReplyGraph_SendsReasoningEffortAndBudget(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("ok")}}}
    runReply(t, newReplyModel(t, provider, false), model.Chat{MaxTokens: 600, Reasoning: "high"}, agent.Toolbox{})
    if provider.requests[0]["reasoning_effort"] != "high" || provider.requests[0]["max_tokens"] != float64(4696) {
        t.Fatalf("expected reasoning_effort high and 4696 max_tokens, got %v", provider.requests[0])
    }
}

func TestReplyGraph_SendsOpenRouterReasoningObject(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("ok")}}}
    runReply(t, newReplyModel(t, provider, true), model.Chat{Reasoning: "low"}, agent.Toolbox{})
    payload, _ := provider.requests[0]["reasoning"].(map[string]any)
    if payload["effort"] != "low" {
        t.Fatalf("expected the OpenRouter reasoning object, got %v", provider.requests[0])
    }

    if _, ok := provider.requests[0]["reasoning_effort"]; ok {
        t.Fatal("expected no reasoning_effort for OpenRouter, got one")
    }
}

func TestReplyGraph_ReadsReasoningAndFinishReason(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{
        `{"choices":[{"index":0,"delta":{"reasoning_content":"Hmm, "}}]}`,
        `{"choices":[{"index":0,"delta":{"reasoning_content":"dia marah."}}]}`,
        `{"choices":[{"index":0,"delta":{"content":"Halo."},"finish_reason":"length"}]}`,
    }}}
    result, _, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, agent.Toolbox{})
    if result.Reasoning != "Hmm, dia marah." || result.Text != "Halo." || !result.Truncated {
        t.Fatalf("expected reasoning, text and a cut-off mark, got %+v", result)
    }
}

func TestReplyGraph_SplitsThinkTags(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("  <th"), content("ink>Pikir "), content("dulu.</thi"), content("nk>\n\nJawab"), content("an.")}}}
    result, deltas, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, agent.Toolbox{})
    if result.Reasoning != "Pikir dulu." || result.Text != "Jawaban." {
        t.Fatalf("expected the think block split from the text, got %+v", result)
    }

    for _, delta := range deltas {
        if strings.Contains(delta.Text, "<") || strings.Contains(delta.Reasoning, "<") {
            t.Fatalf("expected think tags hidden, got %+v", delta)
        }
    }
}

func TestReplyGraph_KeepsTextWithoutThinkTag(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("<b>"), content(" tebal")}}}
    result, _, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, agent.Toolbox{})
    if result.Text != "<b> tebal" || result.Reasoning != "" {
        t.Fatalf("expected plain text kept, got %+v", result)
    }
}

func toolCallChunks(id, name, arguments string) []string {
    half := len(arguments) / 2
    first, _ := json.Marshal(arguments[:half])
    second, _ := json.Marshal(arguments[half:])
    return []string{
        content("Bentar, aku cek dulu."),
        fmt.Sprintf(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":%q,"type":"function","function":{"name":%q,"arguments":%s}}]}}]}`, id, name, first),
        fmt.Sprintf(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":%s}}]},"finish_reason":"tool_calls"}]}`, second),
    }
}

func searchToolbox(calls *[]schema.ToolCall, fail bool) agent.Toolbox {
    return agent.Toolbox{
        Definitions: []*schema.ToolInfo{{Name: "web_search", Desc: "search", ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{"query": {Type: schema.String, Required: true}})}},
        Run: func(_ context.Context, call schema.ToolCall) agent.ToolOutcome {
            *calls = append(*calls, call)
            if fail {
                return agent.ToolOutcome{Content: "Tool error: quota", Activity: model.ToolActivity{Status: model.ToolFailed, Error: "quota"}}
            }

            return agent.ToolOutcome{Content: "BBCA closed at 9,875", Activity: model.ToolActivity{Status: model.ToolDone, Query: "BBCA", Sources: []model.ToolSource{{Title: "IDX", URL: "https://idx.co.id"}}}}
        },
    }
}

func TestReplyGraph_RunsToolsThenAnswers(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{toolCallChunks("call_1", "web_search", `{"query":"BBCA harga saham"}`), {content("Ditutup di 9.875.")}}}
    var calls []schema.ToolCall
    result, _, events := runReply(t, newReplyModel(t, provider, false), model.Chat{}, searchToolbox(&calls, false))
    if len(calls) != 1 || calls[0].Function.Arguments != `{"query":"BBCA harga saham"}` || calls[0].ID != "call_1" {
        t.Fatalf("expected one joined tool call, got %+v", calls)
    }

    if result.Text != "Bentar, aku cek dulu.\n\nDitutup di 9.875." {
        t.Fatalf("expected the narration and the answer, got %q", result.Text)
    }

    if len(events) != 2 || events[0].Status != model.ToolRunning || events[1].Status != model.ToolDone || events[1].ID != "call_1" {
        t.Fatalf("expected running then done events, got %+v", events)
    }

    if len(result.Activities) != 1 || result.Activities[0].Sources[0].URL != "https://idx.co.id" {
        t.Fatalf("expected the saved card with its source, got %+v", result.Activities)
    }

    messages, _ := provider.requests[1]["messages"].([]any)
    last, _ := messages[len(messages)-1].(map[string]any)
    if last["role"] != "tool" || last["tool_call_id"] != "call_1" || last["content"] != "BBCA closed at 9,875" {
        t.Fatalf("expected the tool result sent back, got %v", last)
    }

    if _, ok := provider.requests[0]["tools"]; !ok {
        t.Fatal("expected tools offered on the first round, got none")
    }
}

func TestReplyGraph_OffersNoToolsOnLastRound(t *testing.T) {
    loop := toolCallChunks("call_x", "web_search", `{"query":"lagi"}`)
    provider := &fakeProvider{rounds: [][]string{loop, loop, loop, {content("Selesai.")}}}
    var calls []schema.ToolCall
    result, _, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, searchToolbox(&calls, false))
    if len(provider.requests) != 4 || len(calls) != 3 {
        t.Fatalf("expected 3 tool rounds and one final call, got %d requests and %d calls", len(provider.requests), len(calls))
    }

    if _, ok := provider.requests[3]["tools"]; ok {
        t.Fatal("expected no tools on the last round, got some")
    }

    if !strings.HasSuffix(result.Text, "Selesai.") {
        t.Fatalf("expected the reply to end in text, got %q", result.Text)
    }
}

func TestReplyGraph_ToolFailureDoesNotFailReply(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{toolCallChunks("call_1", "web_search", `{"query":"x"}`), {content("Maaf, pencariannya gagal.")}}}
    var calls []schema.ToolCall
    result, _, events := runReply(t, newReplyModel(t, provider, false), model.Chat{}, searchToolbox(&calls, true))
    if !strings.HasSuffix(result.Text, "gagal.") || events[1].Status != model.ToolFailed {
        t.Fatalf("expected a reply and a failed card, got %+v %+v", result, events)
    }
}

func TestReplyGraph_SendsImagesAsImageParts(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("Cincin perak.")}}}
    replyModel := newReplyModel(t, provider, false)
    _, err := agent.RunReply(context.Background(), agent.ReplyRun{
        Model: replyModel,
        Messages: agent.SchemaMessages([]agent.PromptMessage{{Role: "user", Content: "Ini apa?", Images: []string{"https://media.example/u/1/chat/a.webp"}}}),
    })
    if err != nil {
        t.Fatalf("expected a reply, got %v", err)
    }

    raw, _ := json.Marshal(provider.requests[0]["messages"])
    if !strings.Contains(string(raw), `"type":"image_url"`) || !strings.Contains(string(raw), "https://media.example/u/1/chat/a.webp") || !strings.Contains(string(raw), "Ini apa?") {
        t.Fatalf("expected text and image_url parts, got %s", raw)
    }
}

func TestReplyGraph_ReadsProviderUsage(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{
        content("Halo."),
        `{"choices":[],"usage":{"prompt_tokens":1200,"completion_tokens":40,"total_tokens":1240,"prompt_tokens_details":{"cached_tokens":1000},"completion_tokens_details":{"reasoning_tokens":12}}}`,
    }}}

    result, _, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, agent.Toolbox{})
    want := model.TokenUsage{Input: 1200, Cached: 1000, Output: 40, Reasoning: 12, Context: 1200}
    if result.Usage != want {
        t.Fatalf("expected the provider's usage, got %+v", result.Usage)
    }
}

func TestReplyGraph_SumsToolRoundsAndKeepsLastContext(t *testing.T) {
    usage := func(input, output int) string {
        return fmt.Sprintf(`{"choices":[],"usage":{"prompt_tokens":%d,"completion_tokens":%d,"total_tokens":%d}}`, input, output, input+output)
    }

    provider := &fakeProvider{rounds: [][]string{
        append(toolCallChunks("call_1", "web_search", `{"query":"BBCA"}`), usage(1000, 30)),
        {content("Ditutup di 9.875."), usage(1300, 20)},
    }}

    var calls []schema.ToolCall
    result, _, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, searchToolbox(&calls, false))
    if result.Usage.Input != 2300 || result.Usage.Output != 50 || result.Usage.Context != 1300 {
        t.Fatalf("expected summed rounds with the last input as context, got %+v", result.Usage)
    }
}

func TestReplyGraph_EstimatesUsageWhenProviderSendsNone(t *testing.T) {
    provider := &fakeProvider{rounds: [][]string{{content("Halo, apa kabar hari ini?")}}}
    result, _, _ := runReply(t, newReplyModel(t, provider, false), model.Chat{}, agent.Toolbox{})
    if !result.Usage.Estimated || result.Usage.Input == 0 || result.Usage.Output == 0 || result.Usage.Context != result.Usage.Input {
        t.Fatalf("expected an estimate, got %+v", result.Usage)
    }
}
