package setup

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/oXpace/orai/internal/backup"
)

// Line edits on files people also edit by hand: only the lines named change, the rest
// (comments, order, spacing) stays byte for byte. TOML is never re-encoded.

var tomlHeader = regexp.MustCompile(`^\s*\[\[?\s*([^\]]+?)\s*\]\]?\s*(#.*)?$`)

// headerName is the table a header line opens, or "".
func headerName(line string) string {
	m := tomlHeader.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
	if m == nil {
		return ""
	}
	return strings.ReplaceAll(m[1], " ", "")
}

// SetTOMLKey sets key = value (a TOML literal) in [table]: it replaces the value on the
// key's own line when the table has the key, adds the line right under the table header
// otherwise (before any subtable), and appends the table when the file has none. A key
// written in a form this cannot edit line by line (a dotted key or an inline table for
// the table) is an error naming the line to add by hand.
func SetTOMLKey(text, table, key, value string) (string, error) {
	lines := strings.SplitAfter(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	assign := regexp.MustCompile(`^(\s*` + regexp.QuoteMeta(key) + `\s*=\s*)([^#\r\n]*?)(\s*(#.*)?)(\r?\n)?$`)
	last := table[strings.LastIndex(table, ".")+1:]
	in := false
	header := -1
	for i, line := range lines {
		if name := headerName(line); name != "" {
			in = name == table
			if in {
				header = i
			}
			continue
		}
		if in {
			if m := assign.FindStringSubmatch(line); m != nil {
				lines[i] = m[1] + value + m[3] + m[5]
				return strings.Join(lines, ""), nil
			}
		}
	}
	entry := key + " = " + value + "\n"
	if header < 0 {
		// The table may be there in a form a line edit cannot extend: dotted keys
		// (integrations.shelf.engine = ...) or an inline table (shelf = { ... }).
		for _, line := range lines {
			trimmed := strings.ReplaceAll(strings.TrimSpace(line), " ", "")
			if strings.HasPrefix(trimmed, table+".") || strings.HasPrefix(trimmed, last+"={") || strings.HasPrefix(trimmed, last+".") {
				return "", fmt.Errorf("[%s] is written with dotted keys or an inline table; add `%s = %s` to it by hand", table, key, value)
			}
		}
		out := text
		if out != "" && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		if out != "" {
			out += "\n"
		}
		return out + "[" + table + "]\n" + entry, nil
	}
	if !strings.HasSuffix(lines[header], "\n") {
		lines[header] += "\n"
	}
	rest := append([]string{entry}, lines[header+1:]...)
	return strings.Join(append(lines[:header+1], rest...), ""), nil
}

// HasTOMLTable reports whether text has a [table] header.
func HasTOMLTable(text, table string) bool {
	for _, line := range strings.Split(text, "\n") {
		if headerName(line) == table {
			return true
		}
	}
	return false
}

// AppendTOMLTable adds an empty [table] at the end of text, leaving every line above it.
func AppendTOMLTable(text, table string) string {
	out := text
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	if out != "" {
		out += "\n"
	}
	return out + "[" + table + "]\n"
}

// RemoveTOMLTable removes [table] and its subtables ([table.x]): each from its header
// to the next header of another table. It reports whether anything was removed.
func RemoveTOMLTable(text, table string) (string, bool) {
	lines := strings.SplitAfter(text, "\n")
	var out []string
	skipping, removed := false, false
	for _, line := range lines {
		if name := headerName(line); name != "" {
			skipping = name == table || strings.HasPrefix(name, table+".")
			removed = removed || skipping
		}
		if !skipping {
			out = append(out, line)
		}
	}
	return strings.Join(out, ""), removed
}

// RemoveBlock removes the lines from the first line holding start through the next line
// holding end. It reports false, changing nothing, when the pair is not there.
func RemoveBlock(text, start, end string) (string, bool) {
	lines := strings.SplitAfter(text, "\n")
	from := -1
	for i, line := range lines {
		if from < 0 && strings.Contains(line, start) {
			from = i
			continue
		}
		if from >= 0 && strings.Contains(line, end) {
			return strings.Join(append(lines[:from:from], lines[i+1:]...), ""), true
		}
	}
	return text, false
}

// RemovePromptHook removes from Claude settings JSON the UserPromptSubmit hooks whose
// command mentions tool (and a group left empty), and rewrites the file with two-space
// indentation. It reports false when there was nothing to remove.
func RemovePromptHook(data []byte, tool string) ([]byte, bool, error) {
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, false, err
	}
	hooks, _ := settings["hooks"].(map[string]any)
	groups, _ := hooks["UserPromptSubmit"].([]any)
	removed := false
	var kept []any
	for _, raw := range groups {
		group, _ := raw.(map[string]any)
		inner, _ := group["hooks"].([]any)
		var left []any
		for _, h := range inner {
			hook, _ := h.(map[string]any)
			if command, _ := hook["command"].(string); strings.Contains(command, tool) {
				removed = true
				continue
			}
			left = append(left, h)
		}
		if len(left) > 0 || len(inner) == 0 {
			if group != nil {
				group["hooks"] = left
			}
			kept = append(kept, raw)
		}
	}
	if !removed {
		return data, false, nil
	}
	if len(kept) == 0 {
		delete(hooks, "UserPromptSubmit")
	} else {
		hooks["UserPromptSubmit"] = kept
	}
	if len(hooks) == 0 {
		delete(settings, "hooks")
	}
	out, err := backup.JSON(settings)
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}
