package scriptrequest

import (
    scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"

    "github.com/gin-gonic/gin"
)

type EntryBody struct {
    Title string `json:"title"`
    Keys []string `json:"keys"`
    Content string `json:"content"`
    AlwaysActive bool `json:"always_active"`
    Enabled *bool `json:"enabled"`
    Priority int `json:"priority"`
}

type ScriptRequest struct {
    Name string `json:"name"`
    Kind string `json:"kind"`
    Theme string `json:"theme"`
    Description string `json:"description"`
    ImageURL *string `json:"image_url"`
    MessageDepth int `json:"message_depth"`
    LorePlacement string `json:"lore_placement"`
    InsertDepth *int `json:"insert_depth"`
    Code string `json:"code"`
    IsPublic bool `json:"is_public"`
    Entries []EntryBody `json:"entries"`
}

func NewScriptRequest(ginContext *gin.Context) (ScriptRequest, error) {
    var body ScriptRequest
    err := ginContext.ShouldBindJSON(&body)
    return body, err
}

func (body ScriptRequest) Input() scriptsvc.SaveInput {
    entries := make([]scriptsvc.EntryInput, len(body.Entries))
    for index, entry := range body.Entries {
        entries[index] = scriptsvc.EntryInput(entry)
    }

    return scriptsvc.SaveInput{
        Name: body.Name,
        Kind: body.Kind,
        Theme: body.Theme,
        Description: body.Description,
        ImageURL: body.ImageURL,
        MessageDepth: body.MessageDepth,
        LorePlacement: body.LorePlacement,
        InsertDepth: body.InsertDepth,
        Code: body.Code,
        IsPublic: body.IsPublic,
        Entries: entries,
    }
}
