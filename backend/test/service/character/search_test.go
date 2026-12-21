package charactersvc_test

import (
	"reflect"
	"strings"
	"testing"

	charactersvc "github.com/hafidluqman50/keplerai-backend/src/service/character"
)

func TestParseTags(t *testing.T) {
	got := charactersvc.ParseTags("Fantasy, romance ,,", "fantasy", "  Slice   of life ")
	want := []string{"Fantasy", "romance", "Slice of life"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if n := len(charactersvc.ParseTags(strings.Repeat("a,", 5) + "b,c,d,e,f,g,h,i,j,k,l,m")); n != charactersvc.MaxFilterTags {
		t.Fatalf("cap: got %d tags", n)
	}
	if got := charactersvc.ParseTags(); got != nil {
		t.Fatalf("no input: %q", got)
	}
}

func TestNormalizeQuery(t *testing.T) {
	if got := charactersvc.NormalizeQuery("  ava \n  the   princess "); got != "ava the princess" {
		t.Fatalf("got %q", got)
	}
	if got := []rune(charactersvc.NormalizeQuery(strings.Repeat("é", 150))); len(got) != 100 {
		t.Fatalf("cap: %d runes", len(got))
	}
}
