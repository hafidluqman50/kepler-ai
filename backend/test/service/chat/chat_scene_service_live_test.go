package chat_test

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "net/http"
    "strings"
    "testing"
    "time"
)

const arcadeScene = `{"place":"West arcade","time":"night","mood":"tense","people":[{"name":"Nira","state":"sitting","feeling":"afraid"},{"name":"Talia"},{"name":"Damon"},{"name":"Circe"}]}`

func newSceneFixture(t *testing.T, messageCount int) compactionFixture {
    t.Helper()
    fixture := newCompactionFixture(t, messageCount)
    enabled := true
    if _, err := fixture.services.Settings.Update(context.Background(), fixture.user.ID, fixture.chat.ID, chat.SettingsInput{SceneStatus: &enabled}); err != nil {
        t.Fatalf("expected scene status on, got %v", err)
    }

    return fixture
}

func (fixture compactionFixture) refreshScene() (model.ChatMessage, error) {
    return fixture.services.Scenes.Refresh(context.Background(), fixture.user.ID, fixture.chat.ID)
}

func TestScene_ListsEveryoneOfOneCardAndIsWrittenOnce(t *testing.T) {
    fixture := newSceneFixture(t, 10)
    fixture.provider.replies = []string{arcadeScene}
    message, err := fixture.refreshScene()
    if err != nil || message.Scene == nil || len(message.Scene.People) != 4 {
        t.Fatalf("expected four people, got %+v (%v)", message.Scene, err)
    }

    if _, err := fixture.refreshScene(); err != nil || len(fixture.provider.requests) != 1 {
        t.Fatalf("expected no second request, got %d (%v)", len(fixture.provider.requests), err)
    }

    request := fixture.provider.requests[0]
    if !strings.Contains(request, "message 5\n") || !strings.Contains(request, "message 10\n") || strings.Contains(request, "message 4\n") || !strings.Contains(request, "Previous status:\n(none)") {
        t.Fatal("expected only the latest six messages sent")
    }

    if row := fixture.reload(t); row.MemoryUsage.Calls != 1 || row.CompactedUntil != 0 {
        t.Fatalf("expected the call counted and memory untouched, got %+v", row.MemoryUsage)
    }
}

func TestScene_OffOrWithoutAReplyAsksNothing(t *testing.T) {
    off := newCompactionFixture(t, 4)
    if _, err := off.refreshScene(); statusOf(err) != http.StatusBadRequest || len(off.provider.requests) != 0 {
        t.Fatalf("expected 400 without a request, got %v", err)
    }

    waiting := newSceneFixture(t, 3)
    if _, err := waiting.refreshScene(); statusOf(err) != http.StatusBadRequest || len(waiting.provider.requests) != 0 {
        t.Fatalf("expected 400 without a request, got %v", err)
    }
}

