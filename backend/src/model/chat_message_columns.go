package model

import (
    "database/sql/driver"
    "encoding/json"
    "errors"
)

const MaxSwipes = 20

type Swipe struct {
    Content string `json:"content"`
    Reasoning string `json:"reasoning"`
    Truncated bool `json:"truncated"`
    Tools ToolActivities `json:"tools,omitempty"`
    Usage TokenUsage `json:"usage"`
    Scene *Scene `json:"scene,omitempty"`
}

type ScenePerson struct {
    Name string `json:"name"`
    State string `json:"state"`
    Feeling string `json:"feeling"`
}

type OffScreenPerson struct {
    Name string `json:"name"`
    Place string `json:"place"`
    Reaction string `json:"reaction,omitempty"`
    Doing string `json:"doing"`
    Next string `json:"next,omitempty"`
    Recent string `json:"recent"`
    News string `json:"news"`
    Goal string `json:"goal"`
    Coming bool `json:"coming"`
    Stayed int `json:"stayed,omitempty"`
    Missed bool `json:"missed,omitempty"`
}

type Scene struct {
    Place string `json:"place"`
    Time string `json:"time"`
    Mood string `json:"mood"`
    People []ScenePerson `json:"people"`
    Suggestions []string `json:"suggestions,omitempty"`
    OffScreen []OffScreenPerson `json:"off_screen,omitempty"`
    Story string `json:"story,omitempty"`
}

func (scene Scene) Value() (driver.Value, error) {
    raw, err := json.Marshal(scene)
    return string(raw), err
}

func (scene *Scene) Scan(source any) error {
    raw, err := jsonColumn(source, "scene")
    if err != nil || raw == nil {
        return err
    }

    return json.Unmarshal(raw, scene)
}

type Swipes []Swipe

func (swipes Swipes) Value() (driver.Value, error) {
    if swipes == nil {
        swipes = Swipes{}
    }

    raw, err := json.Marshal([]Swipe(swipes))
    return string(raw), err
}

func (swipes *Swipes) Scan(source any) error {
    raw, err := jsonColumn(source, "swipes")
    if err != nil || raw == nil {
        *swipes = Swipes{}
        return err
    }

    return json.Unmarshal(raw, (*[]Swipe)(swipes))
}

type Images []string

func (images Images) Value() (driver.Value, error) {
    if images == nil {
        images = Images{}
    }

    raw, err := json.Marshal([]string(images))
    return string(raw), err
}

func (images *Images) Scan(source any) error {
    raw, err := jsonColumn(source, "images")
    if err != nil || raw == nil {
        *images = Images{}
        return err
    }

    return json.Unmarshal(raw, (*[]string)(images))
}

const (
    ToolRunning = "running"
    ToolDone = "done"
    ToolFailed = "failed"
)

type ToolSource struct {
    Title string `json:"title"`
    URL string `json:"url"`
}

type ToolActivity struct {
    ID string `json:"id"`
    Name string `json:"name"`
    Query string `json:"query,omitempty"`
    URL string `json:"url,omitempty"`
    Status string `json:"status"`
    Sources []ToolSource `json:"sources,omitempty"`
    Error string `json:"error,omitempty"`
}

type ToolActivities []ToolActivity

func (activities ToolActivities) Value() (driver.Value, error) {
    if activities == nil {
        activities = ToolActivities{}
    }

    raw, err := json.Marshal([]ToolActivity(activities))
    return string(raw), err
}

func (activities *ToolActivities) Scan(source any) error {
    raw, err := jsonColumn(source, "tools")
    if err != nil || raw == nil {
        *activities = ToolActivities{}
        return err
    }

    return json.Unmarshal(raw, (*[]ToolActivity)(activities))
}

type TokenUsage struct {
    Input int `json:"input"`
    Cached int `json:"cached"`
    Output int `json:"output"`
    Reasoning int `json:"reasoning"`
    Context int `json:"context"`
    Calls int `json:"calls,omitempty"`
    Estimated bool `json:"estimated,omitempty"`
}

func (usage TokenUsage) Add(other TokenUsage) TokenUsage {
    return TokenUsage{
        Input: usage.Input + other.Input, Cached: usage.Cached + other.Cached,
        Output: usage.Output + other.Output, Reasoning: usage.Reasoning + other.Reasoning,
        Context: other.Context, Calls: usage.Calls + other.Calls, Estimated: usage.Estimated || other.Estimated,
    }
}

func (usage TokenUsage) Value() (driver.Value, error) {
    raw, err := json.Marshal(usage)
    return string(raw), err
}

func (usage *TokenUsage) Scan(source any) error {
    raw, err := jsonColumn(source, "usage")
    if err != nil || raw == nil {
        *usage = TokenUsage{}
        return err
    }

    return json.Unmarshal(raw, usage)
}

func jsonColumn(source any, column string) ([]byte, error) {
    switch value := source.(type) {
    case nil:
        return nil, nil
    case []byte:
        return value, nil
    case string:
        return []byte(value), nil
    }

    return nil, errors.New(column + ": unsupported type")
}
