package scaffold

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/doctor"
)

// Home is the user's home directory; tests point it at a temporary one.
var Home = os.UserHomeDir

// Overlap is one piece of agent guidance another tool installed that repeats what the
// Orai skill and role sessions already give, so every session pays for it twice.
type Overlap struct {
	Path   string `json:"path"`
	What   string `json:"what"`
	Remove string `json:"remove"`
	// Kind is OverlapBlock, OverlapSkills or OverlapHook; Items are the skill folders or
	// links found in Path (full paths), for Kind OverlapSkills. User says the item is in
	// the user's own folders (it then affects every project).
	Kind  string   `json:"kind"`
	Items []string `json:"items,omitempty"`
	User  bool     `json:"user"`
}

// Overlap kinds.
const (
	OverlapBlock  = "block"
	OverlapSkills = "skills"
	OverlapHook   = "hook"
)

// CodegraphMarkers are the lines around CodeGraph's instruction block.
var CodegraphMarkers = [2]string{codegraphStart, codegraphEnd}

const (
	codegraphStart = "<!-- CODEGRAPH_START -->"
	codegraphEnd   = "<!-- CODEGRAPH_END -->"
)

// FindOverlaps reads (never changes) the project's and the user's agent guidance for
// blocks, skills and hooks that overlap Orai's: CodeGraph's instruction block and
// prompt hook and AMQ's skills. OpenSpec's skills are OpenSpec's own (it owns its steps;
// role sessions send its questions as Orai messages), so they are not an overlap.
func FindOverlaps(root string) []Overlap {
	var found []Overlap
	dirs := []string{root}
	if h, err := Home(); err == nil && h != "" {
		dirs = append(dirs, h)
	}
	for i, base := range dirs {
		project := i == 0
		files := []string{filepath.Join(base, ".claude", "CLAUDE.md"), filepath.Join(base, ".codex", "AGENTS.md")}
		if project {
			files = []string{filepath.Join(base, "AGENTS.md"), filepath.Join(base, "CLAUDE.md")}
		}
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			if text := string(data); strings.Contains(text, codegraphStart) && strings.Contains(text, codegraphEnd) {
				found = append(found, Overlap{Path: file, Kind: OverlapBlock, User: !project,
					What:   "CodeGraph instruction block (role sessions already get the codegraph server and the Orai skill's guidance)",
					Remove: "delete the lines from " + codegraphStart + " to " + codegraphEnd + "; `codegraph install --refresh` or `codegraph upgrade` may write it back"})
			}
		}
		for _, skills := range []string{filepath.Join(base, ".claude", "skills"), filepath.Join(base, ".codex", "skills"), filepath.Join(base, ".agents", "skills")} {
			for _, prefix := range []struct{ glob, what string }{
				{"amq-*", "AMQ skills (Orai sends and receives mail itself; role sessions do not use amq)"},
			} {
				matches, _ := filepath.Glob(filepath.Join(skills, prefix.glob))
				if len(matches) == 0 {
					continue
				}
				sort.Strings(matches)
				names := make([]string, len(matches))
				for i, m := range matches {
					names[i] = filepath.Base(m)
				}
				found = append(found, Overlap{Path: skills, Kind: OverlapSkills, Items: matches, User: !project,
					What:   prefix.what + ": " + strings.Join(names, ", "),
					Remove: "remove those folders (or links) from " + skills})
			}
		}
		if file := filepath.Join(base, ".claude", "settings.json"); promptHookRuns(file, "codegraph") {
			found = append(found, Overlap{Path: file, Kind: OverlapHook, User: !project,
				What:   "a UserPromptSubmit hook that runs codegraph and adds code context to every prompt, code question or not",
				Remove: "delete that hook from hooks.UserPromptSubmit in " + file})
		}
	}
	return found
}

// promptHookRuns reports whether a Claude settings file has a UserPromptSubmit hook
// whose command mentions tool.
func promptHookRuns(file, tool string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	var settings struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if json.Unmarshal(data, &settings) != nil {
		return false
	}
	for _, group := range settings.Hooks["UserPromptSubmit"] {
		for _, hook := range group.Hooks {
			if strings.Contains(hook.Command, tool) {
				return true
			}
		}
	}
	return false
}

// OverlapCheck reports the overlapping guidance. Orai only tells; removing it is the
// user's call (the files are global or belong to the other tools).
func OverlapCheck(root string) doctor.Check {
	const component = "guidance.overlap"
	found := FindOverlaps(root)
	if len(found) == 0 {
		return doctor.New(component, doctor.Healthy, "no other tool's guidance repeats Orai's", "")
	}
	var what, how, ids []string
	user := false
	seen := map[string]bool{}
	for _, o := range found {
		items := []string{o.Path}
		if o.Kind == OverlapSkills {
			items = o.Items
		}
		for _, item := range items {
			ids = append(ids, OverlapID(root, item))
		}
		user = user || o.User
		what = append(what, o.Path+": "+o.What)
		if !seen[o.Remove] {
			seen[o.Remove] = true
			how = append(how, o.Remove)
		}
	}
	return doctor.New(component, doctor.Degraded,
		"guidance repeated in every session (extra tokens): "+strings.Join(what, "; "),
		strings.Join(how, "; ")+". `orai setup` removes the project's items (in a terminal it asks about each), keeping a backup; items in your own folders only when you pick them. Named: `orai setup --apply "+strings.Join(ids, ",")+"`"+
			map[bool]string{true: " (items in your own folders also need --user-scope)", false: ""}[user]).WithDetail(map[string]any{"overlaps": found, "apply_ids": ids})
}

// OverlapPrefix starts the `orai setup --apply` ID of another tool's guidance.
const OverlapPrefix = "overlap:"

// OverlapID is the --apply ID of one overlap item: overlap:<path>, the path relative to
// the project for its own files, with ~ for the user's home, absolute otherwise.
func OverlapID(root, item string) string {
	if rel, err := filepath.Rel(root, item); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return OverlapPrefix + filepath.ToSlash(rel)
	}
	if home, err := Home(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, item); err == nil && !strings.HasPrefix(rel, "..") {
			return OverlapPrefix + "~/" + filepath.ToSlash(rel)
		}
	}
	return OverlapPrefix + item
}
