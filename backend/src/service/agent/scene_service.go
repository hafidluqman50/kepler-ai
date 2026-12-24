package agent

// Owns: asking the model for the scene status and reading its answer.
// Does not own: when it is written and where it is stored (service/chat/chat_scene_service.go).

import (
    "cmp"
    "context"
    "encoding/json"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "slices"
    "strings"
    "unicode"
)

const (
    maxScenePeople = 6
    maxSceneRunes = 120
    maxSuggestions = 3
    maxOffScreen = 5
    maxDefinitionRunes = 16000
    maxStoryRunes = 1500
)

type SceneRequest struct {
    Previous *model.Scene
    Messages []model.ChatMessage
    CharName string
    UserName string
    Definition string
    Memory string
}

func WriteScene(ctx context.Context, replyModel external.ReplyModel, request SceneRequest) (*model.Scene, model.TokenUsage, error) {
    definition := fill(request.Definition, request.CharName, request.UserName)
    spoken := spokenLines(request.Messages, request.CharName, request.UserName)
    sources := definition + "\n" + request.Memory + "\n" + spoken
    if request.Previous != nil {
        sources += "\n" + request.Previous.Story
    }

    previous := "(none)"
    if request.Previous != nil {
        status := *request.Previous
        status.Suggestions = nil
        if request.Definition == "" {
            status.OffScreen, status.Story = nil, ""
        } else if status.Story == "" {
            status.OffScreen = nil
        }

        status.OffScreen = knownPeople(status.OffScreen, sources)
        for index := range status.OffScreen {
            person := &status.OffScreen[index]
            if latest := cmp.Or(person.Reaction, person.Doing); latest != "" {
                person.Recent, person.Reaction, person.Doing = latest, "", ""
            }
        }

        raw, err := json.Marshal(status)
        if err != nil {
            return nil, model.TokenUsage{}, err
        }

        previous = string(raw)
    }

    instruction, card, reminder := ScenePrompt, "", ""
    if request.Definition != "" {
        cardText := []rune(definition)
        instruction += "\n\n" + OffScreenPrompt
        card = "Character card:\n" + string(cardText[:min(len(cardText), maxDefinitionRunes)]) + "\n\nMemory of earlier parts:\n" + orNone(request.Memory) + "\n\n"
        reminder = "\n\n" + OffScreenReminder
    }

    text, usage, err := generateMemory(ctx, replyModel, instruction,
        card+"Previous status:\n"+previous+"\n\nThe user's own character: "+request.UserName+
            "\n\nMessages, oldest first:\n"+spoken+reminder)
    if err != nil {
        return nil, model.TokenUsage{}, err
    }

    scene := ParseScene(text, request.UserName)
    if scene == nil {
        return nil, usage, nil
    }

    if request.Definition == "" {
        scene.OffScreen, scene.Story = nil, ""
    } else if scene.Story == "" && request.Previous != nil {
        scene.Story = request.Previous.Story
    }

    scene.OffScreen = knownPeople(scene.OffScreen, sources)
    return scene, usage, nil
}

func knownPeople(people []model.OffScreenPerson, sources string) []model.OffScreenPerson {
    lowered := strings.ToLower(sources)
    words := strings.FieldsFunc(sources, func(letter rune) bool { return !unicode.IsLetter(letter) && !unicode.IsDigit(letter) })
    var known []model.OffScreenPerson
    for _, person := range people {
        firstWord, _, _ := strings.Cut(strings.TrimSpace(person.Name), " ")
        if strings.Contains(lowered, strings.ToLower(person.Name)) || slices.Contains(words, firstWord) {
            known = append(known, person)
        }
    }

    return known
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

    scene = model.Scene{Place: clipSceneText(scene.Place), Time: clipSceneText(scene.Time), Mood: clipSceneText(scene.Mood), People: people, Suggestions: readSuggestions(scene.Suggestions), OffScreen: readOffScreen(scene.OffScreen, people, userName), Story: clipText(scene.Story, maxStoryRunes)}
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

func readOffScreen(offScreen []model.OffScreenPerson, present []model.ScenePerson, userName string) []model.OffScreenPerson {
    taken := []string{userName}
    for _, person := range present {
        taken = append(taken, person.Name)
    }

    var kept []model.OffScreenPerson
    for _, person := range offScreen {
        person.Name = clipSceneText(person.Name)
        if person.Name == "" || len(kept) == maxOffScreen || slices.ContainsFunc(taken, func(name string) bool { return samePerson(name, person.Name) }) {
            continue
        }

        taken = append(taken, person.Name)
        for _, field := range []*string{&person.Place, &person.Reaction, &person.Doing, &person.Recent, &person.News, &person.Goal} {
            *field = clipSceneText(*field)
        }

        kept = append(kept, person)
    }

    return kept
}

func samePerson(first, second string) bool {
    first, second = strings.ToLower(strings.TrimSpace(first)), strings.ToLower(strings.TrimSpace(second))
    return first == second || (first != "" && second != "" && (strings.HasPrefix(first, second+" ") || strings.HasPrefix(second, first+" ")))
}

func offScreenText(history []HistoryMessage) string {
    for index := len(history) - 1; index >= 0; index-- {
        if history[index].Scene == nil {
            continue
        }

        if len(history[index].Scene.OffScreen) == 0 {
            return ""
        }

        var lines strings.Builder
        for _, person := range history[index].Scene.OffScreen {
            lines.WriteString("\n- " + person.Name)
            if person.Coming {
                lines.WriteString(" (on the way)")
            }

            for _, detail := range []struct{ label, text string }{{"at", person.Place}, {"reacting", person.Reaction}, {"now", person.Doing}, {"just before", person.Recent}, {"news to tell", person.News}, {"wants", person.Goal}} {
                if detail.text != "" {
                    lines.WriteString("; " + detail.label + ": " + detail.text)
                }
            }
        }

        return "[Off screen]\n" + OffScreenGuidance + lines.String()
    }

    return ""
}

func clipSceneText(text string) string {
    return clipText(text, maxSceneRunes)
}

func clipText(text string, limit int) string {
    text = strings.Join(strings.Fields(text), " ")
    if runes := []rune(text); len(runes) > limit {
        return strings.TrimSpace(string(runes[:limit-1])) + "…"
    }

    return text
}
