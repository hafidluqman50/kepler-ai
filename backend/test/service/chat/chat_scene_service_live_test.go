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
    notes := `{"place":"Arena","story":"Talia lost to Luqman.","people":[{"name":"Circe"}],"off_screen":[{"name":"Talia","reaction":"the stairs crack, she jumps","doing":"runs down the stairs","news":"the report is forged","coming":true},{"name":"Damon","news":"he saw who left it","coming":true}]}`
    fixture.provider.replies = []string{notes, notes}
    first, err := fixture.refreshScene()
    if err != nil || first.Scene.OffScreen != nil || strings.Contains(fixture.provider.requests[0], "Character card:") {
        t.Fatalf("expected no notes and no card while the switch is off, got %+v (%v)", first.Scene, err)
    }

    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    for _, message := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "I attack. Talia and Damon have left."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Circe blocks."}} {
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

    if prompt := placed(); !strings.Contains(prompt, "- Talia (on the way)") || !strings.Contains(prompt, "reacting: the stairs crack, she jumps") || !strings.Contains(prompt, "news to tell: he saw who left it") {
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

func TestOffScreen_ReadsTheWholeStoryOnceAndCarriesItOn(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 24)
    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    fixture.database.Exec("UPDATE chats SET memory_summary = 'They met at the gate. Talia watched.', context_size = 64000 WHERE id = ?", fixture.chat.ID)
    fixture.database.Exec(`UPDATE chat_messages SET scene = '{"place":"Hall","off_screen":[{"name":"Talia","doing":"waits for the first duel"}]}' WHERE id IN (?, ?)`, fixture.messages[21].ID, fixture.messages[23].ID)
    fixture.provider.replies = []string{`{"place":"Arena","reaches":"","story":"Talia lost to Luqman.","off_screen":[{"name":"Talia","reaction":"grabs her bag as the wall falls","doing":"packs her bag","recent":"left the hall"}]}`, `{"place":"Arena","off_screen":[{"name":"Talia","doing":"rides home"}]}`, `{"place":"Arena","story":"Again.","off_screen":[{"name":"Talia"}]}`}
    first, err := fixture.refreshScene()
    if err != nil || first.Scene.Story != "Talia lost to Luqman." {
        t.Fatalf("expected a reply described before the story existed to be described again, got %+v (%v)", first.Scene, err)
    }

    if request := fixture.provider.requests[0]; !strings.Contains(request, "message 1\n") || !strings.Contains(request, "message 24\n") || !strings.Contains(request, "They met at the gate.") || strings.Contains(request, "waits for the first duel") {
        t.Fatal("expected the whole story and the memory, without the notes that ignored it")
    }

    if _, err := fixture.refreshScene(); err != nil || len(fixture.provider.requests) != 1 {
        t.Fatalf("expected no second request, got %d (%v)", len(fixture.provider.requests), err)
    }

    for _, message := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "I bow."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Circe nods."}} {
        if err := fixture.repositories.Chat.AddMessage(ctx, &message); err != nil {
            t.Fatalf("expected a message, got %v", err)
        }
    }

    second, err := fixture.refreshScene()
    if err != nil || second.Scene.Story != "Talia lost to Luqman." {
        t.Fatalf("expected the story kept when the model leaves it out, got %+v (%v)", second.Scene, err)
    }

    if request := fixture.provider.requests[1]; strings.Contains(request, "message 6\n") || !strings.Contains(request, "message 7\n") || !strings.Contains(request, "Talia lost to Luqman.") {
        t.Fatal("expected the last twenty messages and the story")
    }

    if request := fixture.provider.requests[1]; !strings.Contains(request, `"doing":"","recent":"grabs her bag as the wall falls"`) || strings.Contains(request, `"reaction":"grabs`) || strings.Contains(request, "left the hall") {
        t.Fatal("expected what she was doing moved to the past, so it cannot be copied")
    }

    if kept, _, _ := fixture.repositories.Chat.FindMessage(ctx, fixture.chat.ID, first.ID); kept.Scene.OffScreen[0].Doing != "packs her bag" {
        t.Fatal("expected the stored note unchanged")
    }

    if cleared, err := fixture.services.Scenes.ClearOffScreen(ctx, fixture.user.ID, fixture.chat.ID); err != nil || cleared.Scene.Story != "" {
        t.Fatalf("expected the story cleared too, got %v", err)
    }

    fixture.database.Exec("UPDATE chats SET context_size = 8000 WHERE id = ?", fixture.chat.ID)
    if again, err := fixture.refreshScene(); err != nil || again.Scene.Story != "Again." {
        t.Fatalf("expected a fresh start, got %v", err)
    }

    if request := fixture.provider.requests[2]; strings.Contains(request, "message 10\n") || !strings.Contains(request, "message 24\n") {
        t.Fatal("expected at most half of a small context")
    }
}

