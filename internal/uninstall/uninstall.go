// Package uninstall plans `orai setup --uninstall` (uninstall-setup): setup in reverse.
// Everything goes into one backup run, so `orai setup --restore` brings it back.
// orai.toml stays (setup can run again), and so do the tools in the global mise config
// (other projects use them), role guides (the project's) and role worktrees (git work).
package uninstall

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/scaffold"
)

// Plan lists what uninstall changes. purge also takes the mailboxes and the roles'
// local state (saved conversations, logs), still into the backup run.
func Plan(p *project.Project, purge bool) []scaffold.Action {
	root := p.Root
	var actions []scaffold.Action
	at := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	remove := func(rel, why string) {
		if _, err := os.Lstat(at(rel)); err == nil {
			actions = append(actions, scaffold.Action{Description: "Remove " + rel + " (" + why + ")", Path: at(rel), Remove: true})
		}
	}
	strip := func(rel, style string) {
		data, err := os.ReadFile(at(rel))
		if err != nil {
			return
		}
		text := string(data)
		if rel == scaffold.OpenSpecConfig {
			text = scaffold.FreeOpenSpecKeys(text)
		}
		if cleaned, found := scaffold.WithoutBlock(text, style); found {
			if strings.TrimSpace(cleaned) == "" {
				actions = append(actions, scaffold.Action{Description: "Remove " + rel + " (only the Orai block was in it)", Path: at(rel), Remove: true})
				return
			}
			actions = append(actions, scaffold.Action{Description: "Take the Orai block out of " + rel, Path: at(rel), Data: []byte(cleaned), Mode: 0o644, Backup: true})
		}
	}

	remove(scaffold.ClaudeSkillLink, "the Orai skill link")
	remove(scaffold.SkillDir, "the Orai skill")
	strip("AGENTS.md", "md")
	if data, err := os.ReadFile(at("CLAUDE.md")); err == nil && strings.TrimSpace(string(data)) == "@AGENTS.md" {
		remove("CLAUDE.md", "setup made it to import AGENTS.md")
	}
	strip(".gitignore", "hash")
	strip(scaffold.AgentsIgnore, "hash")
	strip(scaffold.LocalExclude, "hash")
	strip(scaffold.OpenSpecConfig, "hash")

	// The Codex settings Orai writes at launch, in the project folder and role worktrees.
	seen := map[string]bool{}
	for _, name := range p.Config.RoleNames() {
		role := p.Config.Roles[name]
		for _, rel := range []string{".codex/config.toml", filepath.ToSlash(filepath.Join(role.Worktree, ".codex", "config.toml"))} {
			rel = filepath.ToSlash(filepath.Clean(rel))
			if seen[rel] {
				continue
			}
			seen[rel] = true
			data, err := os.ReadFile(at(rel))
			if err != nil || !providers.HasOraiBlocks(string(data)) {
				continue
			}
			cleaned := providers.StripCodexBlocks(string(data))
			if strings.TrimSpace(cleaned) == "" {
				actions = append(actions, scaffold.Action{Description: "Remove " + rel + " (only Orai's Codex settings were in it)", Path: at(rel), Remove: true})
			} else {
				actions = append(actions, scaffold.Action{Description: "Take Orai's blocks out of " + rel, Path: at(rel), Data: []byte(cleaned), Mode: 0o644, Backup: true})
			}
		}
		if role.Worktree != "" && role.Worktree != "." {
			rel := filepath.ToSlash(filepath.Join(role.Worktree, roleenv.Miserc))
			if data, err := os.ReadFile(at(rel)); err == nil && strings.Contains(string(data), "orai:generated") {
				remove(rel, "Orai's mise environment selection")
			}
		}
	}

	if purge {
		remove(project.MailName, "every mailbox")
		for _, sub := range []string{"roles", "history", "archive", "shelf", "jobs", "open-requests"} {
			remove(filepath.ToSlash(filepath.Join(project.StateName, sub)), "Orai's local state")
		}
	}
	return actions
}