func TestScene_FollowsVersionsForksAndDeletes(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies = []string{arcadeScene, `{"place":"Gate","people":[{"name":"Nira"}]}`}
    first, err := fixture.refreshScene()
    if err != nil {
        t.Fatalf("expected the first scene, got %v", err)
    }

    turn := chat.Turn{Mode: chat.TurnRegenerate, MessageID: first.ID, Base: first.Content}
    second, err := fixture.services.Turns.Save(ctx, fixture.chat.ID, turn, agent.ReplyResult{Text: "Another version."})
    if err != nil || second.Scene != nil {
        t.Fatalf("expected a new version without a scene, got %+v (%v)", second.Scene, err)
    }

    if second, err = fixture.refreshScene(); err != nil || second.Scene.Place != "Gate" || len(second.Scene.People) != 1 {
        t.Fatalf("expected the second version's own scene, got %+v (%v)", second.Scene, err)
    }

    back, err := fixture.services.Messages.SelectSwipe(ctx, fixture.user.ID, fixture.chat.ID, first.ID, 0)
    if err != nil || back.Scene == nil || back.Scene.Place != "West arcade" {
        t.Fatalf("expected the first version's scene again, got %+v (%v)", back.Scene, err)
    }

    fork, err := fixture.services.Forks.Fork(ctx, fixture.user.ID, fixture.chat.ID, first.ID)
    if err != nil {
        t.Fatalf("expected a fork, got %v", err)
    }

    detail, err := fixture.services.Chats.Get(ctx, fixture.user.ID, fork.ID)
    if err != nil || !detail.Chat.SceneStatus || detail.Messages[3].Scene == nil || detail.Messages[3].Scene.Place != "West arcade" || detail.Messages[3].Swipes[1].Scene.Place != "Gate" {
        t.Fatalf("expected the fork to carry the scenes, got %v", err)
    }

    edited, err := fixture.services.Messages.Edit(ctx, fixture.user.ID, fixture.chat.ID, first.ID, "A typo fixed.")
    if err != nil || edited.Scene == nil {
        t.Fatalf("expected an edit to keep the scene, got %v", err)
    }

    continued, err := fixture.services.Turns.Save(ctx, fixture.chat.ID, chat.Turn{Mode: chat.TurnContinue, MessageID: first.ID, Base: "A typo fixed."}, agent.ReplyResult{Text: "More."})
    if err != nil || continued.Scene != nil {
        t.Fatalf("expected Continue to clear the scene, got %+v (%v)", continued.Scene, err)
    }

    if len(fixture.provider.requests) != 2 {
        t.Fatalf("expected two requests in all, got %d", len(fixture.provider.requests))
    }
}

func TestScene_SendsThePreviousOneAndDropsWhoLeft(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies = []string{strings.Replace(arcadeScene, "{", `{"suggestions":["*sits down*","Who hurt you?"],`, 1), `{"place":"West arcade","people":[{"name":"Nira"}]}`}
    if first, err := fixture.refreshScene(); err != nil || len(first.Scene.Suggestions) != 2 {
        t.Fatalf("expected the first scene, got %v", err)
    }

    for _, message := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "Go."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "The others leave."}} {
        if err := fixture.repositories.Chat.AddMessage(ctx, &message); err != nil {
            t.Fatalf("expected a message, got %v", err)
        }
    }

    message, err := fixture.refreshScene()
    if err != nil || len(message.Scene.People) != 1 || !strings.Contains(fixture.provider.requests[1], `"name":"Talia"`) || strings.Contains(fixture.provider.requests[1], "Who hurt you?") {
        t.Fatalf("expected only Nira, from the previous status, got %+v (%v)", message.Scene, err)
    }
}

func TestScene_FailuresKeepTheReply(t *testing.T) {
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies = []string{`{"place":"Lum`}
    if _, err := fixture.refreshScene(); statusOf(err) != http.StatusBadGateway {
        t.Fatalf("expected 502, got %v", err)
    }

    fixture.provider.fail = true
    if _, err := fixture.refreshScene(); statusOf(err) != http.StatusBadGateway {
        t.Fatalf("expected 502, got %v", err)
    }

    last, _, err := fixture.repositories.Chat.LastMessage(context.Background(), fixture.chat.ID)
    if err != nil || last.Scene != nil || last.Content != fixture.messages[3].Content {
        t.Fatalf("expected the reply untouched, got %v", err)
    }
}

func TestScene_IsDroppedWhenTheReplyChangedMeanwhile(t *testing.T) {
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies, fixture.provider.delay = []string{arcadeScene}, 400*time.Millisecond
    failed := make(chan error, 1)
    go func() {
        _, err := fixture.refreshScene()
        failed <- err
    }()

    time.Sleep(150 * time.Millisecond)
    if _, err := fixture.services.Messages.Edit(context.Background(), fixture.user.ID, fixture.chat.ID, fixture.messages[3].ID, "Rewritten."); err != nil {
        t.Fatalf("expected the edit saved, got %v", err)
    }

    if err := <-failed; statusOf(err) != http.StatusConflict {
        t.Fatalf("expected 409, got %v", err)
    }

    if last, _, _ := fixture.repositories.Chat.LastMessage(context.Background(), fixture.chat.ID); last.Scene != nil || last.Content != "Rewritten." {
        t.Fatalf("expected the edit without a scene, got %+v", last)
    }
}

