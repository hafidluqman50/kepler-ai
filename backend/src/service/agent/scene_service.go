package agent

// Owns: asking the model for the scene status and reading its answer.
// Does not own: when it is written and where it is stored (service/chat/chat_scene_service.go).

import (
    "context"
    "encoding/json"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "slices"
    "strings"
)

const (
    maxScenePeople = 6
    maxSceneRunes = 120
    maxSuggestions = 3
)

type SceneRequest struct {
    Previous *model.Scene
    Messages []model.ChatMessage
    CharName string
    UserName string
}

func WriteScene(ctx context.Context, replyModel external.ReplyModel, request SceneRequest) (*model.Scene, model.TokenUsage, error) {
    previous := "(none)"
    if request.Previous != nil {
        status := *request.Previous
        status.Suggestions = nil
        raw, err := json.Marshal(status)
        if err != nil {
            return nil, model.TokenUsage{}, err
        }

        previous = string(raw)
    }

    text, usage, err := generateMemory(ctx, replyModel, ScenePrompt,
        "Previous status:\n"+previous+"\n\nThe user's own character: "+request.UserName+
            "\n\nNewest messages:\n"+spokenLines(request.Messages, request.CharName, request.UserName))
    if err != nil {
        return nil, model.TokenUsage{}, err
    }

    return ParseScene(text, request.UserName), usage, nil
}

func ParseScene(text, userName string) *model.Scene {
    var scene model.Scene
    if raw := jsonObject(text); raw == nil || json.Unmarshal(raw, &scene) != nil {
        return nil
    }

    people := []model.ScenePerson{}
    for _, person := range scene.People {
        person.Name = clipSceneText(person.Name)
        if person.Name == "" || strings.EqualFold(person.Name, userName) || len(people) == maxScenePeople {
            continue
        }

        people = append(people, model.ScenePerson{Name: person.Name, State: clipSceneText(person.State), Feeling: clipSceneText(person.Feeling)})
    }

    scene = model.Scene{Place: clipSceneText(scene.Place), Time: clipSceneText(scene.Time), Mood: clipSceneText(scene.Mood), People: people, Suggestions: readSuggestions(scene.Suggestions)}
    if scene.Place == "" && scene.Time == "" && scene.Mood == "" && len(people) == 0 {
        return nil
    }

    return &scene
}

func readSuggestions(suggestions []string) []string {
    var kept []string
    for _, suggestion := range suggestions {
        suggestion = clipSceneText(suggestion)
        if suggestion != "" && len(kept) < maxSuggestions && !slices.Contains(kept, suggestion) {
            kept = append(kept, suggestion)
        }
    }

    return kept
}

func clipSceneText(text string) string {
    text = strings.Join(strings.Fields(text), " ")
    if runes := []rune(text); len(runes) > maxSceneRunes {
        return strings.TrimSpace(string(runes[:maxSceneRunes-1])) + "…"
    }

    return text
}
