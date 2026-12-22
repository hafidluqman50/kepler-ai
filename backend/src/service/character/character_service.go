package charactersvc

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"
    "net/http"
    "strings"
)

type CharacterService struct {
    Characters *repository.CharacterRepository
    Scripts *repository.ScriptRepository
    Transactions *repository.Transactions
}

const maxScripts = 20

type GreetingInput struct {
    Content string `json:"content"`
}

type SaveInput struct {
    Name string `json:"name"`
    ChatName string `json:"chat_name"`
    ContentRating string `json:"content_rating"`
    Tagline string `json:"tagline"`
    DescriptionMD string `json:"description_md"`
    Personality string `json:"personality"`
    Scenario string `json:"scenario"`
    ExampleDialogue string `json:"example_dialogue"`
    AvatarURL *string `json:"avatar_url"`
    CoverURL *string `json:"cover_url"`
    Tags []string `json:"tags"`
    IsPublic bool `json:"is_public"`
    DefinitionVisible bool `json:"definition_visible"`
    Greetings []GreetingInput `json:"greetings"`
    ScriptIDs []int64 `json:"script_ids"`
}

func (service *CharacterService) ListPublic(ctx context.Context, filter repository.CharacterFilter) ([]model.Character, error) {
    filter.Query = NormalizeQuery(filter.Query)
    filter.Tags = ParseTags(filter.Tags...)
    return service.Characters.ListPublic(ctx, filter)
}

func (service *CharacterService) PublicTags(ctx context.Context, includeLimitless bool, limit int) ([]repository.TagCount, error) {
    return service.Characters.PublicTags(ctx, includeLimitless, limit)
}

func (service *CharacterService) ListMine(ctx context.Context, userID int64) ([]model.Character, error) {
    return service.Characters.ListByCreator(ctx, userID)
}

func (service *CharacterService) Get(ctx context.Context, viewerID int64, id string) (model.Character, error) {
    character, ok, err := service.Characters.FindWithDefinition(ctx, id)
    if err != nil {
        return model.Character{}, err
    }

    owner := viewerID != 0 && character.CreatorID == viewerID
    if !ok || (!character.IsPublic && !owner) {
        return model.Character{}, &apperr.AppError{Message: "character: not found", StatusCode: http.StatusNotFound}
    }

    if !owner && !character.DefinitionVisible {
        character.Personality, character.Scenario, character.ExampleDialogue = "", "", ""
    }

    scripts, err := service.Scripts.ForCharacter(ctx, character.ID)
    if err != nil {
        return model.Character{}, err
    }

    character.Scripts = scriptsvc.RedactFor(viewerID, scripts)
    return character, nil
}

func (service *CharacterService) Save(ctx context.Context, userID int64, id string, input SaveInput) (model.Character, error) {
    if err := validate(input); err != nil {
        return model.Character{}, err
    }

    character := model.Character{CreatorID: userID}
    var attached []int64
    if id != "" {
        existing, ok, err := service.Characters.FindWithDefinition(ctx, id)
        if err != nil {
            return model.Character{}, err
        }

        if !ok {
            return model.Character{}, &apperr.AppError{Message: "character: not found", StatusCode: http.StatusNotFound}
        }

        if existing.CreatorID != userID {
            return model.Character{}, &apperr.AppError{Message: "character: forbidden", StatusCode: http.StatusForbidden}
        }

        character = existing
        if attached, err = service.Characters.ScriptIDs(ctx, id); err != nil {
            return model.Character{}, err
        }
    }

    scriptIDs, err := service.checkScripts(ctx, userID, input.ScriptIDs, attached)
    if err != nil {
        return model.Character{}, err
    }

    character.Name, character.ChatName, character.Tagline = strings.TrimSpace(input.Name), strings.TrimSpace(input.ChatName), strings.TrimSpace(input.Tagline)
    character.ContentRating = input.ContentRating
    character.DescriptionMD, character.Personality, character.Scenario, character.ExampleDialogue = input.DescriptionMD, input.Personality, input.Scenario, input.ExampleDialogue
    character.AvatarURL, character.CoverURL, character.Tags = input.AvatarURL, input.CoverURL, cleanList(input.Tags)
    character.IsPublic, character.DefinitionVisible = input.IsPublic, input.DefinitionVisible

    character.Greetings = character.Greetings[:0]
    for _, greeting := range input.Greetings {
        if strings.TrimSpace(greeting.Content) != "" {
            character.Greetings = append(character.Greetings, model.CharacterGreeting{Content: greeting.Content})
        }
    }

    if err := service.saveDefinition(ctx, &character, scriptIDs); err != nil {
        return model.Character{}, err
    }

    scripts, err := service.Scripts.ForCharacter(ctx, character.ID)
    if err != nil {
        return model.Character{}, err
    }

    character.Scripts = scriptsvc.RedactFor(userID, scripts)
    return character, nil
}

func (service *CharacterService) checkScripts(ctx context.Context, userID int64, ids, attached []int64) ([]int64, error) {
    seen := map[int64]bool{}
    output := make([]int64, 0, len(ids))
    for _, id := range ids {
        if id > 0 && !seen[id] {
            seen[id] = true
            output = append(output, id)
        }
    }

    if len(output) > maxScripts {
        return nil, &apperr.AppError{Message: "character: a character can use at most 20 scripts", StatusCode: http.StatusBadRequest}
    }

    found, err := service.Scripts.FindMany(ctx, output)
    if err != nil {
        return nil, err
    }

    had := map[int64]bool{}
    for _, id := range attached {
        had[id] = true
    }

    ok := map[int64]bool{}
    for _, script := range found {
        ok[script.ID] = script.OwnerID == userID || script.IsPublic || had[script.ID]
    }

    for _, id := range output {
        if !ok[id] {
            return nil, &apperr.AppError{Message: "character: one of the scripts does not exist or is private", StatusCode: http.StatusBadRequest}
        }
    }

    return output, nil
}

func (service *CharacterService) Delete(ctx context.Context, userID int64, id string) error {
    deleted, err := service.Characters.Delete(ctx, userID, id)
    if err != nil {
        return err
    }

    if !deleted {
        return &apperr.AppError{Message: "character: not found", StatusCode: http.StatusNotFound}
    }

    return nil
}

func (service *CharacterService) saveDefinition(ctx context.Context, character *model.Character, scriptIDs []int64) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Character.Save(ctx, character); err != nil {
            return err
        }

        if err := repositories.Character.DeleteGreetings(ctx, character.ID); err != nil {
            return err
        }

        if err := repositories.Character.DeleteScriptLinks(ctx, character.ID); err != nil {
            return err
        }

        for position := range character.Greetings {
            character.Greetings[position].ID = 0
            character.Greetings[position].CharacterID = character.ID
            character.Greetings[position].Position = position
        }

        if err := repositories.Character.CreateGreetings(ctx, character.Greetings); err != nil {
            return err
        }

        links := make([]model.CharacterScript, len(scriptIDs))
        for position, scriptID := range scriptIDs {
            links[position] = model.CharacterScript{CharacterID: character.ID, ScriptID: scriptID, Position: position}
        }

        return repositories.Character.CreateScriptLinks(ctx, links)
    })
}
