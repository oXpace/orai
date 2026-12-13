// Package migrate lists what older Orai versions left behind that this one handles
// differently (add-setup-migrations). Each leftover is found from files and processes
// as they are, so any computer and any number of skipped versions give the same answer,
// and one that was settled is not found again. Finding reads only; applying happens in
// the interactive `orai setup`, which keeps the originals in its backup run.
package migrate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/setup"
	"github.com/oXpace/orai/internal/shelf"
	"github.com/oXpace/orai/internal/state"
)

// StopShelf stops the project's QMD server; tests replace it.
var StopShelf = func(p *project.Project) error { return shelf.Lifecycle(p, "stop", io.Discard) }

// Component is the doctor check for leftovers no other check reports.
const Component = "setup.migrations"

var (
	schemaOne  = regexp.MustCompile(`(?m)^(\s*schema\s*=\s*)1(\s*(#.*)?)$`)
	wikiHeader = regexp.MustCompile(`(?m)^(\s*\[\s*integrations\.)wiki(\s*[\].])`)
)

// Find lists the leftovers in root, in the order they are best applied.
func Find(root string) []setup.Leftover {
	var found []setup.Leftover
	configPath := filepath.Join(root, project.ConfigName)
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return nil
	}
	if schemaOne.Match(raw) {
		found = append(found, setup.Leftover{ID: "config-schema-1", Since: "0.7.0", Owner: "project", Early: true,
			Summary: "orai.toml is in the schema 1 format, which this Orai does not read",
			Plan:    "set `schema = 2` and rename [integrations.wiki] to [integrations.shelf]; no other line changes",
			Apply:   func(run *backup.Run) error { return convertSchema(run, configPath) }})
		return found // nothing else can be read before this is settled
	}
	p, err := project.Load(root)
	if err != nil {
		var cfgErr *config.Error
		if errors.As(err, &cfgErr) && strings.Contains(err.Error(), "reserved word") {
			found = append(found, setup.Leftover{ID: "role-name-reserved", Since: "0.7.0, 0.8.0, 0.11.0, 0.12.0, 0.13.0", Owner: "project",
				Summary: "a role is named with a word Orai now reserves for a command (" + err.Error() + ")",
				Plan:    "pick a new name, change it in orai.toml (or orai.local.toml), then `orai role rename <old> <new>`"})
		}
		return found
	}

	if regs := shelf.LeftoverRegistrations(p); len(regs) > 0 {
		var where []string
		for _, r := range regs {
			where = append(where, r.File+" ("+r.Name+")")
		}
		found = append(found, setup.Leftover{ID: "shelf-registration-left", Since: "0.7.0", Owner: "shelf.registration",
			Summary: "the built-in search is in use, but " + strings.Join(where, ", ") + " still registers a shelf MCP server",
			Plan:    "remove that entry and nothing else (" + strings.Join(where, ", ") + " is shared: commit the change)",
			Apply:   func(run *backup.Run) error { return removeRegistrations(run, p.Root, regs) }})
	}
	if pid := shelf.LeftoverServer(p); pid > 0 {
		found = append(found, setup.Leftover{ID: "shelf-server-left", Since: "0.7.0",
			Summary: fmt.Sprintf("the built-in search is in use, but this project's QMD server still runs (pid %d)", pid),
			Plan:    "stop it, as `orai shelf stop` does",
			Apply: func(run *backup.Run) error {
				if err := StopShelf(p); err != nil {
					return err
				}
				return run.Ran("orai shelf stop", "not undone by --restore")
			}})
	}
	if p.Config.Shelf != nil {
		index := shelf.IndexDir(p)
		if _, err := os.Stat(index); err == nil {
			switch p.Config.Shelf.Engine {
			case "":
				found = append(found, setup.Leftover{ID: "shelf-engine-unset", Since: "0.7.1", Owner: "shelf.engine",
					Summary: "no settings file names a search engine, so QMD is used only because this computer has its index",
					Plan:    "write the engine you pick into the settings file you pick",
					Choose:  func(g *setup.Guide) (setup.Leftover, error) { return chooseEngine(g, p) }})
			case config.EngineBuiltIn:
				found = append(found, setup.Leftover{ID: "shelf-index-left", Since: "0.7.0",
					Summary: "the built-in search is in use, but the QMD index is still in .orai/shelf",
					Plan:    "move .orai/shelf into the backup (nothing is deleted)",
					Apply:   func(run *backup.Run) error { return run.Move(index) }})
			}
		}
	}
	if copied := copiedPIDs(p); len(copied) > 0 {
		found = append(found, setup.Leftover{ID: "codegraph-pid-copied", Since: "0.8.0",
			Summary: "a role worktree's code graph has the project folder's writer.pid or daemon.pid (copied by 0.8.0's `orai code init`), so its graph does not follow edits",
			Plan:    "move " + strings.Join(shownAll(p, copied), ", ") + " into the backup (not while that role runs)",
			Apply:   func(run *backup.Run) error { return movePIDs(run, p, copied) }})
	}
	return found
}

