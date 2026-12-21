package chat

// Owns: one reply as an Eino compose.Graph: stream the model, run tool calls, loop until text.
// Does not own: building the prompt (prompt_builder.go), saving the reply (chat_service.go), what a tool does (service/websearch).

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "io"
    "strings"
    "sync"

    "github.com/cloudwego/eino-ext/components/model/openai"
    einomodel "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino/compose"
    "github.com/cloudwego/eino/schema"
    goopenai "github.com/meguminnnnnnnnn/go-openai"
)

const (
    maxToolRounds = 3
    nodeModel = "model"
    nodeTools = "tools"
)

type ReplyModel struct {
    Model einomodel.ToolCallingChatModel
    OpenRouter bool
}

type Delta struct {
    Text string
    Reasoning string
}

type ReplyEvents struct {
    OnDelta func(Delta) error
    OnTool func(model.ToolActivity) error
}

type ToolOutcome struct {
    Content string
    Activity model.ToolActivity
}

type Toolbox struct {
    Definitions []*schema.ToolInfo
    Run func(ctx context.Context, call schema.ToolCall) ToolOutcome
}

type ReplyRun struct {
    Model ReplyModel
    Messages []*schema.Message
    Options []einomodel.Option
    Tools Toolbox
    Events ReplyEvents
}

type ReplyResult struct {
    Text string
    Reasoning string
    Truncated bool
    Activities model.ToolActivities
}

// Tier: per-request.
type replyTurn struct {
    run ReplyRun
    messages []*schema.Message
    rounds int
    text strings.Builder
    reasoning strings.Builder
    truncated bool
    activities model.ToolActivities
}

// Tier: per-process, compiled once on first reply.
var replyGraph struct {
    once sync.Once
    runnable compose.Runnable[*replyTurn, *replyTurn]
    err error
}

func RunReply(ctx context.Context, run ReplyRun) (ReplyResult, error) {
    replyGraph.once.Do(func() { replyGraph.runnable, replyGraph.err = buildReplyGraph(context.Background()) })
    if replyGraph.err != nil {
        return ReplyResult{}, fmt.Errorf("chat: compile reply graph: %w", replyGraph.err)
    }

    turn, err := replyGraph.runnable.Invoke(ctx, &replyTurn{run: run, messages: append([]*schema.Message(nil), run.Messages...)})
    if err != nil {
        return ReplyResult{}, providerError(err)
    }

    return ReplyResult{Text: turn.text.String(), Reasoning: turn.reasoning.String(), Truncated: turn.truncated, Activities: turn.activities}, nil
}

func buildReplyGraph(ctx context.Context) (compose.Runnable[*replyTurn, *replyTurn], error) {
    graph := compose.NewGraph[*replyTurn, *replyTurn]()
    if err := graph.AddLambdaNode(nodeModel, compose.InvokableLambda(modelNode)); err != nil {
        return nil, err
    }

    if err := graph.AddLambdaNode(nodeTools, compose.InvokableLambda(toolsNode)); err != nil {
        return nil, err
    }

    if err := graph.AddEdge(compose.START, nodeModel); err != nil {
        return nil, err
    }

    branch := compose.NewGraphBranch(nextStep, map[string]bool{nodeTools: true, compose.END: true})
    if err := graph.AddBranch(nodeModel, branch); err != nil {
        return nil, err
    }

    if err := graph.AddEdge(nodeTools, nodeModel); err != nil {
        return nil, err
    }

    return graph.Compile(ctx, compose.WithMaxRunSteps(2*maxToolRounds+4))
}

func modelNode(ctx context.Context, turn *replyTurn) (*replyTurn, error) {
    chatModel := turn.run.Model.Model
    if len(turn.run.Tools.Definitions) > 0 && turn.rounds < maxToolRounds {
        withTools, err := chatModel.WithTools(turn.run.Tools.Definitions)
        if err != nil {
            return nil, fmt.Errorf("chat: attach tools: %w", err)
        }

        chatModel = withTools
    }

    stream, err := chatModel.Stream(ctx, turn.messages, turn.run.Options...)
    if err != nil {
        return nil, err
    }

    defer stream.Close()
    splitter := thinkSplitter{}
    var chunks []*schema.Message
    roundText := strings.Builder{}
    for {
        chunk, err := stream.Recv()
        if errors.Is(err, io.EOF) {
            break
        }

        if err != nil {
            return nil, err
        }

        chunks = append(chunks, chunk)
        if chunk.ResponseMeta != nil && chunk.ResponseMeta.FinishReason == "length" {
            turn.truncated = true
        }

        delta := splitter.feed(chunk.Content)
        delta.Reasoning = chunk.ReasoningContent + delta.Reasoning
        if err := turn.emit(delta, &roundText); err != nil {
            return nil, err
        }
    }

    if err := turn.emit(splitter.flush(), &roundText); err != nil {
        return nil, err
    }

    message := &schema.Message{Role: schema.Assistant}
    if len(chunks) > 0 {
        concatenated, err := schema.ConcatMessages(chunks)
        if err != nil {
            return nil, fmt.Errorf("chat: join stream: %w", err)
        }

        message = concatenated
    }

    message.Content, message.ReasoningContent = roundText.String(), ""
    turn.messages = append(turn.messages, message)
    return turn, nil
}

