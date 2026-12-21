package charactersvc_test

import (
    charactersvc "github.com/hafidluqman50/keplerai-backend/src/service/character"
    "reflect"
    "strings"
    "testing"
)

func TestParseTags_SplitsTrimsAndCaps(t *testing.T) {
    got := charactersvc.ParseTags("Fantasy, romance ,,", "fantasy", "  Slice   of life ")
    want := []string{"Fantasy", "romance", "Slice of life"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("expected %q, got %q", want, got)
    }

    if count := len(charactersvc.ParseTags(strings.Repeat("a,", 5) + "b,c,d,e,f,g,h,i,j,k,l,m")); count != charactersvc.MaxFilterTags {
        t.Fatalf("expected at most 10 tags, got %d", count)
    }

    if got := charactersvc.ParseTags(); got != nil {
        t.Fatalf("expected no tags, got %q", got)
    }
}

func TestNormalizeQuery_TrimsAndCaps(t *testing.T) {
    if got := charactersvc.NormalizeQuery("  ava \n  the   princess "); got != "ava the princess" {
        t.Fatalf("expected the query trimmed, got %q", got)
    }

    if got := []rune(charactersvc.NormalizeQuery(strings.Repeat("é", 150))); len(got) != 100 {
        t.Fatalf("expected at most 100 runes, got %d", len(got))
    }
}
