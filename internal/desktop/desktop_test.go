package desktop

import (
	"os"
	"path/filepath"
	"runtime"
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

// onlyTool makes script the platform's notice tool and the only program on PATH, so a
// test never shows a real notice. "" leaves PATH empty.
func onlyTool(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if script == "" {
		return
	}
	name := map[string]string{"darwin": "osascript", "linux": "notify-send"}[runtime.GOOS]
	if name == "" {
		t.Skip("no notice tool on " + runtime.GOOS)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestANoticeIsOneCommandWithItsTextAsArguments(t *testing.T) {
	out := filepath.Join(t.TempDir(), "args")
	onlyTool(t, `for a in "$@"; do echo "$a"; done > '`+out+`'`)
	if err := Notifier()("--title", "a\n`touch x` \"b\""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want := "--\n--title\na `touch x` \"b\"\n"
	if runtime.GOOS == "darwin" {
		want = "-e\ndisplay notification \"a `touch x` \\\"b\\\"\" with title \"--title\"\n"
	}
	if string(data) != want {
		t.Fatalf("got %q, want %q", data, want)
	}
}

func TestANoticeThatCannotBeShownIsAnError(t *testing.T) {
	t.Run("no tool", func(t *testing.T) {
		onlyTool(t, "")
		show := Notifier()
		if runtime.GOOS == "darwin" { // osascript is part of macOS, so it is not looked up first
			if show == nil || show("t", "b") == nil {
				t.Fatal("a missing osascript was not reported")
			}
		} else if show != nil {
			t.Fatal("a notifier without its tool")
		}
	})
	t.Run("the tool fails", func(t *testing.T) {
		onlyTool(t, "exit 3")
		if err := Notifier()("t", "b"); err == nil || !strings.Contains(err.Error(), "exit status 3") {
			t.Fatal(err)
		}
	})
	t.Run("the tool hangs", func(t *testing.T) {
		onlyTool(t, "exec /bin/sleep 30")
		if err := Notifier()("t", "b"); err == nil || !strings.Contains(err.Error(), "did not finish") {
			t.Fatal(err)
		}
	})
}