func TestOffScreen_DropsPeopleTheStoryNeverNamed(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    fixture.database.Exec("UPDATE chat_messages SET content = 'Someone controls the magma, says Nira. The academy shakes.' WHERE id = ?", fixture.messages[3].ID)
    fixture.provider.replies = []string{`{"place":"Yard","story":"The ground broke.","people":[{"name":"Circe"}],"off_screen":[{"name":"Magma controller"},{"name":"Head of the academy"},{"name":"Nira Grey"}]}`}
    message, err := fixture.refreshScene()
    if err != nil || len(message.Scene.OffScreen) != 1 || message.Scene.OffScreen[0].Name != "Nira Grey" {
        t.Fatalf("expected only the person the story named, got %+v (%v)", message.Scene, err)
    }

    if request := fixture.provider.requests[0]; strings.Index(request, "Now write the JSON.") < strings.Index(request, "The academy shakes.") {
        t.Fatal("expected the reminder after the messages")
    }
}

func TestOffScreen_MovesPeopleOnWhoStayTooLong(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    fixture.database.Exec("UPDATE chat_messages SET content = 'Talia runs to the infirmary.' WHERE id = ?", fixture.messages[3].ID)
    stuck := `{"place":"Cellar","story":"The ground broke.","off_screen":[{"name":"Talia","place":"Infirmary corridor","doing":"holds the ceiling"}]}`
    reworded := strings.Replace(strings.Replace(stuck, "Infirmary corridor", "Corridor of the infirmary", 1), "holds the ceiling", "wakes the guard", 1)
    repeated := `{"place":"Cellar","story":"The ground broke.","off_screen":[{"name":"Talia","place":"The south dormitory","doing":"holds up the ceiling"}]}`
    moved := strings.Replace(reworded, "Corridor of the infirmary", "North gate", 1)
    fixture.provider.replies = []string{stuck, reworded, stuck, repeated, moved}
    refresh := func() model.OffScreenPerson {
        message, err := fixture.refreshScene()
        if err != nil || len(message.Scene.OffScreen) != 1 {
            t.Fatalf("expected Talia off screen, got %+v (%v)", message.Scene, err)
        }

        return message.Scene.OffScreen[0]
    }

    next := func(content string) {
        for _, message := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: content}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Nira nods."}} {
            if err := fixture.repositories.Chat.AddMessage(ctx, &message); err != nil {
                t.Fatalf("expected a message, got %v", err)
            }
        }
    }

    refresh()
    next("I look around.")
    if person := refresh(); person.Stayed != 1 || len(fixture.provider.requests) != 2 {
        t.Fatalf("expected one repeated place counted without another request, got %+v and %d requests", person, len(fixture.provider.requests))
    }

    request := fixture.provider.requests[1]
    if earlier, latest := strings.Index(request, "Talia runs to the infirmary."), strings.Index(request, "I look around."); earlier < strings.Index(request, "The reply that the previous status describes.") || latest < strings.Index(request, "New messages, oldest first") || earlier > latest || strings.Contains(request, "Talia: the same place") {
        t.Fatal("expected the old scene kept apart from the new messages, and nobody named yet")
    }

    next("I open the door.")
    if person := refresh(); person.Stayed != 2 || len(fixture.provider.requests) != 3 || !strings.Contains(fixture.provider.requests[2], "Talia: the same place") {
        t.Fatalf("expected her named in the reminder and no second request, got %+v and %d requests", person, len(fixture.provider.requests))
    }

    next("I go in.")
    if person := refresh(); person.Place != "North gate" || person.Stayed != 0 || len(fixture.provider.requests) != 5 || !strings.Contains(fixture.provider.requests[4], "not good enough for Talia") {
        t.Fatalf("expected a repeated task without a plan asked about again, got %+v and %d requests", person, len(fixture.provider.requests))
    }
}