func (turn *replyTurn) emit(delta Delta, roundText *strings.Builder) error {
    if delta.Text == "" && delta.Reasoning == "" {
        return nil
    }

    text := delta.Text
    if text != "" && turn.text.Len() > 0 && roundText.Len() == 0 {
        text = "\n\n" + strings.TrimLeft(text, " \t\r\n")
    }

    roundText.WriteString(delta.Text)
    turn.text.WriteString(text)
    turn.reasoning.WriteString(delta.Reasoning)
    if turn.run.Events.OnDelta == nil {
        return nil
    }

    return turn.run.Events.OnDelta(Delta{Text: text, Reasoning: delta.Reasoning})
}

func nextStep(_ context.Context, turn *replyTurn) (string, error) {
    last := turn.messages[len(turn.messages)-1]
    if len(last.ToolCalls) > 0 && turn.rounds < maxToolRounds && turn.run.Tools.Run != nil {
        return nodeTools, nil
    }

    return compose.END, nil
}

func toolsNode(ctx context.Context, turn *replyTurn) (*replyTurn, error) {
    last := turn.messages[len(turn.messages)-1]
    for _, call := range last.ToolCalls {
        running := model.ToolActivity{ID: call.ID, Name: call.Function.Name, Status: model.ToolRunning}
        if err := turn.notify(running); err != nil {
            return nil, err
        }

        outcome := turn.run.Tools.Run(ctx, call)
        outcome.Activity.ID, outcome.Activity.Name = call.ID, call.Function.Name
        turn.activities = append(turn.activities, outcome.Activity)
        if err := turn.notify(outcome.Activity); err != nil {
            return nil, err
        }

        turn.messages = append(turn.messages, schema.ToolMessage(outcome.Content, call.ID, schema.WithToolName(call.Function.Name)))
    }

    turn.rounds++
    return turn, nil
}

func (turn *replyTurn) notify(activity model.ToolActivity) error {
    if turn.run.Events.OnTool == nil {
        return nil
    }

    return turn.run.Events.OnTool(activity)
}

// Tier: per-process, read-only.
var reasoningEfforts = map[string]openai.ReasoningEffortLevel{"low": openai.ReasoningEffortLevelLow, "medium": openai.ReasoningEffortLevelMedium, "high": openai.ReasoningEffortLevelHigh}

func ModelOptions(chat model.Chat, replyModel ReplyModel) []einomodel.Option {
    options := []einomodel.Option{einomodel.WithTemperature(float32(chat.Temperature))}
    if limit := ReplyTokenLimit(chat); limit > 0 {
        options = append(options, einomodel.WithMaxTokens(limit))
    }

    if chat.TopP > 0 {
        options = append(options, einomodel.WithTopP(float32(chat.TopP)))
    }

    extra := map[string]any{}
    if chat.TopK > 0 {
        extra["top_k"] = chat.TopK
    }

    if chat.RepetitionPenalty != 0 && chat.RepetitionPenalty != 1 {
        extra["repetition_penalty"] = chat.RepetitionPenalty
    }

    if chat.FrequencyPenalty != 0 {
        extra["frequency_penalty"] = chat.FrequencyPenalty
    }

    if effort, ok := reasoningEfforts[chat.Reasoning]; ok {
        if replyModel.OpenRouter {
            extra["reasoning"] = map[string]string{"effort": chat.Reasoning}
        } else {
            options = append(options, openai.WithReasoningEffort(effort))
        }
    }

    if len(extra) > 0 {
        options = append(options, openai.WithExtraFields(extra))
    }

    return options
}

func providerError(err error) error {
    var apiError *goopenai.APIError
    if errors.As(err, &apiError) {
        return &external.UpstreamError{Status: apiError.HTTPStatusCode, Detail: apiError.Message}
    }

    var requestError *goopenai.RequestError
    if errors.As(err, &requestError) {
        return &external.UpstreamError{Status: requestError.HTTPStatusCode, Detail: strings.TrimSpace(string(requestError.Body))}
    }

    return err
}