// convertSchema changes the two lines of a schema 1 orai.toml and checks the result reads.
func convertSchema(run *backup.Run, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	edited := schemaOne.ReplaceAll(data, []byte("${1}2${2}"))
	edited = wikiHeader.ReplaceAll(edited, []byte("${1}shelf${2}"))
	if _, err := config.Parse(edited); err != nil {
		return fmt.Errorf("after the change orai.toml still does not read (%v); nothing was changed", err)
	}
	return rewrite(run, path, edited)
}

// removeRegistrations takes the shelf entries out of the project's MCP settings files.
func removeRegistrations(run *backup.Run, root string, regs []shelf.Registration) error {
	byFile := map[string][]string{}
	for _, r := range regs {
		byFile[r.File] = append(byFile[r.File], r.Name)
	}
	for rel, names := range byFile {
		path := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var edited []byte
		if strings.HasSuffix(rel, ".toml") {
			text := string(data)
			for _, name := range names {
				text, _ = setup.RemoveTOMLTable(text, "mcp_servers."+name)
			}
			edited = []byte(text)
		} else {
			var doc map[string]any
			if err := json.Unmarshal(data, &doc); err != nil {
				return err
			}
			servers, _ := doc["mcpServers"].(map[string]any)
			for _, name := range names {
				delete(servers, name)
			}
			out, err := backup.JSON(doc)
			if err != nil {
				return err
			}
			edited = out
		}
		if err := rewrite(run, path, edited); err != nil {
			return err
		}
	}
	return nil
}

// chooseEngine asks which engine to write and where.
func chooseEngine(g *setup.Guide, p *project.Project) (setup.Leftover, error) {
	pick, err := g.Choose("Which engine should this project use?",
		[]string{"QMD, as now (meaning search)", "The built-in keyword search (the QMD server is stopped; the index moves into the backup later if you ask)"}, 0)
	if err != nil {
		return setup.Leftover{}, err
	}
	engine := config.EngineQMD
	if pick == 1 {
		engine = config.EngineBuiltIn
	}
	where, err := g.Choose("Where should the choice go?",
		[]string{"This computer only (" + config.LocalName + ")", "The whole project (" + project.ConfigName + ", shared)"}, 0)
	if err != nil {
		return setup.Leftover{}, err
	}
	file := filepath.Join(p.Root, config.LocalName)
	if where == 1 {
		file = filepath.Join(p.Root, project.ConfigName)
	}
	return setup.Leftover{ID: "shelf-engine-unset", Since: "0.7.1", Owner: "shelf.engine",
		Summary: "the engine is not written down",
		Plan:    fmt.Sprintf("write engine = %q into %s", engine, filepath.Base(file)),
		Apply: func(run *backup.Run) error {
			text, _ := os.ReadFile(file)
			edited, err := setup.SetTOMLKey(string(text), "integrations.shelf", "engine", strconv.Quote(engine))
			if err != nil {
				return err
			}
			if err := rewrite(run, file, []byte(edited)); err != nil {
				return err
			}
			if engine == config.EngineBuiltIn && shelf.LeftoverServer(p) > 0 {
				if err := StopShelf(p); err != nil {
					return err
				}
				return run.Ran("orai shelf stop", "not undone by --restore")
			}
			return nil
		}}, nil
}

