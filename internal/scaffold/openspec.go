package scaffold

import (
	"regexp"
	"strings"

	"github.com/oXpace/orai/internal/config"
)

// OpenSpecConfig is OpenSpec's project configuration, which setup writes once with
// starter rules when the project declares OpenSpec.
const OpenSpecConfig = config.OpenSpecDir + "/config.yaml"

// ownLifecycle reports a top-level `lifecycle:` key outside the Orai block: OpenSpec
// reads one only, so Orai must not add a second.
func ownLifecycle(text string) bool {
	var outside []string
	in := false
	begin := strings.SplitN(Markers["hash"].Begin, " (", 2)[0]
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, begin):
			in = true
		case strings.TrimRight(line, "\r") == Markers["hash"].End:
			in = false
		case !in:
			outside = append(outside, line)
		}
	}
	return regexp.MustCompile(`(?m)^lifecycle\s*:`).MatchString(strings.Join(outside, "\n"))
}

// topLevelKey matches a YAML line that starts a top-level setting.
var topLevelKey = regexp.MustCompile(`^([^\s#-][^:]*):(\s|$)`)

// FreeOpenSpecKeys moves the top-level settings that are not Orai's out of the Orai
// block, to just after it. OpenSpec adds a setting (skillsScope, githubCopilot) after
// the file's last one, which is the block's lifecycle, so it lands inside the block and
// rewriting or removing the block would drop it. Behind the block, the next setting
// OpenSpec adds lands outside.
func FreeOpenSpecKeys(text string) string {
	begin := strings.SplitN(Markers["hash"].Begin, " (", 2)[0]
	lines := splitLinesKeepEnds(text)
	start, end := -1, -1
	for i, line := range lines {
		if start < 0 && strings.HasPrefix(line, begin) {
			start = i
		}
		if start >= 0 && strings.TrimRight(line, "\r\n") == Markers["hash"].End {
			end = i
			break
		}
	}
	if end < 0 {
		return text
	}
	// pending holds comments and blank lines until the line after them says whose they are.
	var ours, theirs, pending []string
	side := &ours
	for _, line := range lines[start+1 : end] {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			pending = append(pending, line)
			continue
		}
		if m := topLevelKey.FindStringSubmatch(line); m != nil {
			side = &theirs
			if strings.Trim(strings.TrimSpace(m[1]), `"'`) == "lifecycle" {
				side = &ours
			}
		}
		*side = append(append(*side, pending...), line)
		pending = nil
	}
	if len(theirs) == 0 {
		return text
	}
	*side = append(*side, pending...)
	return strings.Join(lines[:start+1], "") + strings.Join(ours, "") + lines[end] +
		"\n" + strings.Trim(strings.Join(theirs, ""), "\r\n") + "\n" + strings.Join(lines[end+1:], "")
}
