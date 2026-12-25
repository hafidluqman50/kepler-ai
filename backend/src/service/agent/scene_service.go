package agent

// Owns: asking the model for the scene status and reading its answer.
// Does not own: when it is written and where it is stored (service/chat/chat_scene_service.go).

import (
    "cmp"
    "context"
    "encoding/json"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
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
    maxSampleRunes = 240
)

type SceneRequest struct {
    Previous *model.Scene
    Earlier []model.ChatMessage
    Told []model.ChatMessage
    Messages []model.ChatMessage
    Ahead bool
    CharName string
    UserName string
    Definition string
    Memory string
}

func WriteScene(ctx context.Context, replyModel external.ReplyModel, request SceneRequest) (*model.Scene, model.TokenUsage, error) {
    definition := fill(request.Definition, request.CharName, request.UserName)
    spoken := spokenLines(request.Messages, request.CharName, request.UserName)
    earlier := spokenLines(request.Earlier, request.CharName, request.UserName)
    sources := sceneSources(request)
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

            person.Stayed, person.Missed = 0, false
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
        if request.Previous != nil {
            if names := lingering(request.Previous.OffScreen, 1); len(names) > 0 {
                reminder += "\n" + strings.ReplaceAll(MoveOnReminder, "{{names}}", strings.Join(names, ", "))
            }
        }

        if request.Ahead {
            reminder = "\n\n" + AheadReminder + reminder
        }

        if earlier != "" {
            card += "Earlier messages, over and already part of the previous status:\n" + earlier
        }

        if len(request.Told) > 0 {
            card += "The reply that the previous status describes. Only its story does not know it yet:\n" + spokenLines(request.Told, request.CharName, request.UserName)
        }
    }

    question := card + "Previous status:\n" + previous + "\n\nThe user's own character: " + request.UserName +
        "\n\nNew messages, oldest first:\n" + spoken + reminder + languageReminder(request)
    text, usage, err := generateMemory(ctx, replyModel, instruction, question, replyModel.WithoutThinking()...)
    if err != nil {
        return nil, model.TokenUsage{}, err
    }

    scene := readScene(text, request, sources)
    if scene == nil {
        return nil, usage, nil
    }

    stuck := stuckPeople(scene, request.Previous)
    if len(stuck) == 0 {
        moveOn(scene, request.Previous)
        return scene, usage, nil
    }

    slog.InfoContext(ctx, "agent: people off screen asked to move on", "names", stuck)

    text, againUsage, err := generateMemory(ctx, replyModel, instruction,
        question+"\n\nYour last answer was:\n"+text+"\n\n"+strings.ReplaceAll(StillThereReminder, "{{names}}", strings.Join(stuck, ", ")), replyModel.WithoutThinking()...)
    if err != nil {
        slog.WarnContext(ctx, "agent: people off screen could not be moved on", "names", stuck, "error", err)
        moveOn(scene, request.Previous)
        return scene, usage, nil
    }

    if again := readScene(text, request, sources); again != nil && len(again.OffScreen) > 0 {
        scene = again
    }

    moveOn(scene, request.Previous)

    return scene, usage.Add(againUsage), nil
}

func languageReminder(request SceneRequest) string {
    sample := languageSample(slices.Concat(request.Earlier, request.Told, request.Messages))
    if sample == "" {
        return ""
    }

    return "\n\n" + strings.ReplaceAll(LanguageReminder, "{{sample}}", clipText(sample, maxSampleRunes))
}

func languageSample(messages []model.ChatMessage) string {
    sample, answered := "", false
    for _, message := range messages {
        if strings.TrimSpace(message.Content) == "" {
            continue
        }

        if message.Role == model.RoleUser && !answered {
            sample = message.Content
        }

        if message.Role == model.RoleAssistant && sample != "" {
            sample, answered = message.Content, true
        }
    }

    return sample
}

func sceneSources(request SceneRequest) string {
    parts := []string{fill(request.Definition, request.CharName, request.UserName), request.Memory}
    for _, messages := range [][]model.ChatMessage{request.Earlier, request.Told, request.Messages} {
        parts = append(parts, spokenLines(messages, request.CharName, request.UserName))
    }

    if request.Previous != nil {
        parts = append(parts, request.Previous.Story)
        for _, person := range request.Previous.People {
            parts = append(parts, person.Name)
        }

        for _, person := range request.Previous.OffScreen {
            parts = append(parts, person.Name)
        }
    }

    return strings.Join(parts, "\n")
}