// copiedPIDs are the writer.pid and daemon.pid files of role worktrees that hold the
// same content as the project folder's own.
func copiedPIDs(p *project.Project) []string {
	var copied []string
	folders := codegraph.Folders(p)
	for _, dir := range folders[1:] {
		for _, name := range []string{"writer.pid", "daemon.pid"} {
			mine, err := os.ReadFile(filepath.Join(dir, ".codegraph", name))
			if err != nil {
				continue
			}
			theirs, err := os.ReadFile(filepath.Join(p.Root, ".codegraph", name))
			if err == nil && string(mine) == string(theirs) {
				copied = append(copied, filepath.Join(dir, ".codegraph", name))
			}
		}
	}
	return copied
}

// movePIDs moves the copied files into the backup, refusing while a role working in that
// worktree runs (its server would lose the file it holds).
func movePIDs(run *backup.Run, p *project.Project, files []string) error {
	for _, name := range p.Config.RoleNames() {
		role := p.Config.Roles[name]
		dir := filepath.Join(p.Root, role.Worktree)
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			dir = resolved
		}
		for _, f := range files {
			if strings.HasPrefix(f, dir+string(filepath.Separator)) && state.Locked(p.RoleFiles(name)) {
				return fmt.Errorf("role %s is running in %s; end it, then apply this again", name, dir)
			}
		}
	}
	for _, f := range files {
		if err := run.Move(f); err != nil {
			return err
		}
	}
	return nil
}

func shownAll(p *project.Project, paths []string) []string {
	out := make([]string, len(paths))
	for i, path := range paths {
		if rel, err := filepath.Rel(p.Root, path); err == nil && !strings.HasPrefix(rel, "..") {
			path = rel
		}
		out[i] = path
	}
	return out
}

// rewrite replaces a file, keeping the original in the run first.
func rewrite(run *backup.Run, path string, data []byte) error {
	kept, err := run.Save(path)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		return err
	}
	if kept == "" {
		return run.Created(path, data)
	}
	return run.Changed(path, backup.OpEdit, kept, data)
}

// Check is the doctor line for the leftovers no other check reports.
func Check(found []setup.Leftover) doctor.Check {
	var names []string
	var detail []map[string]any
	for _, l := range found {
		if l.Owner != "" {
			continue
		}
		names = append(names, l.ID+" ("+l.Summary+")")
		detail = append(detail, map[string]any{"id": l.ID, "since": l.Since, "applies": l.Apply != nil || l.Choose != nil})
	}
	if len(names) == 0 {
		return doctor.New(Component, doctor.Healthy, "nothing left from older Orai versions", "")
	}
	return doctor.New(Component, doctor.Degraded, "left from older Orai versions: "+strings.Join(names, "; "),
		"`orai setup` in a terminal asks about each one and applies the ones you pick, keeping a backup"+applyHint(found)).
		WithDetail(map[string]any{"leftovers": detail})
}

// Annotate adds to the checks that already report a leftover's symptom that the
// interactive setup can settle it, so the same leftover is never reported twice.
func Annotate(checks []doctor.Check, found []setup.Leftover) []doctor.Check {
	owners := map[string]bool{}
	for _, l := range found {
		if l.Owner != "" && (l.Apply != nil || l.Choose != nil) {
			owners[l.Owner] = true
		}
	}
	for i, c := range checks {
		if !owners[c.Component] || (c.Status == doctor.Healthy && c.NextAction == "") {
			continue
		}
		hint := ""
		for _, l := range found {
			if l.Owner == c.Component && l.Apply != nil {
				hint = " (without asking: `orai setup --apply " + l.ID + "`)"
			}
		}
		switch {
		case c.NextAction == "":
			checks[i].NextAction = "`orai setup` in a terminal settles it, keeping a backup" + hint
		case !strings.Contains(c.NextAction, "`orai setup` in a terminal"):
			checks[i].NextAction = c.NextAction + "; or `orai setup` in a terminal settles it, keeping a backup" + hint
		}
	}
	return checks
}

// applyHint names the non-interactive command for the leftovers --apply can take.
func applyHint(found []setup.Leftover) string {
	var ids []string
	for _, l := range found {
		if l.Owner == "" && l.Apply != nil {
			ids = append(ids, l.ID)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	return "; without asking: `orai setup --apply " + strings.Join(ids, ",") + "`"
}
