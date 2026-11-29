package setup

import (
	"fmt"
	"io"
	"strings"

	"github.com/oXpace/orai/internal/style"
)

// A setup line is a mark, then what happened: ✓ done, - skipped or off (not a problem),
// ✗ failed. Color follows style.Enabled.

func mark(out io.Writer, symbol, color, text string) {
	fmt.Fprintf(out, "  %s %s\n", style.Paint(style.Enabled(out), color, symbol), text)
}

// stepLine prints a tool step's "name: result" line with a mark that matches its result.
func stepLine(out io.Writer, line string) {
	name, rest, found := strings.Cut(line, ": ")
	if !found {
		mark(out, "✓", style.Green, line)
		return
	}
	on := style.Enabled(out)
	text := style.Paint(on, style.Bold, name) + ": " + rest
	switch {
	case strings.Contains(rest, "failed"):
		mark(out, "✗", style.Red, text)
	case strings.HasPrefix(rest, "skipped"), strings.HasPrefix(rest, "not configured"):
		mark(out, "-", style.Dim, text)
	default:
		mark(out, "✓", style.Green, text)
	}
}
