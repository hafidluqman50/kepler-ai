package agent

// Owns: the scene right after a reply, and what that reply changes for people off screen.
// Does not own: their notes themselves (scene_service.go), when this runs (service/chat/chat_scene_turn_service.go).

import (
    "cmp"
    "context"
    "encoding/json"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "slices"
    "strings"
)

func SettleScene(ctx context.Context, replyModel external.ReplyModel, request SceneRequest, notes model.Scene) (*model.Scene, model.TokenUsage, error) {
    previous := "(none)"
    if request.Previous != nil {
        raw, err := json.Marshal(model.Scene{Place: request.Previous.Place, Time: request.Previous.Time, Mood: request.Previous.Mood, People: request.Previous.People})
        if err != nil {
            return nil, model.TokenUsage{}, err
        }

        previous = string(raw)
    }

    var offScreen strings.Builder
    for _, person := range notes.OffScreen {
        offScreen.WriteString("- " + person.Name + "; at: " + person.Place + "; now: " + cmp.Or(person.Doing, person.Reaction) + "\n")
    }

    text, usage, err := generateMemory(ctx, replyModel, ScenePrompt+"\n\n"+SettlePrompt,
        "Previous status:\n"+previous+"\n\nPeople off screen:\n"+orNone(offScreen.String())+
            "\n\nThe user's own character: "+request.UserName+
            "\n\nNewest messages, oldest first:\n"+spokenLines(request.Messages, request.CharName, request.UserName)+languageReminder(request), replyModel.WithoutThinking()...)
    if err != nil {
        return nil, usage, err
    }

    scene := ParseScene(text, request.UserName)
    if scene == nil {
        return nil, usage, nil
    }

    var answer struct {
        Changes []model.OffScreenPerson `json:"changes"`
    }

    if err := json.Unmarshal(jsonObject(text), &answer); err != nil {
        answer.Changes = nil
    }

    changes := knownPeople(readOffScreen(answer.Changes, scene.People, request.UserName), sceneSources(request))
    scene.Story = notes.Story
    scene.OffScreen = settledPeople(scene, notes, request.Previous, changes)
    return scene, usage, nil
}

func settledPeople(scene *model.Scene, notes model.Scene, previous *model.Scene, changes []model.OffScreenPerson) []model.OffScreenPerson {
    people := slices.DeleteFunc(slices.Clone(notes.OffScreen), func(person model.OffScreenPerson) bool { return isPresent(scene, person.Name) })
    for _, change := range changes {
        index := slices.IndexFunc(people, func(person model.OffScreenPerson) bool { return samePerson(person.Name, change.Name) })
        if index < 0 {
            people = append(people, change)
            continue
        }

        person := &people[index]
        if change.Doing != "" && !mostlySame(person.Doing, change.Doing) {
            person.Recent, person.Doing = cmp.Or(person.Doing, person.Recent), change.Doing
        }

        person.Reaction, person.Place = cmp.Or(change.Reaction, person.Reaction), cmp.Or(change.Place, person.Place)
        person.Next, person.Goal = cmp.Or(change.Next, person.Next), cmp.Or(change.Goal, person.Goal)
        person.Coming = person.Coming || change.Coming
    }

    if previous != nil {
        for _, before := range previous.OffScreen {
            listed := slices.ContainsFunc(people, func(person model.OffScreenPerson) bool { return samePerson(person.Name, before.Name) })
            if !listed && isPresent(&notes, before.Name) && !isPresent(scene, before.Name) {
                people = append(people, before)
            }
        }
    }

    return people[:min(len(people), maxOffScreen)]
}