func TestOffScreen_NobodyStaysStuckWhileTheUserSitsStill(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    fixture.database.Exec("UPDATE chat_messages SET content = 'Talia and Damon leave the canteen.' WHERE id = ?", fixture.messages[3].ID)
    stubborn := `{"place":"Canteen","story":"They ate.","off_screen":[{"name":"Talia","place":"Library","doing":"reads the old map","next":"follows the map to the cellar"},{"name":"Damon","place":"Yard","doing":"trains alone","next":"asks the smith about a blade"}]}`
    forgetful := `{"place":"Canteen","story":"They ate.","off_screen":[{"name":"Talia","place":"Library","doing":"steals the key"}]}`
    for range 22 {
        fixture.provider.replies = append(fixture.provider.replies, stubborn)
    }

    before := map[string]string{}
    for turn := range 10 {
        message, err := fixture.refreshScene()
        if err != nil || len(message.Scene.OffScreen) != 2 {
            t.Fatalf("expected two people off screen in turn %d, got %+v (%v)", turn, message.Scene, err)
        }

        for _, person := range message.Scene.OffScreen {
            if person.Doing == "" || person.Doing == before[person.Name] {
                t.Fatalf("expected %s to have moved on in turn %d, still %q", person.Name, turn, person.Doing)
            }

            before[person.Name] = person.Doing
        }

        for _, next := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "I eat."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Nira eats."}} {
            if err := fixture.repositories.Chat.AddMessage(ctx, &next); err != nil {
                t.Fatalf("expected a message, got %v", err)
            }
        }
    }

    asked := len(fixture.provider.requests)
    fixture.provider.replies = append(fixture.provider.replies[:asked:asked], forgetful, forgetful)
    message, err := fixture.refreshScene()
    if err != nil || len(message.Scene.OffScreen) != 1 || len(fixture.provider.requests) != asked+2 || !strings.Contains(fixture.provider.requests[asked+1], "not good enough for Damon") {
        t.Fatalf("expected Damon asked about once and then let go, got %+v (%v)", message.Scene, err)
    }
}

func TestOffScreen_PlansReplaceASecondRequest(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    enabled := true
    if _, err := fixture.services.Settings.Update(ctx, fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    fixture.database.Exec("UPDATE chat_messages SET content = 'Talia and Damon leave.' WHERE id = ?", fixture.messages[3].ID)
    fixture.provider.replies = []string{
        `{"place":"Canteen","story":"They ate.","off_screen":[{"name":"Talia","doing":"reads the old map","next":"follows the map to the cellar"},{"name":"Damon","doing":"trains alone","next":"asks the smith about a blade"}]}`,
        `{"place":"Canteen","story":"They ate.","off_screen":[{"name":"Talia","doing":"reads the old map","next":"hides the key"}]}`,
        `{"place":"Canteen","story":"They ate.","off_screen":[{"name":"Talia","doing":"writes a letter","next":"sends it"}]}`,
    }
    var notes [][]model.OffScreenPerson
    for range fixture.provider.replies {
        message, err := fixture.refreshScene()
        if err != nil {
            t.Fatalf("expected notes, got %v", err)
        }

        notes = append(notes, message.Scene.OffScreen)
        for _, next := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "I eat."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Nira eats."}} {
            if err := fixture.repositories.Chat.AddMessage(ctx, &next); err != nil {
                t.Fatalf("expected a message, got %v", err)
            }
        }
    }

    if second := notes[1]; len(second) != 2 || second[0].Doing != "follows the map to the cellar" || second[0].Next != "hides the key" || second[1].Doing != "asks the smith about a blade" || second[1].Recent != "trains alone" {
        t.Fatalf("expected both to follow their plans, got %+v", second)
    }

    if len(notes[2]) != 1 || len(fixture.provider.requests) != 3 {
        t.Fatalf("expected Damon gone after two absences and three requests, got %+v and %d", notes[2], len(fixture.provider.requests))
    }
}

func TestScene_KeepsALateAnswer(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies, fixture.provider.delay = []string{arcadeScene}, 400*time.Millisecond
    failed := make(chan error, 1)
    go func() {
        _, err := fixture.refreshScene()
        failed <- err
    }()

    time.Sleep(150 * time.Millisecond)
    for _, message := range []model.ChatMessage{{ChatID: fixture.chat.ID, Role: model.RoleUser, Content: "Quick."}, {ChatID: fixture.chat.ID, Role: model.RoleAssistant, Content: "Too quick."}} {
        if err := fixture.repositories.Chat.AddMessage(ctx, &message); err != nil {
            t.Fatalf("expected a message, got %v", err)
        }
    }

    if err := <-failed; err != nil {
        t.Fatalf("expected the late answer kept, got %v", err)
    }

    described, _, _ := fixture.repositories.Chat.FindMessage(ctx, fixture.chat.ID, fixture.messages[3].ID)
    last, _, _ := fixture.repositories.Chat.LastMessage(ctx, fixture.chat.ID)
    if described.Scene == nil || last.Scene != nil {
        t.Fatalf("expected the scene on the reply it describes, got %+v and %+v", described.Scene, last.Scene)
    }
}

func TestScene_DoesNotThinkUnlessTheProviderInsists(t *testing.T) {
    fixture := newSceneFixture(t, 4)
    fixture.provider.replies, fixture.provider.refuseEffort = []string{"", arcadeScene}, true
    if message, err := fixture.refreshScene(); err != nil || message.Scene == nil {
        t.Fatalf("expected a scene from the retry, got %v", err)
    }

    if efforts := fixture.provider.efforts; len(efforts) != 2 || efforts[0] != "none" || efforts[1] != "" {
        t.Fatalf("expected thinking off first and left alone after a refusal, got %q", efforts)
    }
}
