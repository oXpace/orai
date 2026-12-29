package scaffold

import (
	"strings"
)

// WithoutBlock is withoutBlock for other packages (`orai setup --uninstall`).
func WithoutBlock(text, style string) (string, bool) { return withoutBlock(text, style) }

// withoutBlock is text with its Orai block (and the blank lines just before it) taken
// out; found is false when text has none.
func withoutBlock(text, style string) (string, bool) {
	m := Markers[style]
	prefix := strings.SplitN(m.Begin, " (", 2)[0]
	lines := splitLinesKeepEnds(text)
	start, end := -1, -1
	for i, line := range lines {
		if start < 0 && strings.HasPrefix(line, prefix) {
			start = i
		}
		if start >= 0 && strings.TrimRight(line, "\r\n") == m.End {
			end = i
			break
		}
	}
	if start < 0 || end < 0 {
		return text, false
	}
	head := strings.TrimRight(strings.Join(lines[:start], ""), " \t\r\n")
	tail := strings.Join(lines[end+1:], "")
	if head == "" {
		return strings.TrimLeft(tail, "\r\n"), true
	}
	if strings.TrimSpace(tail) == "" {
		return head + "\n", true
	}
	return head + "\n\n" + strings.TrimLeft(tail, "\r\n"), true
}

// marker is one style's begin/end pair.
type marker struct{ Begin, End string }

// Markers are the managed-block delimiters, keyed by style: "md" (AGENTS.md, HTML
// comments) and "hash" (.gitignore, shell comments).
var Markers = map[string]marker{
	"md":   {"<!-- orai:begin (managed by `orai setup`; edit outside this block) -->", "<!-- orai:end -->"},
	"hash": {"# orai:begin (managed by `orai setup`)", "# orai:end"},
}

// ManagedBlock returns the file text with the Orai block inserted or replaced, and
// whether the result is well-formed. existing is nil for a file that does not exist yet.
// The begin marker is matched by prefix, so a block written with older wording (for
// example the legacy "managed by `orai init`" phrasing) is replaced rather than
// duplicated.
func ManagedBlock(existing *string, body, style string) (string, bool) {
	m := Markers[style]
	prefix := strings.SplitN(m.Begin, " (", 2)[0]
	block := m.Begin + "\n" + strings.TrimRight(body, " \t\r\n") + "\n" + m.End + "\n"
	if existing == nil {
		return block, true
	}
	text := *existing
	lines := splitLinesKeepEnds(text)
	var starts, ends []int
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			starts = append(starts, i)
		}
		if strings.TrimRight(line, "\n") == m.End {
			ends = append(ends, i)
		}
	}
	if len(starts) != len(ends) || len(starts) > 1 || (len(starts) > 0 && ends[0] < starts[0]) {
		return "", false
	}
	if len(starts) == 0 {
		separator := ""
		if text != "" {
			if strings.HasSuffix(text, "\n") {
				separator = "\n"
			} else {
				separator = "\n\n"
			}
		}
		return text + separator + block, true
	}
	return strings.Join(lines[:starts[0]], "") + block + strings.Join(lines[ends[0]+1:], ""), true
}

func hasBlock(existing, style string) bool {
	prefix := strings.SplitN(Markers[style].Begin, " (", 2)[0]
	for _, line := range strings.Split(existing, "\n") {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// splitLinesKeepEnds splits "\n"-terminated text into lines that each keep their
// trailing newline, without producing a spurious empty trailing element for a final
// trailing newline.
func splitLinesKeepEnds(text string) []string {
	parts := strings.SplitAfter(text, "\n")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}
