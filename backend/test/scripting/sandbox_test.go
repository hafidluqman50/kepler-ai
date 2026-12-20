package scripting_test

import (
	"strings"
	"testing"
	"time"

	"github.com/hafidluqman50/keplerai-backend/src/scripting"
)

var base = scripting.Input{
	CharName: "Mira", UserName: "Raka", Personality: "Hangat.", Scenario: "Kedai saat hujan.",
	Messages: []scripting.Message{
		{Role: "char", Text: "Selamat datang."},
		{Role: "user", Text: "Ada NAGA di luar!"},
	},
	MessageCount: 2,
}

func TestScriptChangesPromptFromLastMessage(t *testing.T) {
	out := scripting.Run(`
		const msg = context.chat.last_message.toLowerCase();
		if (msg.includes("naga")) {
			context.character.personality += " Takut pada naga.";
			context.world_info.push("Naga hitam tinggal di Gunung Senja.");
		}
		context.character.scenario = context.character.scenario + " " + context.user.name + " baru datang.";
		console.log("pesan:", context.chat.message_count, context.chat.last_messages[0].role);
	`, base, 0)
	if out.Error != "" {
		t.Fatal(out.Error)
	}
	if out.Personality != "Hangat. Takut pada naga." || out.Scenario != "Kedai saat hujan. Raka baru datang." {
		t.Errorf("got %q / %q", out.Personality, out.Scenario)
	}
	if len(out.WorldInfo) != 1 || !strings.Contains(out.WorldInfo[0], "Gunung Senja") {
		t.Errorf("world info %v", out.WorldInfo)
	}
	if len(out.Logs) != 1 || out.Logs[0] != "pesan: 2 char" {
		t.Errorf("logs %v", out.Logs)
	}
}

func TestErrorsLeavePromptUnchanged(t *testing.T) {
	out := scripting.Run(`context.character.personality = "rusak"; null.x;`, base, 0)
	if out.Error == "" || out.Personality != base.Personality || len(out.WorldInfo) != 0 {
		t.Fatalf("a failing script must not half-apply: %+v", out)
	}
	if err := scripting.Validate("if ("); err == nil || !strings.HasPrefix(err.Error(), "syntax error") {
		t.Errorf("want syntax error, got %v", err)
	}
}

func TestInfiniteLoopIsStopped(t *testing.T) {
	start := time.Now()
	out := scripting.Run(`while (true) {}`, base, 50*time.Millisecond)
	if out.Error != "script took too long" {
		t.Fatalf("got %q", out.Error)
	}
	if time.Since(start) > time.Second {
		t.Fatal("loop was not interrupted quickly")
	}
}

func TestNoHostAccess(t *testing.T) {
	for _, code := range []string{
		`require("fs")`, `fetch("https://example.com")`, `setTimeout(function(){}, 1)`,
		`process.exit(1)`, `new XMLHttpRequest()`, `new Uint8Array(1e9)`,
	} {
		if out := scripting.Run(code, base, 0); out.Error == "" {
			t.Errorf("%s: expected an error, got none", code)
		}
	}
}

func TestAllocationBombsAreStopped(t *testing.T) {
	for _, code := range []string{
		`"x".repeat(1e9)`,
		`"x".padStart(1e9)`,
		`new Array(1e8).join("x")`,
		`new Array(1e8).fill(1)`,
		`Array.from({length: 1e8})`,
		`var s = "x"; while (true) { s = s + s; }`,
		`var a = []; while (true) { a.push("aaaaaaaaaaaaaaaaaaaaaaaa" + a.length); }`,
		`function f(){ return f(); } f();`,
	} {
		start := time.Now()
		out := scripting.Run(code, base, 0)
		if out.Error == "" {
			t.Errorf("%s: expected an error", code)
		}
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("%s: took %v", code, d)
		}
	}
}

func TestOutputIsCapped(t *testing.T) {
	out := scripting.Run(`for (var i = 0; i < 100; i++) { context.world_info.push("x"); console.log(i); }`, base, 0)
	if len(out.WorldInfo) != 20 || len(out.Logs) != 50 {
		t.Errorf("world=%d logs=%d", len(out.WorldInfo), len(out.Logs))
	}
}

func TestPreludeCannotBeUndone(t *testing.T) {
	out := scripting.Run(`String.prototype.repeat = function(){ return "hacked" }; "x".repeat(1e9)`, base, 0)
	if out.Error == "" {
		t.Fatal("capped repeat was replaced")
	}
}
