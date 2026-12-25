package chat_test

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "strings"
    "testing"
)

const quakeNotes = `{"place":"Yard","people":[{"name":"Nira"}],"reaches":"the quake, everywhere","story":"The ground shakes.","off_screen":[{"name":"Talia","place":"Infirmary","reaction":"the ceiling cracks, she drags a bed away","doing":"carries the wounded out","next":"runs to the west tower"},{"name":"Damon","place":"Library","doing":"holds a shelf","next":"looks for Circe"}]}`

func newOffScreenFixture(t *testing.T) (compactionFixture, *int, agent.ReplyEvents) {
    t.Helper()
    fixture := newSceneFixture(t, 4)
    enabled := true
    if _, err := fixture.services.Settings.Update(context.Background(), fixture.user.ID, fixture.chat.ID, chat.SettingsInput{OffScreen: &enabled}); err != nil {
        t.Fatalf("expected off-screen life on, got %v", err)
    }

    fixture.database.Exec("UPDATE chat_messages SET content = 'Talia, Damon and Circe are with Nira.' WHERE id = ?", fixture.messages[3].ID)
    written := 0
    return fixture, &written, agent.ReplyEvents{OnDelta: func(agent.Delta) error { return nil }, OnWritten: func() error { written++; return nil }}
}

func TestReply_CarriesTheSceneAndItsOwnEvents(t *testing.T) {
    ctx := context.Background()
    fixture, written, events := newOffScreenFixture(t)
    fixture.provider.streamed = "The tower explodes. Damon stumbles into the yard and Circe runs off."
    fixture.provider.replies = []string{quakeNotes, `{"place":"Yard, by the tower","people":[{"name":"Nira"},{"name":"Damon"}],"suggestions":["Run!"],"changes":[{"name":"Talia","reaction":"the blast throws her down","doing":"crawls to the door"},{"name":"Circe","place":"South gate","doing":"rings the alarm","next":"fetches the guard"},{"name":"A stranger","doing":"laughs"},{"name":"Damon","doing":"sleeps"}]}`}
    reply, err := fixture.services.Replies.Reply(ctx, fixture.user.ID, fixture.chat.ID, chat.SendInput{Content: "An earthquake hits the academy."}, events)
    if err != nil || reply.Scene == nil || reply.Scene.Place != "Yard, by the tower" || reply.Scene.Story != "The ground shakes." || len(reply.Scene.Suggestions) != 1 {
        t.Fatalf("expected the finished reply to carry its scene, got %+v (%v)", reply.Scene, err)
    }

    if fixture.provider.notesDuringStream != 1 || len(fixture.provider.requests) != 2 || *written != 1 {
        t.Fatalf("expected the notes asked for while the reply was written, then one short request, got %d, %d and %d", fixture.provider.notesDuringStream, len(fixture.provider.requests), *written)
    }

    if notes := fixture.provider.requests[0]; !strings.Contains(notes, "An earthquake hits the academy.") || !strings.Contains(notes, "writing the answer to it at this moment") || strings.Contains(notes, "The tower explodes.") {
        t.Fatal("expected the notes written from the user's message")
    }

    people := reply.Scene.OffScreen
    if len(people) != 2 || people[0].Name != "Talia" || people[0].Reaction != "the blast throws her down" || people[0].Recent != "carries the wounded out" || people[0].Next != "runs to the west tower" || people[1].Name != "Circe" || people[1].Place != "South gate" {
        t.Fatalf("expected Talia hit by the blast, Circe followed out and Damon only in the scene, got %+v", people)
    }

    last, _, err := fixture.repositories.Chat.LastMessage(ctx, fixture.chat.ID)
    if err != nil || last.ID != reply.ID || last.Scene == nil || last.Scene.Place != reply.Scene.Place {
        t.Fatalf("expected the scene stored, got %+v (%v)", last, err)
    }

    fixture.provider.replies = append(fixture.provider.replies, quakeNotes, `{"place":"Yard","people":[{"name":"Nira"}],"changes":[]}`)
    other, err := fixture.services.Replies.Regenerate(ctx, fixture.user.ID, fixture.chat.ID, events)
    if err != nil || len(other.Swipes) != 2 || other.Scene == nil || other.Scene.Place != "Yard" || other.Swipes[0].Scene.Place != "Yard, by the tower" {
        t.Fatalf("expected the other version with its own scene, got %+v (%v)", other, err)
    }

    if notes := fixture.provider.requests[2]; strings.Contains(notes, "The tower explodes.") || strings.Contains(notes, "Yard, by the tower") {
        t.Fatal("expected another version to start from the same point of the story")
    }
}

