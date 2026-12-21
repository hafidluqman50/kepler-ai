package scripting

import (
    "errors"
    "fmt"
    "runtime/metrics"
    "strings"
    "sync"
    "time"

    "github.com/dop251/goja"
)

const (
    MaxCodeBytes = 20_000
    maxFieldRunes = 20_000
    maxWorldItems = 20
    maxWorldRunes = 4_000
    maxLogLines = 50
    maxLogRunes = 500
    defaultBudget = 150 * time.Millisecond
    heapGrowthLimit = 64 << 20
)

type Message struct {
    Role string `json:"role"`
    Text string `json:"text"`
}

type Input struct {
    CharName string
    UserName string
    Personality string
    Scenario string
    Messages []Message
    MessageCount int
}

type Output struct {
    Personality string `json:"personality"`
    Scenario string `json:"scenario"`
    WorldInfo []string `json:"world_info"`
    Logs []string `json:"logs"`
    Error string `json:"error,omitempty"`
    Duration time.Duration `json:"-"`
    DurationMS int64 `json:"duration_ms"`
}

var slots = make(chan struct{}, 4)

var errBudget = errors.New("script took too long")

const prelude = `(function () {
  var LIMIT = 200000;
  function cap(proto, name, size) {
    var orig = proto[name];
    Object.defineProperty(proto, name, { configurable: false, writable: false, enumerable: false,
      value: function () {
        if (size(this, arguments) > LIMIT) throw new RangeError(name + ": result too large");
        return orig.apply(this, arguments);
      } });
  }
  cap(String.prototype, "repeat", function (s, a) { return String(s).length * (Number(a[0]) || 0); });
  cap(String.prototype, "padStart", function (s, a) { return Number(a[0]) || 0; });
  cap(String.prototype, "padEnd", function (s, a) { return Number(a[0]) || 0; });
  cap(Array.prototype, "join", function (s) { return s.length; });
  cap(Array.prototype, "fill", function (s) { return s.length; });
  cap(Array, "from", function (s, a) { var x = a[0]; return x == null ? 0 : (Number(x.length) || 0); });
  ["ArrayBuffer", "SharedArrayBuffer", "DataView", "Int8Array", "Uint8Array", "Uint8ClampedArray",
   "Int16Array", "Uint16Array", "Int32Array", "Uint32Array", "Float32Array", "Float64Array",
   "BigInt64Array", "BigUint64Array"].forEach(function (n) { delete globalThis[n]; });
})();`

func Validate(code string) error {
    if len(code) > MaxCodeBytes {
        return fmt.Errorf("script is longer than %d bytes", MaxCodeBytes)
    }

    if strings.TrimSpace(code) == "" {
        return errors.New("script is empty")
    }

    _, err := goja.Compile("script.js", code, false)
    if err != nil {
        return fmt.Errorf("syntax error: %s", firstLine(err.Error()))
    }

    return nil
}

