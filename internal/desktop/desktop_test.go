package desktop

import (
	"strings"
	"testing"
)

func TestCleanAndQuote(t *testing.T) {
	if got := Clean("a\nb\x1b[31m\u2028c\u2029\u009bd\x7f"); got != "a b [31m c  d" {
		t.Fatalf("clean %q", got)
	}
	if got := Clean(strings.Repeat("가", 300)); len([]rune(got)) != maxText {
		t.Fatalf("length %d", len([]rune(got)))
	}
	if got := appleScriptString(`say "hi" \ now` + "\n"); got != `"say \"hi\" \\ now"` {
		t.Fatalf("quote %s", got)
	}
}
