// Package scripting runs "advanced" character scripts: small JavaScript
// programs written by users that adjust the prompt from what was said in chat.
//
// Owns: the sandbox (goja, a pure-Go interpreter) and the context API a
// script sees. Does not own: loading scripts or building the prompt.
//
// The sandbox has no network, file system, timers, require() or host objects.
// Each run gets a fresh interpreter, a wall-clock budget, a call-stack cap,
// caps on builtins that allocate in one call, and a heap watchdog. Scripts
// run on the server for every reply, so these limits matter: a public
// character can carry a script written by anyone.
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
	MaxCodeBytes    = 20_000
	maxFieldRunes   = 20_000 // personality / scenario after a script
	maxWorldItems   = 20
	maxWorldRunes   = 4_000
	maxLogLines     = 50
	maxLogRunes     = 500
	defaultBudget   = 150 * time.Millisecond
	heapGrowthLimit = 64 << 20 // bytes the heap may grow during one run
)

// Message is one chat message as a script sees it.
type Message struct {
	Role string `json:"role"` // "user" | "char"
	Text string `json:"text"`
}

// Input is what a script can read. Messages are the last N (message depth),
// oldest first.
type Input struct {
	CharName     string
	UserName     string
	Personality  string
	Scenario     string
	Messages     []Message
	MessageCount int
}

// Output is what a script produced. On error, Personality and Scenario are
// the input values unchanged and WorldInfo is empty: a broken script never
// half-applies.
type Output struct {
	Personality string        `json:"personality"`
	Scenario    string        `json:"scenario"`
	WorldInfo   []string      `json:"world_info"`
	Logs        []string      `json:"logs"`
	Error       string        `json:"error,omitempty"`
	Duration    time.Duration `json:"-"`
	DurationMS  int64         `json:"duration_ms"`
}

// Only a few scripts run at once, so a flood of replies cannot take every CPU.
var slots = make(chan struct{}, 4)

var errBudget = errors.New("script took too long")

// prelude caps builtins that can allocate a huge value in a single native
// call, where the interrupt check cannot stop them. It runs before user code;
// the originals stay in this closure, out of the script's reach.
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
  // Scripts work with text; binary buffers would allow one-call gigabyte allocations.
  ["ArrayBuffer", "SharedArrayBuffer", "DataView", "Int8Array", "Uint8Array", "Uint8ClampedArray",
   "Int16Array", "Uint16Array", "Int32Array", "Uint32Array", "Float32Array", "Float64Array",
   "BigInt64Array", "BigUint64Array"].forEach(function (n) { delete globalThis[n]; });
})();`

// Validate compiles code without running it, for a quick error on save.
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

// Run executes code against in. budget <= 0 uses the default (150 ms).
func Run(code string, in Input, budget time.Duration) Output {
	if budget <= 0 {
		budget = defaultBudget
	}
	unchanged := Output{Personality: in.Personality, Scenario: in.Scenario}
	fail := func(msg string, logs []string, d time.Duration) Output {
		o := unchanged
		o.Error, o.Logs, o.Duration, o.DurationMS = msg, logs, d, d.Milliseconds()
		return o
	}
	if err := Validate(code); err != nil {
		return fail(err.Error(), nil, 0)
	}

	slots <- struct{}{}
	defer func() { <-slots }()

	vm := goja.New()
	vm.SetMaxCallStackSize(200)
	vm.SetFieldNameMapper(goja.UncapFieldNameMapper())

	var (
		mu   sync.Mutex
		logs []string
	)
	console := vm.NewObject()
	_ = console.Set("log", func(call goja.FunctionCall) goja.Value {
		mu.Lock()
		defer mu.Unlock()
		if len(logs) >= maxLogLines {
			return goja.Undefined()
		}
		parts := make([]string, len(call.Arguments))
		for i, a := range call.Arguments {
			parts[i] = a.String()
		}
		logs = append(logs, truncate(strings.Join(parts, " "), maxLogRunes))
		return goja.Undefined()
	})
	_ = vm.Set("console", console)

	if _, err := vm.RunString(prelude); err != nil {
		return fail("sandbox setup failed", nil, 0)
	}
	ctxObj, err := buildContext(vm, in)
	if err != nil {
		return fail("sandbox setup failed", nil, 0)
	}
	_ = vm.Set("context", ctxObj)

	start := time.Now()
	done := make(chan struct{})
	defer close(done)
	go watch(vm, budget, done)

	_, runErr := vm.RunString(code)
	d := time.Since(start)
	if runErr != nil {
		var interrupted *goja.InterruptedError
		if errors.As(runErr, &interrupted) {
			if v, ok := interrupted.Value().(error); ok {
				return fail(v.Error(), logs, d)
			}
			return fail(errBudget.Error(), logs, d)
		}
		return fail(firstLine(runErr.Error()), logs, d)
	}

	out := Output{Logs: logs, Duration: d, DurationMS: d.Milliseconds()}
	charObj := ctxObj.Get("character").ToObject(vm)
	out.Personality = truncate(stringField(charObj, "personality", in.Personality), maxFieldRunes)
	out.Scenario = truncate(stringField(charObj, "scenario", in.Scenario), maxFieldRunes)
	if wi := ctxObj.Get("world_info"); wi != nil && !goja.IsUndefined(wi) && !goja.IsNull(wi) {
		var items []any
		if err := vm.ExportTo(wi, &items); err == nil {
			for _, it := range items {
				s := strings.TrimSpace(fmt.Sprint(it))
				if s == "" {
					continue
				}
				if len(out.WorldInfo) == maxWorldItems {
					break
				}
				out.WorldInfo = append(out.WorldInfo, truncate(s, maxWorldRunes))
			}
		}
	}
	return out
}

// watch interrupts the script when the budget runs out or the heap grows by
// more than heapGrowthLimit (a script building a giant string or array).
func watch(vm *goja.Runtime, budget time.Duration, done <-chan struct{}) {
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
			vm.Interrupt(errBudget)
			return
		case <-tick.C:
			metrics.Read(sample)
			if now := sample[0].Value.Uint64(); now > base && now-base > heapGrowthLimit {
				vm.Interrupt(errors.New("script used too much memory"))
				return
			}
		}
	}
}

func buildContext(vm *goja.Runtime, in Input) (*goja.Object, error) {
	msgs := make([]any, len(in.Messages))
	last := ""
	for i, m := range in.Messages {
		msgs[i] = map[string]any{"role": m.Role, "text": m.Text}
		last = m.Text
	}
	ctx := vm.NewObject()
	chat := map[string]any{
		"last_message":  last,
		"last_messages": msgs,
		"message_count": in.MessageCount,
	}
	character := vm.NewObject()
	for k, v := range map[string]string{"name": in.CharName, "personality": in.Personality, "scenario": in.Scenario} {
		if err := character.Set(k, v); err != nil {
			return nil, err
		}
	}
	for k, v := range map[string]any{
		"chat":       chat,
		"character":  character,
		"user":       map[string]any{"name": in.UserName},
		"world_info": vm.NewArray(),
	} {
		if err := ctx.Set(k, v); err != nil {
			return nil, err
		}
	}
	return ctx, nil
}

func stringField(o *goja.Object, name, fallback string) string {
	v := o.Get(name)
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return fallback
	}
	return v.String()
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return truncate(strings.TrimSpace(s), 300)
}