func Run(code string, input Input, budget time.Duration) Output {
    if budget <= 0 {
        budget = defaultBudget
    }

    unchanged := Output{Personality: input.Personality, Scenario: input.Scenario}
    fail := func(message string, logs []string, elapsed time.Duration) Output {
        output := unchanged
        output.Error, output.Logs, output.Duration, output.DurationMS = message, logs, elapsed, elapsed.Milliseconds()
        return output
    }

    if err := Validate(code); err != nil {
        return fail(err.Error(), nil, 0)
    }

    slots <- struct{}{}
    defer func() { <-slots }()

    runtime := goja.New()
    runtime.SetMaxCallStackSize(200)
    runtime.SetFieldNameMapper(goja.UncapFieldNameMapper())

    var (
        mutex sync.Mutex
        logs []string
    )
    console := runtime.NewObject()
    _ = console.Set("log", func(call goja.FunctionCall) goja.Value {
        mutex.Lock()
        defer mutex.Unlock()
        if len(logs) >= maxLogLines {
            return goja.Undefined()
        }

        parts := make([]string, len(call.Arguments))
        for argumentIndex, argument := range call.Arguments {
            parts[argumentIndex] = argument.String()
        }

        logs = append(logs, truncate(strings.Join(parts, " "), maxLogRunes))
        return goja.Undefined()
    })

    _ = runtime.Set("console", console)

    if _, err := runtime.RunString(prelude); err != nil {
        return fail("sandbox setup failed", nil, 0)
    }

    ctxObj, err := buildContext(runtime, input)
    if err != nil {
        return fail("sandbox setup failed", nil, 0)
    }

    _ = runtime.Set("context", ctxObj)

    start := time.Now()
    done := make(chan struct{})
    defer close(done)
    go watch(runtime, budget, done)

    _, runErr := runtime.RunString(code)
    elapsed := time.Since(start)
    if runErr != nil {
        var interrupted *goja.InterruptedError
        if errors.As(runErr, &interrupted) {
            if recovered, ok := interrupted.Value().(error); ok {
                return fail(recovered.Error(), logs, elapsed)
            }

            return fail(errBudget.Error(), logs, elapsed)
        }

        return fail(firstLine(runErr.Error()), logs, elapsed)
    }

    output := Output{Logs: logs, Duration: elapsed, DurationMS: elapsed.Milliseconds()}
    charObj := ctxObj.Get("character").ToObject(runtime)
    output.Personality = truncate(stringField(charObj, "personality", input.Personality), maxFieldRunes)
    output.Scenario = truncate(stringField(charObj, "scenario", input.Scenario), maxFieldRunes)
    if wrapped := ctxObj.Get("world_info"); wrapped != nil && !goja.IsUndefined(wrapped) && !goja.IsNull(wrapped) {
        var items []any
        if err := runtime.ExportTo(wrapped, &items); err == nil {
            for _, item := range items {
                text := strings.TrimSpace(fmt.Sprint(item))
                if text == "" {
                    continue
                }

                if len(output.WorldInfo) == maxWorldItems {
                    break
                }

                output.WorldInfo = append(output.WorldInfo, truncate(text, maxWorldRunes))
            }
        }
    }

    return output
}

func watch(runtime *goja.Runtime, budget time.Duration, done <-chan struct{}) {
    sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
    metrics.Read(sample)
    base := sample[0].Value.Uint64()
    deadline := time.NewTimer(budget)
    defer deadline.Stop()
    tick := time.NewTicker(5 * time.Millisecond)
    defer tick.Stop()
    for {
        select {
        case <-done:
            return
        case <-deadline.C:
            runtime.Interrupt(errBudget)
            return
        case <-tick.C:
            metrics.Read(sample)
            if now := sample[0].Value.Uint64(); now > base && now-base > heapGrowthLimit {
                runtime.Interrupt(errors.New("script used too much memory"))
                return
            }
        }
    }
}

func buildContext(runtime *goja.Runtime, input Input) (*goja.Object, error) {
    msgs := make([]any, len(input.Messages))
    last := ""
    for messageIndex, message := range input.Messages {
        msgs[messageIndex] = map[string]any{"role": message.Role, "text": message.Text}
        last = message.Text
    }

    ctx := runtime.NewObject()
    chat := map[string]any{
        "last_message": last,
        "last_messages": msgs,
        "message_count": input.MessageCount,
    }

    character := runtime.NewObject()
    for key, value := range map[string]string{"name": input.CharName, "personality": input.Personality, "scenario": input.Scenario} {
        if err := character.Set(key, value); err != nil {
            return nil, err
        }
    }

    for key, value := range map[string]any{
        "chat": chat,
        "character": character,
        "user": map[string]any{"name": input.UserName},
        "world_info": runtime.NewArray(),
    } {
        if err := ctx.Set(key, value); err != nil {
            return nil, err
        }
    }

    return ctx, nil
}

func stringField(object *goja.Object, name, fallback string) string {
    value := object.Get(name)
    if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
        return fallback
    }

    return value.String()
}

func truncate(text string, count int) string {
    runes := []rune(text)
    if len(runes) <= count {
        return text
    }

    return string(runes[:count])
}

func firstLine(text string) string {
    if index := strings.IndexByte(text, '\n'); index >= 0 {
        text = text[:index]
    }

    return truncate(strings.TrimSpace(text), 300)
}
