package providers

import (
	"fmt"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Codex reads a role's settings from project config files (.codex/config.toml): its
// hooks from the main checkout's (Codex takes a linked worktree's hooks from
// there), its reasoning effort and MCP servers from the role's working folder. Orai
// writes them inside its own marked blocks and leaves every other line as it is, so no
// deprecated -c override is needed (#115).

// HookName is what Codex's /hooks shows for Orai's hook (statusMessage; AMQ names its
// hooks the same way, #1876).
const HookName = "Orai session context"

// TurnHookName is the same for the hooks that record how a turn ended.
const TurnHookName = "Orai turn record"

// codexTurnHooks are the Codex events for a turn someone stopped and one that ended
// normally. Codex runs none when a model request fails, and gives subagents events of
// their own (SubagentStop).
var codexTurnHooks = []string{"Interrupt", "Stop"}

const (
	blockTop    = "# orai:begin settings (`orai <role>` writes this block; edit orai.toml instead)"
	blockTables = "# orai:begin tables (`orai <role>` writes this block; edit orai.toml instead)"
	blockEnd    = "# orai:end"
)

// CodexSettings is what one role needs in one Codex config file. Zero values add
// nothing: the main checkout of a role in a worktree gets only the hook.
type CodexSettings struct {
	Effort  string
	Hook    string // the command of the SessionStart and turn hooks ("" for none)
	Servers map[string]map[string]any
}

// MergeCodexConfig returns existing with Orai's blocks replaced by settings, and notes
// for what it left out because the file already sets it. Lines outside the blocks never
// change. The result is checked to read as TOML.
func MergeCodexConfig(existing string, s CodexSettings) (string, []string, error) {
	rest := stripBlocks(existing)
	var user map[string]any
	if _, err := toml.Decode(rest, &user); err != nil {
		return "", nil, fmt.Errorf("cannot read it as TOML: %w", err)
	}
	var notes []string
	var top []string
	if s.Effort != "" {
		if _, set := user["model_reasoning_effort"]; set {
			notes = append(notes, "it sets model_reasoning_effort itself, so the role's effort "+s.Effort+" is not applied")
		} else {
			top = append(top, "model_reasoning_effort = "+jsonString(s.Effort))
		}
	}
	var tables []string
	if s.Hook != "" {
		tables = append(tables, "[[hooks.SessionStart]]", `matcher = "startup|resume|compact|clear"`,
			"[[hooks.SessionStart.hooks]]", `type = "command"`, "command = "+jsonString(s.Hook), "timeout = 10",
			"statusMessage = "+jsonString(HookName))
		for _, event := range codexTurnHooks {
			tables = append(tables, "", "[[hooks."+event+"]]",
				"[[hooks."+event+".hooks]]", `type = "command"`, "command = "+jsonString(s.Hook), "timeout = 10",
				"statusMessage = "+jsonString(TurnHookName))
		}
	}
	userServers, _ := user["mcp_servers"].(map[string]any)
	names := make([]string, 0, len(s.Servers))
	for name := range s.Servers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, set := userServers[name]; set {
			notes = append(notes, "it defines mcp_servers."+name+" itself, so Orai's server of that name is not added")
			continue
		}
		if len(tables) > 0 {
			tables = append(tables, "")
		}
		tables = append(tables, "[mcp_servers."+tomlKey(name)+"]")
		server := s.Servers[name]
		keys := make([]string, 0, len(server))
		for key := range server {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			tables = append(tables, tomlKey(key)+" = "+TOML(server[key]))
		}
	}
	var b strings.Builder
	if len(top) > 0 {
		b.WriteString(blockTop + "\n" + strings.Join(top, "\n") + "\n" + blockEnd + "\n")
		if strings.TrimSpace(rest) != "" {
			b.WriteString("\n")
		}
	}
	b.WriteString(rest)
	if len(tables) > 0 {
		if strings.TrimSpace(rest) != "" || len(top) > 0 {
			if !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
		b.WriteString(blockTables + "\n" + strings.Join(tables, "\n") + "\n" + blockEnd + "\n")
	}
	out := b.String()
	var check map[string]any
	if _, err := toml.Decode(out, &check); err != nil {
		return "", nil, fmt.Errorf("Orai's settings do not fit next to what it holds (%w); move the conflicting tables out of it", err)
	}
	return out, notes, nil
}

// HasOraiBlocks reports whether a config file holds a block Orai wrote.
func HasOraiBlocks(text string) bool {
	return strings.Contains(text, blockTop) || strings.Contains(text, blockTables)
}

// stripBlocks removes Orai's blocks and the blank line each one left behind.
func stripBlocks(text string) string {
	lines := strings.SplitAfter(text, "\n")
	var out []string
	in := false
	for _, line := range lines {
		trimmed := strings.TrimRight(line, "\r\n")
		switch {
		case !in && (trimmed == blockTop || trimmed == blockTables):
			in = true
			continue
		case in && trimmed == blockEnd:
			in = false
			continue
		case in:
			continue
		}
		out = append(out, line)
	}
	joined := strings.Join(out, "")
	// Blocks were separated by one blank line from the user's lines; take it back.
	joined = strings.TrimLeft(joined, "\n")
	for strings.HasSuffix(joined, "\n\n") {
		joined = strings.TrimSuffix(joined, "\n")
	}
	return joined
}

// tomlKey writes a bare key when it can, a quoted one otherwise.
func tomlKey(key string) string {
	if key != "" && strings.Trim(key, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-") == "" {
		return key
	}
	return jsonString(key)
}

// StripCodexBlocks is text without Orai's blocks (`orai setup --uninstall`).
func StripCodexBlocks(text string) string { return stripBlocks(text) }
