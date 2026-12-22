package characterrequest

import (
    charactersvc "github.com/hafidluqman50/keplerai-backend/src/service/character"

    "github.com/gin-gonic/gin"
)

type GreetingBody struct {
    Content string `json:"content"`
}

type CharacterRequest struct {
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
    Greetings []GreetingBody `json:"greetings"`
    ScriptIDs []int64 `json:"script_ids"`
}

func NewCharacterRequest(ginContext *gin.Context) (CharacterRequest, error) {
    var body CharacterRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body CharacterRequest) Input() charactersvc.SaveInput {
    greetings := make([]charactersvc.GreetingInput, len(body.Greetings))
    for index, greeting := range body.Greetings {
        greetings[index] = charactersvc.GreetingInput(greeting)
    }

    return charactersvc.SaveInput{
        Name: body.Name,
        ChatName: body.ChatName,
        ContentRating: body.ContentRating,
        Tagline: body.Tagline,
        DescriptionMD: body.DescriptionMD,
        Personality: body.Personality,
        Scenario: body.Scenario,
        ExampleDialogue: body.ExampleDialogue,
        AvatarURL: body.AvatarURL,
        CoverURL: body.CoverURL,
        Tags: body.Tags,
        IsPublic: body.IsPublic,
        DefinitionVisible: body.DefinitionVisible,
        Greetings: greetings,
        ScriptIDs: body.ScriptIDs,
    }
}
