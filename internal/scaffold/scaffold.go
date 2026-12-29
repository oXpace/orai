// Package scaffold plans every change `orai setup` would make, refuses to touch anything
// on any conflict, then applies the plan with backups (each write atomic).
//
// Existing AGENTS.md/.gitignore are never rewritten wholesale: only the marked Orai block
// changes. Files Orai generates carry a marker; files without it belong to the user.
//
// Orai does not depend on AMQ: it owns its own mailbox queue (internal/mail). There is
// no `.amqrc` and no `amq coop init` action; a project with roles instead gets a
// mailbox-initializing action that calls mail.Init directly.
package scaffold

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

//go:embed templates/*
var templatesFS embed.FS

// Generated marks files Orai owns outright (the skill's files): a file carrying it may
// be rewritten wholesale on template change; one without it belongs to the user.
const Generated = "<!-- orai:generated"

// generatedMark is what every generated file carries, in its own comment syntax.
const generatedMark = "orai:generated"

// DefaultBranch is the branch a new Git repository is initialized on.
const DefaultBranch = "trunk"

const (
	// SkillDir holds the Orai skill, which Orai regenerates.
	SkillDir = ".agents/skills/orai"
	// Skill is the skill's entry: messaging, and where the references are.
	Skill = SkillDir + "/SKILL.md"
	// AgentsIgnore is where versions before 0.10 kept the role guides untracked; setup
	// empties that block.
	AgentsIgnore = ".agents/.gitignore"
	// ClaudeSkillLink is the Claude Code skill symlink Orai maintains for Skill.
	ClaudeSkillLink = ".claude/skills/orai"
	// ClaudeSkillTarget is ClaudeSkillLink's relative link target.
	ClaudeSkillTarget = "../../.agents/skills/orai"
)

// Options selects what Plan sets up beyond the files every project gets.
type Options struct {
	Preset string     // a `--preset` value (ResolvePreset); "" means "minimal"
	Branch string     // "" means DefaultBranch; used only when a repository is created
	Roles  []RoleSpec // roles to declare, after the preset's
	Local  bool       // declare them in orai.local.toml (this computer only), not orai.toml
}

// localHeader opens an orai.local.toml that setup creates for a local role.
const localHeader = `# This computer's own Orai settings. Not committed.
# Applied over orai.toml key by key: a value here replaces the shared one, and a role
# or collection that is only here is added. More: ` + "`orai setup --help`" + `.
`

// Conflict lists every problem Plan found; Apply is never reached while any remain.
type Conflict struct{ messages []string }

func (c *Conflict) Error() string { return strings.Join(c.messages, "\n") }

// Template returns the embedded template's text. Templates are a fixed, build-time
// resource: a missing name is a programmer error, not a runtime condition to recover
// from, so this panics instead of returning an error.
func Template(name string) string {
	data, err := templatesFS.ReadFile("templates/" + name)
	if err != nil {
		panic(fmt.Sprintf("scaffold: missing embedded template %q: %v", name, err))
	}
	return string(data)
}

func resolveRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}