func readScene(text string, request SceneRequest, sources string) *model.Scene {
    scene := ParseScene(text, request.UserName)
    if scene == nil {
        return nil
    }

    if request.Definition == "" {
        scene.OffScreen, scene.Story = nil, ""
        return scene
    }

    scene.OffScreen = knownPeople(scene.OffScreen, sources)
    if request.Previous == nil {
        return scene
    }

    scene.Story = cmp.Or(scene.Story, request.Previous.Story)
    for index := range scene.OffScreen {
        for _, before := range request.Previous.OffScreen {
            if samePerson(before.Name, scene.OffScreen[index].Name) && mostlySame(before.Place, scene.OffScreen[index].Place) {
                scene.OffScreen[index].Stayed = before.Stayed + 1
            }
        }
    }

    return scene
}

func stuckPeople(scene, previous *model.Scene) []string {
    if previous == nil {
        return nil
    }

    var names []string
    for _, before := range previous.OffScreen {
        index := offScreenIndex(scene, before.Name)
        gone := index < 0 && (before.Missed || isPresent(scene, before.Name))
        if before.Next == "" && !gone && (index < 0 || repeats(before, scene.OffScreen[index])) {
            names = append(names, before.Name)
        }
    }

    return names
}

func offScreenIndex(scene *model.Scene, name string) int {
    return slices.IndexFunc(scene.OffScreen, func(person model.OffScreenPerson) bool { return samePerson(name, person.Name) })
}

func isPresent(scene *model.Scene, name string) bool {
    return slices.ContainsFunc(scene.People, func(person model.ScenePerson) bool { return samePerson(name, person.Name) })
}

func repeats(before, now model.OffScreenPerson) bool {
    return now.Doing == "" || mostlySame(before.Doing, now.Doing) || mostlySame(before.Recent, now.Doing)
}

func moveOn(scene, previous *model.Scene) {
    if previous == nil {
        return
    }

    for _, before := range previous.OffScreen {
        if before.Next == "" {
            continue
        }

        index := offScreenIndex(scene, before.Name)
        if index < 0 {
            if before.Missed || isPresent(scene, before.Name) || len(scene.OffScreen) == maxOffScreen {
                continue
            }

            carried := before
            carried.Missed, carried.Reaction, carried.Doing = true, "", ""
            scene.OffScreen = append(scene.OffScreen, carried)
            index = len(scene.OffScreen) - 1
        }

        person := &scene.OffScreen[index]
        if !repeats(before, *person) {
            continue
        }

        person.Recent, person.Doing, person.Place, person.Stayed = before.Doing, before.Next, "", 0
        if mostlySame(person.Next, person.Doing) {
            person.Next = ""
        }
    }
}

func lingering(people []model.OffScreenPerson, least int) []string {
    var names []string
    for _, person := range people {
        if person.Stayed >= least {
            names = append(names, person.Name)
        }
    }

    return names
}

func mostlySame(first, second string) bool {
    shorter, longer := lowerWords(first), lowerWords(second)
    if len(shorter) > len(longer) {
        shorter, longer = longer, shorter
    }

    shared := 0
    for _, word := range shorter {
        if slices.Contains(longer, word) {
            shared++
        }
    }

    return shared*2 > len(shorter)
}

func lowerWords(text string) []string {
    return strings.FieldsFunc(strings.ToLower(text), func(letter rune) bool { return !unicode.IsLetter(letter) && !unicode.IsDigit(letter) })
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
        person.Stayed, person.Missed = 0, false
        for _, field := range []*string{&person.Place, &person.Reaction, &person.Doing, &person.Next, &person.Recent, &person.News, &person.Goal} {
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

            for _, detail := range []struct{ label, text string }{{"at", person.Place}, {"reacting", person.Reaction}, {"now", person.Doing}, {"just before", person.Recent}, {"means to", person.Next}, {"news to tell", person.News}, {"wants", person.Goal}} {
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
