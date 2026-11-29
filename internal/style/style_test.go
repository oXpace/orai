package style

import (
	"bytes"
	"io"
	"testing"
)

// 시나리오: 터미널에서만 색을 쓴다
func TestColorOnlyInATerminalWithoutNoColor(t *testing.T) {
	saved := Terminal
	t.Cleanup(func() { Terminal = saved })
	var buf bytes.Buffer
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if Enabled(&buf) {
		t.Fatal("a buffer is not a terminal")
	}
	Terminal = func(io.Writer) bool { return true }
	if !Enabled(&buf) || Paint(true, Green, "ok") != "\x1b[32mok\x1b[0m" {
		t.Fatal("a terminal gets color")
	}
	t.Setenv("NO_COLOR", "1")
	if Enabled(&buf) {
		t.Fatal("NO_COLOR turns color off")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if Enabled(&buf) {
		t.Fatal("TERM=dumb turns color off")
	}
	if Paint(false, Green, "ok") != "ok" {
		t.Fatal("off means plain")
	}
}
