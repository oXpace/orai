// Package desktop shows one short desktop notice with the platform's own tool, as AMQ's
// internal/desktopnotice does (upstream v0.230.0): osascript on macOS, notify-send on
// Linux when it is installed. It imports nothing from this module.
package desktop

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode"
)

const (
	// timeout bounds one notice's child process.
	timeout = 2 * time.Second
	// maxText bounds a notice's title and body in runes.
	maxText = 240
)

// Notifier returns the platform's desktop notifier, or nil when there is none. Each
// notice is one short child process given its text as arguments, bounded by timeout and
// reaped before it returns; title and body are cleaned of control characters first.
// Tests replace it.
var Notifier = func() func(title, body string) error {
	switch runtime.GOOS {
	case "darwin":
		return func(title, body string) error {
			return run("osascript", "-e", "display notification "+appleScriptString(body)+" with title "+appleScriptString(title))
		}
	case "linux":
		path, err := exec.LookPath("notify-send")
		if err != nil {
			return nil
		}
		return func(title, body string) error { return run(path, "--", Clean(title), Clean(body)) }
	}
	return nil
}

func run(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := exec.CommandContext(ctx, name, args...).Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s did not finish within %s", name, timeout)
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Clean replaces control characters (C0, DEL, C1) and the line and paragraph separators
// with spaces and bounds the length.
func Clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
	if runes := []rune(s); len(runes) > maxText {
		s = string(runes[:maxText])
	}
	return strings.TrimSpace(s)
}

// appleScriptString renders s as one AppleScript string literal: inside the quotes only
// backslash and double quote are special, and control characters are already gone.
func appleScriptString(s string) string {
	s = Clean(s)
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