func TestReply_ComesWithoutTheSceneWhenItFails(t *testing.T) {
    ctx := context.Background()
    fixture, _, events := newOffScreenFixture(t)
    fixture.provider.streamed, fixture.provider.fail = "She waits.", true
    reply, err := fixture.services.Replies.Reply(ctx, fixture.user.ID, fixture.chat.ID, chat.SendInput{Content: "Hey."}, events)
    if err != nil || reply.Content != "She waits." || reply.Scene != nil {
        t.Fatalf("expected the reply alone, got %+v (%v)", reply, err)
    }

    fixture.provider.fail = false
    fixture.provider.replies = []string{"", quakeNotes}
    if message, err := fixture.refreshScene(); err != nil || message.ID != reply.ID || message.Scene == nil {
        t.Fatalf("expected the scene written afterwards, got %+v (%v)", message.Scene, err)
    }
}

func TestReply_WritesAPlainSceneInOneRequest(t *testing.T) {
    ctx := context.Background()
    fixture := newSceneFixture(t, 4)
    fixture.provider.streamed = "They enter the arcade."
    fixture.provider.replies = []string{arcadeScene}
    reply, err := fixture.services.Replies.Reply(ctx, fixture.user.ID, fixture.chat.ID, chat.SendInput{Content: "Go on."}, agent.ReplyEvents{OnDelta: func(agent.Delta) error { return nil }, OnWritten: func() error { return nil }})
    if err != nil || reply.Scene == nil || reply.Role != model.RoleAssistant || len(fixture.provider.requests) != 1 || !strings.Contains(fixture.provider.requests[0], "They enter the arcade.") {
        t.Fatalf("expected one request that read the reply, got %+v (%v)", reply.Scene, err)
    }
}

func TestReply_WritesNotesInTheLanguageOfTheStory(t *testing.T) {
    ctx := context.Background()
    fixture, _, events := newOffScreenFixture(t)
    fixture.database.Exec("DELETE FROM chat_messages WHERE chat_id = ? AND id <> ?", fixture.chat.ID, fixture.messages[3].ID)
    fixture.database.Exec("UPDATE chat_messages SET role = 'assistant' WHERE id = ?", fixture.messages[3].ID)
    fixture.provider.streamed = "Langkahnya bergema di atas tanah hitam."
    settled := `{"place":"Lapangan","people":[{"name":"Nira"}],"changes":[]}`
    fixture.provider.replies = []string{quakeNotes, settled, quakeNotes, settled}
    for _, content := range []string{"Aku melihat sekeliling.", "Aku berjalan."} {
        if _, err := fixture.services.Replies.Reply(ctx, fixture.user.ID, fixture.chat.ID, chat.SendInput{Content: content}, events); err != nil {
            t.Fatalf("expected a reply, got %v", err)
        }
    }

    reply := "Langkahnya bergema di atas tanah hitam."
    for index, expected := range []string{"Aku melihat sekeliling.", reply, reply, reply} {
        _, sample, found := strings.Cut(fixture.provider.requests[index], "Use the text only to see the language:")
        if !found || !strings.Contains(sample, expected) || strings.Contains(sample, "Talia, Damon and Circe are with Nira.") {
            t.Fatalf("expected request %d to end with %q, got %q", index, expected, sample)
        }
    }
}
