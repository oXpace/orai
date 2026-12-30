package setup

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/style"
)

// The interactive setup asks every question first, shows the whole plan once, and
// changes nothing before the person picks "proceed". Every default is the recommended
// change (2026-12-13: a default that keeps things as they are need not be asked), and
// the non-interactive setup takes every default (Guide.Auto), so both give the same
// result. Items in the user's own folders default to "keep": they affect every project.

// releaseVersion matches a released Orai's version; a development build (dev, or a
// pseudo-version from a checkout) is never pinned.
var releaseVersion = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`)

// ErrChanged is a settings file that changed after the questions read it: the answers
// were given for what it held before, so nothing was changed.
type ErrChanged struct {
	Name string
	Next project.Next
}

func (e ErrChanged) Error() string {
	return e.Name + " changed while setup was asking; nothing was changed. " + e.Next.Guidance("Run `orai setup` again")
}

// ErrCancelled is a cancel at the summary, or the input ending: nothing was changed.
var ErrCancelled = errors.New("setup cancelled; nothing was changed")

// Guide is what the interactive setup needs from outside this package. Tests replace
// the commands and processes.
type Guide struct {
	In      *bufio.Reader
	Out     io.Writer
	Version string
	// LookPath finds mise; MiseUse runs `mise use <spec>` in root (written as latest).
	LookPath func(string) (string, error)
	MiseUse  func(root, spec string) error
	// UsesQMD reports the engine in effect; StopShelf stops the project's QMD server.
	UsesQMD   func(*project.Project) bool
	StopShelf func(*project.Project) error
	// Migrations finds the version leftovers (add-setup-migrations); may be nil.
	Migrations func(root string) []Leftover
	// Auto takes every default without asking: the non-interactive setup.
	Auto bool
	// Next writes the commands setup names to run next.
	Next project.Next
}

// choose asks question with numbered options and returns the picked one (from 0). An
// empty line picks def; anything else not on the list asks again; the input ending is
// ErrCancelled.
func (g *Guide) choose(question string, options []string, def int) (int, error) {
	if g.Auto {
		return def, nil
	}
	for {
		fmt.Fprintln(g.Out, "\n"+question)
		for i, option := range options {
			mark := ""
			if i == def {
				mark = " (default)"
			}
			fmt.Fprintf(g.Out, "  %d) %s%s\n", i+1, option, mark)
		}
		fmt.Fprint(g.Out, "> ")
		line, err := g.In.ReadString('\n')
		if err != nil && (line == "" || !errors.Is(err, io.EOF)) {
			fmt.Fprintln(g.Out)
			return 0, ErrCancelled
		}
		answer := strings.TrimSpace(line)
		if answer == "" {
			return def, nil
		}
		if n, convErr := strconv.Atoi(answer); convErr == nil && n >= 1 && n <= len(options) {
			return n - 1, nil
		}
		fmt.Fprintf(g.Out, "Answer with a number from 1 to %d, or Enter for the default.\n", len(options))
		if err != nil {
			return 0, ErrCancelled
		}
	}
}

// Choose is choose for the questions other packages add (a leftover's own question).
func (g *Guide) Choose(question string, options []string, def int) (int, error) {
	return g.choose(question, options, def)
}

// line reads one line; the input ending is ErrCancelled.
func (g *Guide) line(prompt string) (string, error) {
	if g.Auto {
		return "", nil
	}
	fmt.Fprint(g.Out, prompt)
	text, err := g.In.ReadString('\n')
	if err != nil && text == "" {
		fmt.Fprintln(g.Out)
		return "", ErrCancelled
	}
	return strings.TrimSpace(text), nil
}

// fileEdit is a line edit of a settings file the person picked.
type fileEdit struct {
	path, why string
	data      []byte
}

// answers are the choices of one round of questions.
type answers struct {
	opts     scaffold.Options
	pin      string // the spec for `mise use`, "" for none
	edits    []fileEdit
	stop     bool     // stop the project's QMD server
	remove   []string // overlap items picked for removal (paths)
	removals map[string]scaffold.Overlap
	fixes    []Leftover // version leftovers picked
	notes    []string
	read     []settingsFile // the settings files as this round read them
}

// settingsFile is a settings file's content at one moment; content is nil without one.
type settingsFile struct {
	path    string
	content []byte
	failed  bool // it is there but could not be read
}

func readSettings(root string) []settingsFile {
	var files []settingsFile
	for _, name := range []string{project.ConfigName, config.LocalName} {
		f := settingsFile{path: filepath.Join(root, name)}
		data, err := os.ReadFile(f.path)
		if err == nil {
			f.content = append([]byte{}, data...) // never nil: an empty file is a file
		}
		f.failed = err != nil && !errors.Is(err, os.ErrNotExist)
		files = append(files, f)
	}
	return files
}

// unchanged is ErrChanged for the first settings file that no longer holds what this
// round of questions read.
func (a *answers) unchanged(root string, next project.Next) error {
	for i, now := range readSettings(root) {
		was := a.read[i]
		if (was.content == nil) != (now.content == nil) || !bytes.Equal(was.content, now.content) || was.failed != now.failed {
			return ErrChanged{filepath.Base(now.path), next}
		}
	}
	return nil
}

// ask runs every question once.
func (g *Guide) ask(root string, base scaffold.Options) (*answers, error) {
	a := &answers{opts: base, removals: map[string]scaffold.Overlap{}, read: readSettings(root)}
	configPath, shared := a.read[0].path, a.read[0].content
	hasConfig := shared != nil

	// Version leftovers that must be settled before the settings can be read (schema 1).
	var leftovers []Leftover
	if g.Migrations != nil {
		leftovers = g.Migrations(root)
	}
	for _, l := range leftovers {
		if !l.Early {
			continue
		}
		if err := g.askLeftover(a, l); err != nil {
			return nil, err
		}
	}

	// 1. Pin Orai.
	if version, pinned, source := scaffold.OraiPin(root); !source && releaseVersion.MatchString(g.Version) {
		_, miseErr := g.LookPath("mise")
		switch {
		case pinned && version != "latest" && version != "":
			a.notes = append(a.notes, fmt.Sprintf("mise pins Orai %s, so `orai upgrade` leaves it; to follow the latest: `mise use %s`", version, scaffold.InstallSpec))
		case pinned:
		case miseErr != nil:
			a.notes = append(a.notes, "mise is not installed, so Orai is not in this project's mise.toml: https://mise.jdx.dev, then `mise use "+scaffold.InstallSpec+"`")
		default:
			spec := scaffold.InstallSpec
			pick, err := g.choose("This project's mise.toml does not list Orai. Add it (latest), so everyone on it installs Orai with `mise install`?",
				[]string{"Leave it out", "Add it (`mise use " + spec + "`)"}, 1)
			if err != nil {
				return nil, err
			}
			if pick == 1 {
				a.pin = spec
			}
		}
	}

	// 2. Roles, when none are declared and none were given.
	var cfg *config.Config
	if hasConfig {
		cfg, _ = config.LoadWithLocal(configPath, filepath.Join(root, config.LocalName))
	}
	if len(base.Roles) == 0 && base.Preset == "" && (!hasConfig || (cfg != nil && len(cfg.Roles) == 0)) {
		pick, err := g.choose("No roles are declared. Add some?",
			[]string{"No roles for now (search and diagnosis work without them)", "The manager-engineer preset (manager on Codex, engineer on Claude)", "Name them myself (NAME=PROVIDER[:WORKTREE], one per line)"}, 0)
		if err != nil {
			return nil, err
		}
		switch pick {
		case 1:
			a.opts.Preset = "manager-engineer"
		case 2:
			for {
				text, err := g.line("role (empty line to finish)> ")
				if err != nil {
					return nil, err
				}
				if text == "" {
					break
				}
				role, perr := scaffold.ParseRole(text)
				if perr != nil {
					fmt.Fprintln(g.Out, perr)
					continue
				}
				a.opts.Roles = append(a.opts.Roles, role)
			}
		}
	}

	// 3. The search engine, for a project whose shelf is configured.
	if cfg != nil && cfg.Shelf != nil {
		p, err := project.Load(root)
		if err == nil {
			current, other, otherName := config.EngineBuiltIn, config.EngineQMD, "QMD (meaning search; needs QMD and its models on each computer)"
			currentName := "the built-in keyword search"
			if g.UsesQMD(p) {
				current, other, otherName = config.EngineQMD, config.EngineBuiltIn, "the built-in keyword search (no index or server)"
				currentName = "QMD"
			}
			pick, err := g.choose("Documents are searched with "+currentName+". Change the engine?",
				[]string{"Keep " + currentName, "Switch to " + otherName}, 0)
			if err != nil {
				return nil, err
			}
			if pick == 1 {
				where, err := g.choose("Where should the choice go?",
					[]string{"This computer only (" + config.LocalName + ")", "The whole project (" + project.ConfigName + ", shared)"}, 0)
				if err != nil {
					return nil, err
				}
				target := a.read[1]
				if where == 1 {
					target = a.read[0]
				}
				file := target.path
				edited, err := SetTOMLKey(string(target.content), "integrations.shelf", "engine", strconv.Quote(other))
				if err != nil {
					return nil, err
				}
				a.edits = append(a.edits, fileEdit{file, "engine = \"" + other + "\"", []byte(edited)})
				if other == config.EngineBuiltIn && current == config.EngineQMD {
					a.stop = true
				}
			}
		}
	}

	// 4, 5. OpenSpec and the code graph, for an orai.toml that lacks them (and reads: an
	// early leftover rewrites it first, and the next setup asks).
	if hasConfig && cfg != nil {
		text := string(shared)
		for _, table := range []struct{ name, what string }{
			{"integrations.openspec", "OpenSpec (specs and changes; setup runs `openspec init` when it is installed)"},
			{"integrations.codegraph", "the code graph (CodeGraph; setup builds the graph when it is installed)"},
		} {
			if HasTOMLTable(text, table.name) {
				continue
			}
			pick, err := g.choose("orai.toml does not declare "+table.what+". Add ["+table.name+"]?",
				[]string{"Leave it out", "Add it"}, 1)
			if err != nil {
				return nil, err
			}
			if pick == 1 {
				text = AppendTOMLTable(text, table.name)
			}
		}
		if text != string(shared) {
			// Fold into an engine edit of the same file, so the summary shows one change.
			merged := false
			for i := range a.edits {
				if a.edits[i].path == configPath {
					edited, err := SetTOMLKey(text, "integrations.shelf", "engine", strings.TrimPrefix(a.edits[i].why, "engine = "))
					if err != nil {
						return nil, err
					}
					a.edits[i].data, a.edits[i].why, merged = []byte(edited), a.edits[i].why+", new tables", true
				}
			}
			if !merged {
				a.edits = append(a.edits, fileEdit{configPath, "new tables", []byte(text)})
			}
		}
	}

	// 6. Other tools' guidance that repeats Orai's: the project's first, then the user's.
	overlaps := scaffold.FindOverlaps(root)
	for _, user := range []bool{false, true} {
		for _, o := range overlaps {
			if o.User != user {
				continue
			}
			items := []string{o.Path}
			if o.Kind == scaffold.OverlapSkills {
				items = o.Items
			}
			for _, item := range items {
				where := "in this project"
				if user {
					where = "in your own folders: removing it affects every project, not just this one"
				}
				what := o.What
				if o.Kind == scaffold.OverlapSkills {
					what = strings.SplitN(o.What, ":", 2)[0]
					if target, err := os.Readlink(item); err == nil {
						what += "; a link to " + target + " (only the link moves)"
					}
				}
				if o.Kind == scaffold.OverlapBlock {
					what += ". `codegraph install --refresh` or `codegraph upgrade` may write it back"
				}
				def := 1
				if user {
					def = 0 // every project reads it: removed only when a person picks it
				}
				pick, err := g.choose(fmt.Sprintf("%s (%s)\n  %s\nRemove it? A backup is kept, and `orai setup --restore` puts it back.", item, where, what),
					[]string{"Keep it", "Remove it"}, def)
				if err != nil {
					return nil, err
				}
				if pick == 1 {
					a.remove = append(a.remove, item)
					a.removals[item] = o
				}
			}
		}
	}

	// 7. Version leftovers.
	for _, l := range leftovers {
		if l.Early {
			continue
		}
		if err := g.askLeftover(a, l); err != nil {
			return nil, err
		}
	}
	return a, nil
}

// summary prints the whole plan of one round.
func (g *Guide) summary(root string, a *answers, actions []scaffold.Action) {
	fmt.Fprintln(g.Out, "\nThis is what setup will do:")
	shown := func(path string) string {
		if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
		return path
	}
	count := 0
	for _, e := range a.edits {
		fmt.Fprintf(g.Out, "  · Edit %s (%s; only those lines)\n", shown(e.path), e.why)
		count++
	}
	for _, action := range actions {
		fmt.Fprintln(g.Out, "  · "+action.Description)
		count++
	}
	if len(a.edits) > 0 {
		fmt.Fprintln(g.Out, "  · and whatever the new settings need (the same files setup always manages)")
	}
	if a.stop {
		fmt.Fprintln(g.Out, "  · Stop this project's QMD server (the index in .orai/shelf stays)")
		count++
	}
	for _, item := range a.remove {
		o := a.removals[item]
		switch o.Kind {
		case scaffold.OverlapBlock:
			fmt.Fprintf(g.Out, "  · Remove the CodeGraph block from %s\n", item)
		case scaffold.OverlapHook:
			fmt.Fprintf(g.Out, "  · Remove the codegraph UserPromptSubmit hook from %s (the file is rewritten with 2-space indentation)\n", item)
		default:
			fmt.Fprintf(g.Out, "  · Move %s into .orai/backups/\n", item)
		}
		count++
	}
	for _, l := range a.fixes {
		fmt.Fprintf(g.Out, "  · %s: %s\n", l.ID, l.Plan)
		count++
	}
	if a.pin != "" {
		fmt.Fprintf(g.Out, "  · Run `mise use %s` (mise writes its own file; it is backed up first)\n", a.pin)
		count++
	}
	if count == 0 {
		fmt.Fprintln(g.Out, "  · nothing beyond what setup always checks")
	}
	fmt.Fprintln(g.Out, g.Next.Guidance("Originals go to .orai/backups/<time>/; `orai setup --backups` lists them and `orai setup --restore <time>` undoes a run."))
	for _, note := range a.notes {
		fmt.Fprintln(g.Out, "  ! "+note)
	}
}

// RunGuided is the interactive `orai setup`.
func RunGuided(root string, opts scaffold.Options, tools bool, g *Guide,
	steps []func(*project.Project) string, diagnose func(*project.Project) []doctor.Check) (int, error) {
	var a *answers
	for {
		var err error
		if a, err = g.ask(root, opts); err != nil {
			return 1, err
		}
		actions, _, err := planWith(root, a)
		if err != nil && !early(a) {
			return 1, err
		}
		if err != nil {
			// The settings cannot be read until the early leftover is applied; the rest of
			// setup is planned and shown as it runs.
			actions = nil
			a.notes = append(a.notes, "the rest of setup runs once orai.toml reads again")
		}
		if !g.Auto {
			g.summary(root, a, actions)
		}
		pick, err := g.choose("Go ahead?", []string{"Proceed", "Choose again", "Cancel"}, 0)
		if err != nil {
			return 1, err
		}
		if pick == 2 {
			return 1, ErrCancelled
		}
		if pick == 0 {
			break
		}
	}
	// The edits were made from what the questions read, so writing them over a file that
	// someone changed since would lose that change (#234). Before anything is written.
	if err := a.unchanged(root, g.Next); err != nil {
		return 1, err
	}
	out := g.Out
	fmt.Fprintln(out)
	run := backup.New(root, g.Version)
	failed := false
	code, err := func() (int, error) {
		for _, fix := range a.fixes {
			if fix.Early {
				if err := applyLeftover(run, fix); err != nil {
					mark(out, "✗", style.Red, fix.ID+": "+err.Error())
					failed = true
				} else {
					mark(out, "✓", style.Green, "Applied: "+fix.ID)
				}
			}
		}
		for _, e := range a.edits {
			if err := editFile(root, run, e); err != nil {
				return 1, err
			}
			mark(out, "✓", style.Green, "Edited: "+run.Shown(e.path)+" ("+e.why+")")
		}
		actions, notes, err := scaffold.Plan(root, a.opts)
		if err != nil {
			return 1, err
		}
		if err := scaffold.ApplyRecorded(root, actions, run, func(action scaffold.Action) {
			mark(out, "✓", style.Green, "Applied: "+action.Description)
		}); err != nil {
			return 1, err
		}
		if len(actions) == 0 && len(a.edits) == 0 && len(a.fixes) == 0 && len(a.remove) == 0 && a.pin == "" && !a.stop {
			mark(out, "✓", style.Green, "Files already current.")
		}
		if a.stop {
			if p, err := project.Load(root); err == nil {
				if err := g.StopShelf(p); err != nil {
					mark(out, "✗", style.Red, "Stopping the QMD server failed: "+err.Error())
					failed = true
				} else {
					_ = run.Ran("orai shelf stop", "not undone by --restore")
					mark(out, "✓", style.Green, "Stopped this project's QMD server")
				}
			}
		}
		for _, item := range a.remove {
			if err := removeOverlap(run, item, a.removals[item]); err != nil {
				mark(out, "✗", style.Red, item+": "+err.Error())
				failed = true
				continue
			}
			mark(out, "✓", style.Green, "Removed: "+item)
		}
		for _, fix := range a.fixes {
			if fix.Early {
				continue
			}
			if err := applyLeftover(run, fix); err != nil {
				mark(out, "✗", style.Red, fix.ID+": "+err.Error())
				failed = true
				continue
			}
			mark(out, "✓", style.Green, "Applied: "+fix.ID)
		}
		pinned := false
		if a.pin != "" {
			if err := pin(root, run, g, a.pin); err != nil {
				mark(out, "✗", style.Red, "mise use "+a.pin+": "+err.Error())
				failed = true
			} else {
				pinned = true
				mark(out, "✓", style.Green, "Added Orai to mise.toml: mise use "+a.pin)
			}
		}
		for _, note := range notes {
			// Setup's own pin advice: said better by the guided note when mise is missing,
			// and no longer true once the pin was made.
			if strings.Contains(note, "does not list Orai") && (hasNote(a.notes, "mise is not installed") || pinned) {
				continue
			}
			a.notes = append(a.notes, note)
		}
		code, err := finish(root, g.Next, tools, out, steps, diagnose, a.notes)
		return code, err
	}()
	if closeErr := run.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	if run.Stamp != "" {
		fmt.Fprintf(out, "This run is kept as %s: `%s` undoes it.\n", run.Stamp, g.Next.Command("orai setup --restore "+run.Stamp))
	}
	if failed && code == 0 {
		code = 1
	}
	return code, err
}

// planWith is the file plan the answers lead to, before the settings edits (which only
// add what those settings need).
func planWith(root string, a *answers) ([]scaffold.Action, []string, error) {
	return scaffold.Plan(root, a.opts)
}

// editFile writes one picked settings edit, keeping the original first, and reads the
// settings back; an edit that breaks them is put back and reported.
func editFile(root string, run *backup.Run, e fileEdit) error {
	kept, err := run.Save(e.path)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(e.path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.WriteFile(e.path, e.data, mode); err != nil {
		return err
	}
	if _, err := config.LoadWithLocal(filepath.Join(root, project.ConfigName), filepath.Join(root, config.LocalName)); err != nil {
		if kept != "" {
			original, _ := os.ReadFile(filepath.Join(run.Folder, filepath.FromSlash(kept)))
			_ = os.WriteFile(e.path, original, mode)
		} else {
			_ = os.Remove(e.path)
		}
		return fmt.Errorf("editing %s broke the settings, so it was put back: %v", e.path, err)
	}
	op := backup.OpEdit
	if kept == "" {
		return run.Created(e.path, e.data)
	}
	return run.Changed(e.path, op, kept, e.data)
}

// removeOverlap takes one piece of another tool's guidance out, keeping it in run.
func removeOverlap(run *backup.Run, item string, o scaffold.Overlap) error {
	switch o.Kind {
	case scaffold.OverlapSkills:
		return run.Move(item)
	case scaffold.OverlapBlock:
		data, err := os.ReadFile(item)
		if err != nil {
			return err
		}
		edited, ok := RemoveBlock(string(data), scaffold.CodegraphMarkers[0], scaffold.CodegraphMarkers[1])
		if !ok {
			return errors.New("the CodeGraph markers are not paired; nothing was changed")
		}
		return rewrite(run, item, []byte(edited))
	case scaffold.OverlapHook:
		data, err := os.ReadFile(item)
		if err != nil {
			return err
		}
		edited, ok, err := RemovePromptHook(data, "codegraph")
		if err != nil || !ok {
			return fmt.Errorf("no codegraph hook to remove (%v)", err)
		}
		return rewrite(run, item, edited)
	}
	return fmt.Errorf("unknown kind %q", o.Kind)
}

// rewrite replaces a file someone else owns, keeping the original first.
func rewrite(run *backup.Run, path string, data []byte) error {
	kept, err := run.Save(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, info.Mode().Perm()); err != nil {
		return err
	}
	return run.Changed(path, backup.OpEdit, kept, data)
}

// pin runs `mise use` with the project's mise files kept first, and records what
// mise wrote, so --restore can take the pin back.
func pin(root string, run *backup.Run, g *Guide, spec string) error {
	before := map[string]string{}
	for _, name := range scaffold.MiseFiles() {
		path := filepath.Join(root, name)
		kept, err := run.Save(path)
		if err != nil {
			return err
		}
		if kept != "" {
			before[path] = kept
		}
	}
	if err := g.MiseUse(root, spec); err != nil {
		return err
	}
	if err := run.Ran("mise use "+spec, "--restore puts the mise files back; run `mise install` after"); err != nil {
		return err
	}
	for _, name := range scaffold.MiseFiles() {
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if kept, ok := before[path]; ok {
			original, _ := os.ReadFile(filepath.Join(run.Folder, filepath.FromSlash(kept)))
			if string(original) != string(data) {
				if err := run.Changed(path, backup.OpUpdate, kept, data); err != nil {
					return err
				}
			}
		} else if err := run.Created(path, data); err != nil {
			return err
		}
	}
	return nil
}

func hasNote(notes []string, part string) bool {
	for _, n := range notes {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

// early reports whether a picked leftover must be applied before the settings read.
func early(a *answers) bool {
	for _, l := range a.fixes {
		if l.Early {
			return true
		}
	}
	return false
}
