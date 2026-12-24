package agent_test

import (
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "strings"
    "testing"
    "unicode/utf8"
)

func TestParseScene_ReadsEveryPersonButTheUser(t *testing.T) {
    text := "```json\n" + `{"place":" Lumeire,  west arcade ","time":"night","mood":"","people":[{"name":"Nira","state":"sitting","feeling":"afraid"},{"name":"Talia"},{"name":"luqman","state":"standing"},{"name":""}]}` + "\n```"
    scene := agent.ParseScene(text, "Luqman")
    if scene == nil || scene.Place != "Lumeire, west arcade" || scene.Mood != "" || len(scene.People) != 2 || scene.People[0].Feeling != "afraid" || scene.People[1].Name != "Talia" {
        t.Fatalf("expected two people without the user, got %+v", scene)
    }
}

func TestParseScene_LimitsPeopleAndText(t *testing.T) {
    people := make([]string, 9)
    for index := range people {
        people[index] = fmt.Sprintf(`{"name":"Person %d","state":%q}`, index, strings.Repeat("é", 500))
    }

    scene := agent.ParseScene(`{"people":[`+strings.Join(people, ",")+`]}`, "Luqman")
    if scene == nil || len(scene.People) != 6 || utf8.RuneCountInString(scene.People[0].State) > 120 {
        t.Fatalf("expected six people with short text, got %+v", scene)
    }
}

func TestParseScene_RejectsUnreadableAnswers(t *testing.T) {
    for _, text := range []string{"", "They are at the gate.", `{"place":"Lum`, `{"people":"nobody"}`, `{}`, `{"place":"","people":[]}`} {
        if scene := agent.ParseScene(text, "Luqman"); scene != nil {
            t.Fatalf("expected %q rejected, got %+v", text, scene)
        }
    }
}

func TestParseScene_KeepsThreeDifferentSuggestions(t *testing.T) {
    scene := agent.ParseScene(`{"place":"Gate","suggestions":["*waits*",""," *waits* ","Who are you?","Go.","Run."]}`, "Luqman")
    if scene == nil || strings.Join(scene.Suggestions, "|") != "*waits*|Who are you?|Go." {
        t.Fatalf("expected three different suggestions, got %+v", scene)
    }

    if scene := agent.ParseScene(`{"suggestions":["Go."]}`, "Luqman"); scene != nil {
        t.Fatalf("expected suggestions alone not to be a status, got %+v", scene)
    }
}

func TestParseScene_KeepsPeopleOffScreenWhoAreNotPresent(t *testing.T) {
    scene := agent.ParseScene(`{"place":"Arena","people":[{"name":"Circe"},{"name":"Damon Blackwood"}],"off_screen":[{"name":"Talia","news":"the report is forged","coming":true},{"name":"damon"},{"name":"Luqman"},{"name":"Nira","coming":true},{"name":"nira"},{"name":"A"},{"name":"B"},{"name":"C"},{"name":"D"}]}`, "Luqman")
    if scene == nil || len(scene.OffScreen) != 5 || scene.OffScreen[0].Name != "Talia" || !scene.OffScreen[0].Coming || scene.OffScreen[1].Name != "Nira" || !scene.OffScreen[1].Coming {
        t.Fatalf("expected Talia and Nira coming together and no one twice, got %+v", scene)
    }
}
