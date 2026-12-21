package scripting_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/scripting"
    "strings"
    "testing"
    "time"
)

var base = scripting.Input{
    CharName: "Mira", UserName: "Raka", Personality: "Hangat.", Scenario: "Kedai saat hujan.",
    Messages: []scripting.Message{
        {Role: "char", Text: "Selamat datang."},
        {Role: "user", Text: "Ada NAGA di luar!"},
    },
    MessageCount: 2,
}

func TestSandbox_ScriptChangesPromptFromLastMessage(t *testing.T) {
    output := scripting.Run(`
		const msg = context.chat.last_message.toLowerCase();
		if (msg.includes("naga")) {
			context.character.personality += " Takut pada naga.";
			context.world_info.push("Naga hitam tinggal di Gunung Senja.");
		}
		context.character.scenario = context.character.scenario + " " + context.user.name + " baru datang.";
		console.log("pesan:", context.chat.message_count, context.chat.last_messages[0].role);
	`, base, 0)
    if output.Error != "" {
        t.Fatal(output.Error)
    }

    if output.Personality != "Hangat. Takut pada naga." || output.Scenario != "Kedai saat hujan. Raka baru datang." {
        t.Errorf("expected personality and scenario changed, got %q / %q", output.Personality, output.Scenario)
    }

    if len(output.WorldInfo) != 1 || !strings.Contains(output.WorldInfo[0], "Gunung Senja") {
        t.Errorf("expected world info added, got %v", output.WorldInfo)
    }

    if len(output.Logs) != 1 || output.Logs[0] != "pesan: 2 char" {
        t.Errorf("expected console.log captured, got %v", output.Logs)
    }
}

func TestSandbox_ErrorsLeavePromptUnchanged(t *testing.T) {
    output := scripting.Run(`context.character.personality = "rusak"; null.x;`, base, 0)
    if output.Error == "" || output.Personality != base.Personality || len(output.WorldInfo) != 0 {
        t.Fatalf("expected a failing script to apply nothing, got %+v", output)
    }

    if err := scripting.Validate("if ("); err == nil || !strings.HasPrefix(err.Error(), "syntax error") {
        t.Errorf("expected a syntax error, got %v", err)
    }
}

func TestSandbox_StopsInfiniteLoops(t *testing.T) {
    start := time.Now()
    output := scripting.Run(`while (true) {}`, base, 50*time.Millisecond)
    if output.Error != "script took too long" {
        t.Fatalf("expected a timeout error, got %q", output.Error)
    }

    if time.Since(start) > time.Second {
        t.Fatal("expected the loop interrupted within the budget, got a slow stop")
    }
}

func TestSandbox_HasNoHostAccess(t *testing.T) {
    for _, code := range []string{
        `require("fs")`, `fetch("https://example.com")`, `setTimeout(function(){}, 1)`,
        `process.exit(1)`, `new XMLHttpRequest()`, `new Uint8Array(1e9)`,
    } {
        if output := scripting.Run(code, base, 0); output.Error == "" {
            t.Errorf("%s: expected an error, got none", code)
        }
    }
}

func TestSandbox_StopsAllocationBombs(t *testing.T) {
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
        output := scripting.Run(code, base, 0)
        if output.Error == "" {
            t.Errorf("%s: expected an error", code)
        }

        if elapsed := time.Since(start); elapsed > 2*time.Second {
            t.Errorf("expected %s stopped quickly, got %v", code, elapsed)
        }
    }
}

func TestSandbox_CapsOutputs(t *testing.T) {
    output := scripting.Run(`for (var i = 0; i < 100; i++) { context.world_info.push("x"); console.log(i); }`, base, 0)
    if len(output.WorldInfo) != 20 || len(output.Logs) != 50 {
        t.Errorf("expected capped outputs, got world %d logs %d", len(output.WorldInfo), len(output.Logs))
    }
}

func TestSandbox_PreludeCannotBeUndone(t *testing.T) {
    output := scripting.Run(`String.prototype.repeat = function(){ return "hacked" }; "x".repeat(1e9)`, base, 0)
    if output.Error == "" {
        t.Fatal("expected the capped repeat kept, got it replaced")
    }
}