// Plan returns every action `orai setup` would take on root, in application order, plus
// advisory notes. It writes nothing. When any conflict is found, it returns a *Conflict
// listing every one found (not just the first) and no actions.
//
// Roles (the preset's, then opts.Roles) are declared in a new orai.toml, or appended to
// an existing one as new [roles.<name>] tables; a role the file already declares is
// left as it is. Each newly declared role gets a guide file unless one exists.
func Plan(root string, opts Options) ([]Action, []string, error) {
	root, err := resolveRoot(root)
	if err != nil {
		return nil, nil, err
	}
	if opts.Branch == "" {
		opts.Branch = DefaultBranch
	}
	preset, err := ResolvePreset(opts.Preset)
	if err != nil {
		return nil, nil, &Conflict{[]string{err.Error()}}
	}

	var actions []Action
	var notes []string
	var conflicts []string

	if initialize := gitAction(root, opts.Branch); initialize != nil {
		actions = append(actions, *initialize)
	}

	regular := func(rel string) (string, bool) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if fi, err := os.Lstat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			conflicts = append(conflicts, rel+" is a symlink; refusing to write through it")
			return "", false
		}
		if fi, err := os.Stat(p); err == nil && !fi.Mode().IsRegular() {
			conflicts = append(conflicts, rel+" exists and is not a file")
			return "", false
		}
		return p, true
	}

	// Existing declaration, if any. An invalid one is a conflict; nothing is added to it.
	configPath := filepath.Join(root, project.ConfigName)
	var existingText string
	var existing *config.Config
	hasConfig := false
	if info, err := os.Stat(configPath); err == nil && !info.IsDir() {
		data, rerr := os.ReadFile(configPath)
		if rerr != nil {
			return nil, nil, rerr
		}
		hasConfig, existingText = true, string(data)
		if existing, err = config.Parse(data); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("%s is invalid: %v", project.ConfigName, err))
		}
	}

	// This computer's own settings, if any. They are read to know what is in effect and
	// written only for `--local`; the shared file above is validated by itself first.
	var localText string
	hasLocal, localBroken := false, false
	if data, err := os.ReadFile(filepath.Join(root, config.LocalName)); err == nil {
		hasLocal, localText = true, string(data)
	}
	inEffect := func(sharedText string, shared *config.Config) *config.Config {
		if shared == nil || !hasLocal || localBroken {
			return shared
		}
		merged, err := config.Overlay([]byte(sharedText), []byte(localText))
		if err != nil {
			localBroken = true
			conflicts = append(conflicts, strings.Replace(err.Error(), config.LocalName, config.LocalName+" is invalid", 1))
			return shared
		}
		return merged
	}
	effective := inEffect(existingText, existing)

	// Resolve the requested roles against what is already declared. Whether the project
	// folder is taken decides a new role's default worktree, which is written down: for
	// a shared role only the shared roles count, or one computer's local file would
	// change what everyone gets.
	rootTaken := false
	placed := existing
	if opts.Local {
		placed = effective
	}
	if placed != nil {
		for _, role := range placed.Roles {
			rootTaken = rootTaken || role.Worktree == "."
		}
	}
	var added []RoleSpec
	seen := map[string]bool{}
	for _, role := range append(append([]RoleSpec{}, preset.Roles...), opts.Roles...) {
		if seen[role.Name] {
			conflicts = append(conflicts, fmt.Sprintf("role %s is requested twice", role.Name))
			continue
		}
		seen[role.Name] = true
		if effective != nil {
			if declared, ok := effective.Roles[role.Name]; ok {
				if declared.Provider != role.Provider {
					where := project.ConfigName
					if effective.FromLocal("roles." + role.Name + ".provider") {
						where = config.LocalName
					}
					conflicts = append(conflicts, fmt.Sprintf("role %s is already declared with provider %s; edit %s to change it",
						role.Name, declared.Provider, where))
				}
				continue
			}
		}
		if role.Worktree == "" {
			role.Worktree = ".worktrees/" + role.Name
			if !rootTaken {
				role.Worktree = "."
			}
		}
		rootTaken = rootTaken || role.Worktree == "."
		if _, ok := preset.Guides[role.Name]; ok {
			role.Guide = guidePath(role.Name)
		}
		added = append(added, role)
	}

	// Roles asked for with --local go to this computer's file; the shared one gets none.
	shared := added
	if opts.Local {
		shared = nil
	}
	configText := existingText
	switch {
	case !hasConfig:
		leader := ""
		if given, ok := preset.Names["leader"]; ok {
			leader = given
			declared := given == config.UserHandle
			for _, role := range shared {
				declared = declared || role.Name == given
			}
			if !declared {
				leader = ""
				notes = append(notes, fmt.Sprintf("the leader %s is not declared yet: declare it, then add `leader = %q` to %s so role sessions are told", given, given, project.ConfigName))
			}
		}
		configText = newConfig(shared, leader)
		if p, ok := regular(project.ConfigName); ok {
			actions = append(actions, Action{Description: "Create " + project.ConfigName, Path: p, Data: []byte(configText), Mode: 0o644})
		}
	case existing != nil && len(shared) > 0:
		names := make([]string, len(shared))
		for i, role := range shared {
			configText = strings.TrimRight(configText, "\n") + "\n\n" + roleTable(role)
			names[i] = role.Name
		}
		if _, err := config.Parse([]byte(configText)); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("cannot add role(s) %s to %s automatically (%v); declare them by hand",
				strings.Join(names, ", "), project.ConfigName, err))
			configText = existingText
		} else if p, ok := regular(project.ConfigName); ok {
			actions = append(actions, Action{
				Description: fmt.Sprintf("Add role(s) %s to %s", strings.Join(names, ", "), project.ConfigName),
				Path:        p, Data: []byte(configText), Mode: 0o644, Backup: true,
			})
		}
	}
	if !hasConfig {
		if _, err := config.Parse([]byte(configText)); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("cannot declare the requested roles: %v", err))
		}
	}

	target, linked := LinkedSkill(root)
	if linked {
		note := SkillDir + " links to " + target + "; Orai writes nothing through the link"
		if stale := StaleLinkedSkill(root); len(stale) > 0 {
			note += ", and " + strings.Join(stale, ", ") + " differ from this Orai's: update the skill where the link is managed (for mise skills, `mise skills upgrade` then `mise skills sync`)"
		}
		notes = append(notes, note)
	}
	for _, file := range SkillFiles {
		if linked {
			break
		}
		wanted := Template(file.Template)
		path, ok := regular(file.Rel)
		if !ok {
			continue
		}
		current, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			actions = append(actions, Action{Description: "Create " + file.Rel, Path: path, Data: []byte(wanted), Mode: 0o644, Guidance: true})
		case err != nil:
			// A file that is there but cannot be read is left as it is.
		case string(current) == wanted:
		case strings.Contains(string(current), generatedMark):
			actions = append(actions, Action{Description: "Update generated " + file.Rel, Path: path, Data: []byte(wanted), Mode: 0o644, Backup: true, Guidance: true})
		default:
			conflicts = append(conflicts, file.Rel+" exists and was not generated by Orai")
		}
	}

	for _, rel := range RetiredSkillFiles {
		if linked {
			break
		}
		path, ok := regular(rel)
		if !ok {
			continue
		}
		if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), generatedMark) {
			actions = append(actions, Action{Description: "Retire generated " + rel + " (moved into the backup)", Path: path, Remove: true, Guidance: true})
		}
	}

	linkPath := filepath.Join(root, ClaudeSkillLink)
	if fi, err := os.Lstat(linkPath); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if target, rerr := os.Readlink(linkPath); rerr == nil && target != ClaudeSkillTarget {
			conflicts = append(conflicts, fmt.Sprintf("%s points to %s, not %s", ClaudeSkillLink, target, ClaudeSkillTarget))
		}
	} else if err == nil {
		conflicts = append(conflicts, ClaudeSkillLink+" exists and is not the Orai skill link")
	} else {
		actions = append(actions, Action{
			Description: fmt.Sprintf("Link %s -> %s for Claude Code", ClaudeSkillLink, ClaudeSkillTarget),
			Path:        linkPath,
			Symlink:     ClaudeSkillTarget,
		})
	}

	cfg := parsedConfig(configText)
	if opts.Local && len(added) > 0 && cfg != nil && !localBroken {
		text, names := localText, make([]string, len(added))
		if !hasLocal {
			text = localHeader
		}
		for i, role := range added {
			text = strings.TrimRight(text, "\n") + "\n\n" + roleTable(role)
			names[i] = role.Name
		}
		if _, err := config.Overlay([]byte(configText), []byte(text)); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("cannot add role(s) %s to %s automatically (%v); declare them by hand",
				strings.Join(names, ", "), config.LocalName, err))
		} else if p, ok := regular(config.LocalName); ok {
			description := fmt.Sprintf("Create %s with role(s) %s (this computer only)", config.LocalName, strings.Join(names, ", "))
			if hasLocal {
				description = fmt.Sprintf("Add role(s) %s to %s (this computer only)", strings.Join(names, ", "), config.LocalName)
			}
			actions = append(actions, Action{Description: description, Path: p, Data: []byte(text), Mode: 0o644, Backup: hasLocal})
			hasLocal, localText = true, text
		}
	}
	// cfg is what the repository shares and decides what is committed (.gitignore);
	// applied is what this computer runs with and decides what is prepared here.
	applied := inEffect(configText, cfg)

	// Role guides are the project's (2026-12-13 decision A): Orai writes a preset's example
	// guide once, when the role is added, and never writes to a guide again. The Orai
	// block earlier versions kept in every guide is taken out, with a backup.
	if applied != nil {
		addedGuide := map[string]bool{}
		for _, role := range added {
			if role.Guide != "" {
				addedGuide[role.Name] = true
			}
		}
		guides := map[string]bool{}
		generated := map[string]bool{"AGENTS.md": true, "CLAUDE.md": true}
		for _, file := range SkillFiles {
			generated[file.Rel] = true
		}
		for _, name := range applied.RoleNames() {
			role := applied.Roles[name]
			if role.Guide == "" || guides[role.Guide] {
				continue // two roles may share one guide; it is planned once
			}
			guides[role.Guide] = true
			if generated[role.Guide] {
				conflicts = append(conflicts, fmt.Sprintf("role %s's guide %s is a file Orai generates; give it its own guide", name, role.Guide))
				continue
			}
			p, ok := regular(role.Guide)
			if !ok {
				continue
			}
			if data, err := os.ReadFile(p); err == nil {
				if cleaned, found := withoutBlock(string(data), "md"); found {
					actions = append(actions, Action{Description: "Remove the Orai block from " + role.Guide + " (role guides are the project's; the shared rules are in AGENTS.md and the skill)",
						Path: p, Data: []byte(cleaned), Mode: 0o644, Backup: true, Guidance: true})
				}
			} else if _, err := os.Stat(p); err != nil && addedGuide[name] {
				spec := RoleSpec{Name: name, Provider: role.Provider, Worktree: role.Worktree}
				actions = append(actions, Action{Description: "Create " + role.Guide + " (an example to rewrite; Orai does not write to it again)",
					Path: p, Data: []byte(roleGuide(preset, spec)), Mode: 0o644})
			}
		}
	}

	if applied != nil && applied.Shelf != nil {
		folderSet := map[string]bool{}
		for _, folder := range applied.Shelf.Collections {
			folderSet[folder] = true
		}
		folders := make([]string, 0, len(folderSet))
		for folder := range folderSet {
			folders = append(folders, folder)
		}
		sort.Strings(folders)
		for _, folder := range folders {
			if _, err := os.Stat(filepath.Join(root, folder)); err != nil {
				// OpenSpec's own folders hold only what OpenSpec reads; a starter page there
				// would be taken for a spec. An empty marker keeps the folder in Git.
				if _, inside := config.Within(config.OpenSpecDir, folder); inside {
					if p, ok := regular(folder + "/.gitkeep"); ok {
						actions = append(actions, Action{Description: "Create " + folder + "/.gitkeep", Path: p, Data: []byte{}, Mode: 0o644})
					}
					continue
				}
				if p, ok := regular(folder + "/README.md"); ok {
					actions = append(actions, Action{
						Description: fmt.Sprintf("Create %s/README.md (shelf starter page)", folder),
						Path:        p,
						Data:        []byte(Template("docs-readme.md")),
						Mode:        0o644,
					})
				}
			}
		}
	}

	// OpenSpec keeps an existing config.yaml when `openspec init` runs later, so the
	// starter rules written here survive it. The file is the project's from then on.
	if applied != nil && applied.OpenSpec != nil {
		if p, ok := regular(OpenSpecConfig); ok {
			lifecycle := Template("openspec-lifecycle.yaml")
			data, err := os.ReadFile(p)
			given, unread := presetGives(root, applied.OpenSpec)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				starter := Template("openspec-config.yaml")
				text, _ := ManagedBlock(&starter, lifecycle, "hash")
				actions = append(actions, Action{Description: "Create " + OpenSpecConfig + " (test-first starter rules and the Orai lifecycle action)",
					Path: p, Data: []byte(text), Mode: 0o644})
			case err != nil:
			case unread != nil:
				notes = append(notes, OpenSpecConfig+" links presets, and whether they give the Orai lifecycle actions is unknown ("+unread.Error()+"), so the file is left as it is; run `orai setup` again once OpenSpec can read them")
			case given:
				current := string(data)
				if cleaned, found := withoutBlock(FreeOpenSpecKeys(current), "hash"); found {
					actions = append(actions, Action{Description: "Take the Orai lifecycle block out of " + OpenSpecConfig + " (a linked preset gives its actions)", Path: p, Data: []byte(cleaned), Mode: 0o644, Backup: true, Guidance: true})
				}
			case ownLifecycle(string(data)):
				notes = append(notes, OpenSpecConfig+" declares its own lifecycle, so Orai adds none; to report finished work from role sessions and check owned documents before archiving, add the orai-report and orai-docs actions under it as docs/operations.md (OpenSpec) shows")
			default:
				current := string(data)
				freed := FreeOpenSpecKeys(current)
				updated, valid := ManagedBlock(&freed, lifecycle, "hash")
				switch {
				case !valid:
					conflicts = append(conflicts, OpenSpecConfig+" has an unbalanced or duplicated orai block; fix it by hand")
				case updated != current:
					verb := "Add the Orai lifecycle block to "
					if hasBlock(current, "hash") {
						verb = "Update the Orai lifecycle block in "
					}
					actions = append(actions, Action{Description: verb + OpenSpecConfig, Path: p, Data: []byte(updated), Mode: 0o644, Backup: true, Guidance: true})
				}
			}
		}
	}

	if applied != nil && len(applied.Roles) > 0 {
		if action := mailboxAction(root, applied); action != nil {
			actions = append(actions, *action)
		}
	}

	if applied != nil {
		wt, wtNotes := roleWorkspaces(root, applied, initializing(actions), regular)
		actions = append(actions, wt...)
		notes = append(notes, wtNotes...)
	}

	blocks := []struct{ Rel, Body, Style string }{
		{"AGENTS.md", Template("agents-block.md"), "md"},
		{".gitignore", strings.Join(ignoreLines(cfg), "\n"), "hash"},
	}
	// Role guides are shared through the repository now. A block an earlier version wrote
	// to ignore them is kept, empty, so the next setup still finds its markers.
	if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(AgentsIgnore))); err == nil && hasBlock(string(data), "hash") {
		blocks = append(blocks, struct{ Rel, Body, Style string }{AgentsIgnore, "", "hash"})
	}
	if missing := untrackedGuides(root, cfg); len(missing) > 0 {
		notes = append(notes, "Commit the role guides so every computer shares them: git add "+strings.Join(missing, " "))
	}
	// What only this computer's settings add (a local role's worktree, say) cannot go in
	// the committed .gitignore, so it is ignored through the repository's own exclude file.
	// A block written earlier is kept current, down to empty once nothing local needs it.
	extra := localIgnoreLines(cfg, applied)
	written := false
	if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(LocalExclude))); err == nil {
		written = hasBlock(string(data), "hash")
	}
	if info, err := os.Stat(filepath.Join(root, ".git")); err == nil && info.IsDir() {
		if len(extra) > 0 || written {
			blocks = append(blocks, struct{ Rel, Body, Style string }{LocalExclude, strings.Join(extra, "\n"), "hash"})
		}
	} else if len(extra) > 0 {
		notes = append(notes, fmt.Sprintf("Keep these out of Git yourself (they come from %s): %s", config.LocalName, strings.Join(extra, " ")))
	}
	for _, block := range blocks {
		p, ok := regular(block.Rel)
		if !ok {
			continue
		}
		var existing *string
		if data, err := os.ReadFile(p); err == nil {
			s := string(data)
			existing = &s
		}
		updated, valid := ManagedBlock(existing, block.Body, block.Style)
		if !valid {
			conflicts = append(conflicts, block.Rel+" has an unbalanced or duplicated orai block; fix it by hand")
			continue
		}
		if existing == nil || updated != *existing {
			verb := "Create"
			if existing != nil {
				if hasBlock(*existing, block.Style) {
					verb = "Update the Orai block in"
				} else {
					verb = "Add the Orai block to"
				}
			}
			actions = append(actions, Action{
				Description: verb + " " + block.Rel,
				Path:        p,
				Data:        []byte(updated),
				Mode:        0o644,
				Backup:      existing != nil,
				Guidance:    block.Rel == "AGENTS.md",
			})
		}
	}

	if claudePath, ok := regular("CLAUDE.md"); ok {
		if _, err := os.Stat(claudePath); err != nil {
			actions = append(actions, Action{Description: "Create CLAUDE.md importing AGENTS.md", Path: claudePath, Data: []byte("@AGENTS.md\n"), Mode: 0o644})
		} else if data, rerr := os.ReadFile(claudePath); rerr == nil && !strings.Contains(string(data), "AGENTS.md") {
			notes = append(notes, "CLAUDE.md does not reference AGENTS.md; add `@AGENTS.md` so Claude sees the Orai block")
		}
	}

	localPath := filepath.Join(root, project.StateName, "project.json")
	recorded, _ := state.ReadJSON(localPath)
	recordedRoot, _ := recorded["root"].(string)
	if recorded == nil || recordedRoot != root {
		if recorded != nil {
			notes = append(notes, fmt.Sprintf("Local state was recorded for %v; saved sessions will need --fresh", recorded["root"]))
		}
		value := struct {
			Root          string `json:"root"`
			InitializedBy string `json:"initialized_by"`
			InitializedAt string `json:"initialized_at"`
		}{Root: root, InitializedBy: version.String(), InitializedAt: time.Now().Format("2006-01-02T15:04:05-07:00")}
		data := state.JSONBytes(value)
		verb := "Create"
		if recorded != nil {
			verb = "Re-bind"
		}
		actions = append(actions, Action{
			Description: verb + " local state " + project.StateName + "/project.json",
			Path:        localPath,
			Data:        data,
			Mode:        0o600,
		})
	}

	if pin := misePinNote(root); pin != "" {
		notes = append(notes, pin)
	}

	if len(conflicts) > 0 {
		return nil, nil, &Conflict{conflicts}
	}
	return actions, notes, nil
}