func TestScene_ReadsAMoveWhoseStatusWasSkipped(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies = []string{`{"place":"Library","people":[{"name":"Nira"}]}`, `{"place":"Car park","people":[{"name":"Nira"}]}`}
    if _, err := fixture.refreshScene(); err != nil {
        t.Fatalf("expected the first scene, got %v", err)
    }

    for index, content := range []string{"Come on.", "They walk to the car park.", "Get in.", "She gets in."} {
        role := model.RoleUser
        if index%2 == 1 {
            role = model.RoleAssistant
        }

        if err := fixture.repositories.Chat.AddMessage(ctx, &model.ChatMessage{ChatID: fixture.chat.ID, Role: role, Content: content}); err != nil {
            t.Fatalf("expected a message, got %v", err)
        }
    }

    message, err := fixture.refreshScene()
    if err != nil || message.Scene.Place != "Car park" {
        t.Fatalf("expected the car park, got %+v (%v)", message.Scene, err)
    }

    if request := fixture.provider.requests[1]; !strings.Contains(request, "walk to the car park") || !strings.Contains(request, `"place":"Library"`) || strings.Contains(request, "message 4\n") {
        t.Fatal("expected every message since the library, and nothing older")
    }
}

func TestOffScreen_LivesInTheNotesUntilTheNextReply(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    notes := `{"place":"Arena","people":[{"name":"Circe"}],"off_screen":[{"name":"Talia","doing":"runs down the stairs","news":"the report is forged","coming":true},{"name":"Damon","news":"he saw who left it","coming":true}]}`
    fixture.provider.replies = []string{notes, notes}
    first, err := fixture.refreshScene()
    if err != nil || first.Scene.OffScreen != nil || strings.Contains(fixture.provider.requests[0], "Character card:") {
        t.Fatalf("expected no notes and no card while the switch is off, got %+v (%v)", first.Scene, err)
    }

    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    for _, message := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "I attack."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Circe blocks."}} {
        if err := fixture.repositories.Chat.AddMessage(ctx, &message); err != nil {
            t.Fatalf("expected a message, got %v", err)
        }
    }

    second, err := fixture.refreshScene()
    if err != nil || len(second.Scene.OffScreen) != 2 || len(fixture.provider.requests) != 2 || !strings.Contains(fixture.provider.requests[1], "Character card:") {
        t.Fatalf("expected both people from one request with the card, got %+v (%v)", second.Scene, err)
    }

    placed := func() string {
        built, err := fixture.services.Replies.Preview(ctx, fixture.user.ID, fixture.chat.ID)
        if err != nil {
            t.Fatalf("expected a prompt, got %v", err)
        }

        var text strings.Builder
        for _, message := range built.Messages {
            text.WriteString(message.Content + "\n")
        }

        return text.String()
    }

    if prompt := placed(); !strings.Contains(prompt, "- Talia (on the way)") || !strings.Contains(prompt, "news to tell: he saw who left it") {
        t.Fatal("expected both arrivals with their news in the next prompt")
    }

    cleared, err := fixture.services.Scenes.ClearOffScreen(ctx, fixture.user.ID, fixture.chat.ID)
    if err != nil || cleared.ID != second.ID || cleared.Scene.Place != "Arena" || len(cleared.Scene.OffScreen) != 0 || strings.Contains(placed(), "[Off screen]") {
        t.Fatalf("expected the notes gone and the status kept, got %+v (%v)", cleared.Scene, err)
    }

    if _, err := fixture.services.Scenes.ClearOffScreen(ctx, fixture.user.ID+1, fixture.chat.ID); statusOf(err) != http.StatusNotFound {
        t.Fatalf("expected another user refused, got %v", err)
    }
}
