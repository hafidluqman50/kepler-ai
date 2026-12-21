package promptsvc_test

import (
    promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"
    "strings"
    "testing"
)

func TestValidate_RequiresTitleAndContent(t *testing.T) {
    cases := []struct {
        in promptsvc.SaveInput
        ok bool
    }{
        {promptsvc.SaveInput{Title: " Uchiha ", Content: " be a narrator "}, true},
        {promptsvc.SaveInput{Title: "", Content: "x"}, false},
        {promptsvc.SaveInput{Title: "t", Content: "   "}, false},
        {promptsvc.SaveInput{Title: strings.Repeat("a", promptsvc.MaxTitle+1), Content: "x"}, false},
        {promptsvc.SaveInput{Title: "t", Content: strings.Repeat("é", promptsvc.MaxContent)}, true},
        {promptsvc.SaveInput{Title: "t", Content: strings.Repeat("é", promptsvc.MaxContent+1)}, false},
    }

    for caseIndex, testCase := range cases {
        title, _, err := promptsvc.Validate(testCase.in)
        if (err == nil) != testCase.ok {
            t.Errorf("expected case %d ok=%v, got error %v", caseIndex, testCase.ok, err)
        }

        if testCase.ok && title != strings.TrimSpace(testCase.in.Title) {
            t.Errorf("expected case %d title trimmed, got %q", caseIndex, title)
        }
    }
}
