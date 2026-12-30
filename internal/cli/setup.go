package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/migrate"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/setup"
	"github.com/oXpace/orai/internal/shelf"
	"github.com/oXpace/orai/internal/tools"
	"github.com/oXpace/orai/internal/uninstall"
	"github.com/oXpace/orai/internal/version"
)

const setupHelp = `usage: orai setup [--role NAME=PROVIDER[:WORKTREE] ... [--local]] [--preset NAME[:SLOT=ROLE,...]]
                  [--branch NAME] [--dry-run] [--no-tools] [--interactive | --no-interactive]
                  [--project PATH]
       orai setup --backups | --restore STAMP [--dry-run]
       orai setup --apply ID[,ID...] [--user-scope] [--dry-run]
       orai setup --uninstall [--purge] [--dry-run]

Set up the project in this folder: Git repository, orai.toml, agent instructions,
mailboxes, OpenSpec, project shelf and code graph, then a diagnosis. Safe to re-run: existing
files are kept, and only what is missing is added.

in a terminal:
  Run by a person at a terminal (not in CI, not inside a role session, not --dry-run),
  setup first asks, one numbered question at a time: add Orai to mise.toml, add roles
  (when none are declared), change the document search engine (this computer only, or
  the whole project), add [integrations.openspec] or [integrations.codegraph], remove
  other tools' guidance that repeats Orai's (AMQ skills, CodeGraph's block
  and prompt hook; items in your own folders affect every project), and apply what an
  older Orai left behind. Every default is the recommended change (add Orai and the
  integration tables, remove project items, apply leftovers); items in your own folders
  default to keep. It then shows the whole plan once and changes nothing until you pick
  Proceed; Cancel or Ctrl-D changes nothing (exit 1). If orai.toml or orai.local.toml
  changed while it asked, setup changes nothing and stops (exit 1): run it again.
  Without a terminal (an agent, CI, a role session) setup takes every default without
  asking, so both give the same result.
  --interactive         ask even when setup cannot tell a person is there (stdin must be
                        a terminal; otherwise exit 2 before reading anything)
  --no-interactive      never ask

non-interactive clean-up:
  --apply ID,...        apply exactly these of what ` + "`orai doctor`" + ` reports, without asking
                        (for a role session, an agent or CI): an older Orai's leftover by
                        its ID (setup.migrations), or another tool's guidance as
                        overlap:<path> (guidance.overlap). Only that; the rest of setup
                        does not run. Originals go to a backup run as below. One that
                        needs an answer (a choice) is refused: run setup in a terminal
  --user-scope          also allow items in your own folders (~/.agents, ~/.claude),
                        which affect every project; without it they are refused
  --dry-run             with --apply: show what would be applied, change nothing

uninstall:
  --uninstall           take out what setup put in: the Orai skill and its Claude link,
                        the Orai blocks of AGENTS.md, .gitignore, .git/info/exclude,
                        openspec/config.yaml and .codex/config.toml, a CLAUDE.md that only
                        imports AGENTS.md, and each role worktree's .miserc.local.toml.
                        Everything goes into one backup run (--restore brings it back).
                        orai.toml, role guides, role worktrees and the tools in the global
                        mise config stay (other projects use them)
  --purge               with --uninstall: also the mailboxes and Orai's local state
                        (saved conversations, logs, the QMD index), into the same run

backups:
  Every run that changes something keeps what it replaced in .orai/backups/<stamp>/
  with a manifest.json of each change (made, rewritten, edited, moved, command run).
  --backups             list the runs, newest first (runs from before 0.10 have no record
                        and cannot be restored)
  --restore STAMP       undo that run in reverse: rewritten files back, moved items back,
                        made files removed. What is there now is kept first as a new run,
                        so a restore can be undone too. An item changed since setup left
                        it is skipped (exit 1); commands such as a server stop are not
                        undone. With --dry-run it only shows the plan.

roles:
  --role NAME=PROVIDER[:WORKTREE]
                        Declare a role; repeat for more. PROVIDER is codex or claude.
                        The project's first role works in the project folder; later
                        ones default to their own worktree, .worktrees/NAME, which
                        setup adds as a git worktree on branch orai/NAME (after the
                        first commit). Give :WORKTREE to choose (":." shares the
                        project folder). A role with its own worktree gets
                        .miserc.local.toml there selecting the mise environment NAME
                        (mise.NAME.toml, created when the project uses mise).
                        Works on an existing project too: new roles are added to
                        orai.toml. A role's guide is the project's to write (point
                        guide = "..." at it); Orai never writes into one, and tells
                        each session its role, the other roles and the leader.
  --local               Declare the roles of this run in orai.local.toml instead, so
                        they exist on this computer only (see below).
  --preset manager-engineer
                        Shorthand for --role manager=codex --role engineer=claude,
                        with example guides written once for that pair. Default:
                        minimal (no roles).
  --preset manager-engineer:manager=pm,engineer=staff
                        The same pair under your own role names. The guides refer
                        to each other by those names.
  --preset manager-engineer:leader=lead
                        The leader (who sets specs and takes the decisions the pair
                        cannot) is the user by default, or a role you declare. A new
                        orai.toml writes it as leader = "...". Role sessions are told
                        the leader when they open.

shared and local settings:
  orai.toml             what the project shares, committed: collections, contexts,
                        the code graph, and the roles and defaults the team agrees on.
  orai.local.toml       this computer's own settings, next to orai.toml and never
                        committed. Optional: without it orai.toml is used as it is.
  The local file is laid over the shared one key by key. A value replaces the shared
  value; a role, collection or context that is only local is added:
      [roles.manager]             # orai.local.toml
      model = "..."               # replaces the shared model of manager, nothing else
      [integrations.shelf]
      port = 18401                # this computer uses another port
  Paths are relative to the project folder in both files. The local file cannot remove
  what orai.toml declares, and cannot set schema, name or session (the mailbox and the
  index are named from them). The merged result is checked as one declaration, and an
  error names the file. ` + "`orai doctor`" + ` (project) lists what the local file sets, and
  ` + "`orai status`" + ` shows each role's settings in effect.
  setup never writes orai.local.toml except to add a role with --local, and never
  changes what orai.toml already says.

jobs: lanes, resources and the summary task are in ` + "`orai job --help`" + `.

documents that describe code (orai.toml only):
  [docs.owners]
  "internal/cli/**" = ["docs/operations.md#Setup", "README.md"]
  Each key is a git path pattern from the project folder, each value the documents
  that describe what it matches: a file, or one section of it as FILE#HEADING (the
  heading or its GitHub anchor; subsections belong to it). A section counts as updated
  only when its own text changed. ` + "`orai doctor`" + ` (docs.stale) names a document whose
  paths changed, in commits or uncommitted, since the document last did. It is advice
  only. It clears once the document is committed again, or once a commit message ends
  with a line that says it was read and needs no correction:
      git commit --trailer 'Docs-Checked: docs/operations.md#Setup'
  A record of the file covers all its sections.
  [docs]
  ignore = ["**/*_test.go"]     # changes to these files ask nothing of a document

examples:
  orai setup --role lead=codex --role dev=claude --role reviewer=claude
  orai setup --role reviewer=claude        # add one role later
  orai setup --dry-run                     # show what would change

options:
  --branch NAME         branch for a new repository (default trunk)
  --dry-run             print the plan and change nothing
  --no-tools            files only: skip openspec init, the shelf index/server and the
                        code graph

specs:
  A new orai.toml declares [integrations.openspec]. When OpenSpec 2 or later is
  installed (the tools step installs it), setup writes a starter
  openspec/config.yaml with test-first rules (only when there is none), keeps the Orai
  lifecycle block in it (orai-report: a role session reports finished work;
  orai-docs: before archiving, update what docs.stale names; taken out when a linked
  preset gives these actions), and
  runs ` + "`openspec init --tools claude,codex --scope global`" + ` when the project or this
  computer lacks it: OpenSpec's skills go to ~/.claude/skills and ~/.agents/skills. A
  project that keeps OpenSpec's skills in the repository (or says skillsScope: project)
  keeps them: setup only makes missing openspec folders there. Role sessions get OPENSPEC_TELEMETRY=0 unless the table says telemetry = true. Remove the
  table to opt out.

code graph:
  With [integrations.codegraph], role sessions and the codegraph server they get run
  with CODEGRAPH_TELEMETRY=0 unless the table says telemetry = true. A CodeGraph daemon
  already running keeps the setting it started with until it restarts.
`

func runSetup(argv []string, stdin io.Reader, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "preset": true, "branch": true, "role": true,
		"dry-run": false, "no-tools": false, "local": false, "backups": false, "restore": true,
		"interactive": false, "no-interactive": false, "apply": true, "user-scope": false, "uninstall": false, "purge": false})
	if err != nil {
		return exitUsage, err
	}
	if len(o.args) > 0 {
		return exitUsage, usagef("setup takes no positional arguments")
	}
	if o.flag("backups") || o.has("restore") {
		return runBackups(o, stdout)
	}
	if o.flag("purge") && !o.flag("uninstall") {
		return exitUsage, usagef("--purge goes with --uninstall")
	}
	if o.flag("uninstall") {
		return runUninstall(o, stdout)
	}
	if o.has("apply") {
		return runApply(o, stdout)
	}
	if o.flag("user-scope") {
		return exitUsage, usagef("--user-scope goes with --apply")
	}
	if o.flag("interactive") && o.flag("no-interactive") {
		return exitUsage, usagef("--interactive and --no-interactive contradict each other")
	}
	if o.flag("interactive") && !terminalIn(stdin) {
		return exitUsage, usagef("--interactive needs a terminal to answer in; run `orai setup` there, or drop --interactive")
	}
	// Asked only of a person at a terminal: never of a script, CI, an agent in a role
	// session, or a dry run.
	guided := !o.flag("dry-run") && !o.flag("no-interactive") && (o.flag("interactive") ||
		(terminalIn(stdin) && terminalOut(stdout) && os.Getenv("CI") == "" && os.Getenv("ORAI_ROLE") == ""))
	if o.flag("local") && len(o.lists["role"]) == 0 {
		return exitUsage, usagef("--local goes with --role: it says where the new role is declared")
	}
	preset := o.get("preset")
	if _, err := scaffold.ResolvePreset(preset); err != nil {
		return exitUsage, usagef("%v", err)
	}
	opts := scaffold.Options{Preset: preset, Branch: o.get("branch"), Local: o.flag("local")}
	for _, text := range o.lists["role"] {
		role, err := scaffold.ParseRole(text)
		if err != nil {
			return exitUsage, usagef("%v", err)
		}
		opts.Roles = append(opts.Roles, role)
	}
	var root string
	if explicit := o.get("project"); explicit != "" {
		if root, err = filepath.Abs(explicit); err != nil {
			return 1, err
		}
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			root = resolved
		}
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		root = project.SetupTarget(cwd)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return exitUsage, usagef("not a directory: %s", root)
	}
	// Tools first (they install what the rest runs), then OpenSpec: its init creates
	// openspec/specs, which the shelf may index.
	steps := []func(*project.Project) string{
		tools.SetupStep,
		openspec.SetupStep,
		roleenv.SetupStep,
		func(p *project.Project) string { return shelf.SetupStep(p, stdout) },
		codegraph.SetupStep,
	}
	diagnose := func(p *project.Project) []doctor.Check { return Diagnose(p, false) }
	// Without a person to ask, setup takes every default: the same result (2026-12-13).
	if !o.flag("dry-run") {
		g := &setup.Guide{In: bufio.NewReader(stdin), Out: stdout, Version: version.String(), Auto: !guided, Next: setupNext(o, root),
			LookPath: exec.LookPath, MiseUse: miseUse, UsesQMD: shelf.UsesQMD, Migrations: migrate.Find,
			StopShelf: func(p *project.Project) error { return shelf.Lifecycle(p, "stop", io.Discard) }}
		code, err := setup.RunGuided(root, opts, !o.flag("no-tools"), g, steps, diagnose)
		if errors.Is(err, setup.ErrCancelled) {
			fmt.Fprintln(stdout, err.Error())
			return 1, nil
		}
		var early setup.ErrEarlyLeftover
		if errors.As(err, &early) {
			return exitUsage, usagef("%v", err)
		}
		announceRules(root, err)
		return code, err
	}
	code, err := setup.Run(root, opts, o.flag("dry-run"), !o.flag("no-tools"), stdout, steps, diagnose)
	if !o.flag("dry-run") {
		announceRules(root, err)
	}
	return code, err
}

// setupNext is the project.Next of a setup run on root: without --project, setup picks
// its folder by project.SetupTarget.
func setupNext(o options, root string) project.Next {
	if o.get("project") == "" {
		return project.Next{}
	}
	if cwd, err := os.Getwd(); err == nil && project.SetupTarget(cwd) == root {
		return project.Next{}
	}
	return project.Next{Project: root}
}

// announceRules tells the running roles once that the skill or guides they work by
// changed (#126). It never fails setup.
func announceRules(root string, setupErr error) {
	if setupErr != nil {
		return
	}
	if p, err := project.Load(root); err == nil {
		_ = runtime.AnnounceRules(p)
	}
}

// miseUse runs `mise use spec` in root (written as latest); mise writes its own file. Tests replace it.
var miseUse = func(root, spec string) error {
	cmd := exec.Command("mise", "use", spec)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// runBackups lists setup's backup runs (--backups) or undoes one (--restore STAMP).
// Neither asks anything, so both work anywhere, a role session included.
func runBackups(o options, stdout io.Writer) (int, error) {
	if o.flag("backups") && o.has("restore") {
		return exitUsage, usagef("--backups lists the runs; --restore STAMP undoes one: give one of them")
	}
	for _, other := range []string{"preset", "branch", "role", "no-tools", "local", "interactive", "no-interactive"} {
		if o.has(other) {
			return exitUsage, usagef("--%s does not go with --backups or --restore", other)
		}
	}
	// The folder is found as setup finds it, not by its orai.toml: undoing the run that
	// made orai.toml leaves none, and that restore must still be listed and undone.
	var located string
	if explicit := o.get("project"); explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return 1, err
		}
		if resolved, err := filepath.EvalSymlinks(abs); err == nil {
			abs = resolved
		}
		located = abs
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		located = project.SetupTarget(cwd)
	}
	next := setupNext(o, located)
	if o.flag("backups") {
		runs, err := backup.List(located)
		if err != nil {
			return 1, err
		}
		if len(runs) == 0 {
			fmt.Fprintln(stdout, "no setup backups in "+backup.Dir(located))
			return 0, nil
		}
		for _, r := range runs {
			if !r.Restorable {
				fmt.Fprintf(stdout, "%s  no record (before 0.10), not restorable: %s\n", r.Stamp, r.Folder)
				continue
			}
			paths := r.Paths
			more := ""
			if len(paths) > 3 {
				paths, more = paths[:3], fmt.Sprintf(" and %d more", len(r.Paths)-3)
			}
			line := fmt.Sprintf("%s  %d change(s): %s%s", r.Stamp, r.Entries, strings.Join(paths, ", "), more)
			if len(r.Paths) == 0 {
				line = fmt.Sprintf("%s  %d command(s) only, nothing to restore", r.Stamp, r.Entries)
			}
			if r.RestoreOf != "" {
				line += "  (restore of " + r.RestoreOf + ")"
			}
			fmt.Fprintln(stdout, line)
		}
		fmt.Fprintln(stdout, "Undo one: "+next.Command("orai setup --restore <stamp>")+" (--dry-run first shows what it would do).")
		return 0, nil
	}
	dry := o.flag("dry-run")
	steps, stamp, err := backup.Restore(located, o.get("restore"), version.String(), dry)
	var unknown *backup.UnknownRun
	if errors.As(err, &unknown) {
		return exitUsage, usagef("%s", next.Guidance(err.Error()))
	}
	if err != nil {
		backup.Print(stdout, steps, dry)
		if stamp != "" {
			fmt.Fprintf(stdout, "Stopped halfway. What was there before is kept as %s (%s undoes this).\n", stamp, next.Command("orai setup --restore "+stamp))
		}
		return 1, err
	}
	backup.Print(stdout, steps, dry)
	switch {
	case dry:
		fmt.Fprintln(stdout, "Preview only. Run without --dry-run to restore.")
	case stamp != "":
		fmt.Fprintf(stdout, "What was there before is kept as %s (%s undoes this).\n", stamp, next.Command("orai setup --restore "+stamp))
	}
	if backup.Skipped(steps) {
		return 1, nil
	}
	return 0, nil
}

// runApply is `orai setup --apply`: the named doctor items only, without asking (#100).
func runApply(o options, stdout io.Writer) (int, error) {
	for _, other := range []string{"role", "preset", "branch", "local", "no-tools", "interactive", "no-interactive"} {
		if o.has(other) {
			return exitUsage, usagef("--apply runs alone: drop --%s", other)
		}
	}
	root := o.get("project")
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		root = project.SetupTarget(cwd)
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return 1, err
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	code, err := setup.ApplyIDs(root, version.String(), strings.Split(o.get("apply"), ","), migrate.Find(root),
		o.flag("dry-run"), o.flag("user-scope"), setupNext(o, root), stdout)
	if code == exitUsage && err != nil {
		return exitUsage, usagef("%v", err)
	}
	return code, err
}

// runUninstall is `orai setup --uninstall`: setup in reverse, as one backup run.
func runUninstall(o options, stdout io.Writer) (int, error) {
	root := o.get("project")
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		root = cwd
	}
	p, err := project.Load(root)
	if err != nil {
		return exitUsage, err
	}
	p.Next = project.NextAt(o.get("project"), p.Root)
	for _, name := range p.Config.RoleNames() {
		if runtime.Running(p, name) {
			return 1, fmt.Errorf("role %s is running; end its session first", name)
		}
	}
	actions := uninstall.Plan(p, o.flag("purge"))
	if len(actions) == 0 {
		fmt.Fprintln(stdout, "Nothing of Orai's to take out.")
		return 0, nil
	}
	if o.flag("dry-run") {
		for _, a := range actions {
			fmt.Fprintln(stdout, "  · Would: "+a.Description)
		}
		fmt.Fprintln(stdout, "Preview only. Run without --dry-run to apply; --restore undoes it.")
		return 0, nil
	}
	run := backup.New(p.Root, version.String())
	err = scaffold.ApplyRecorded(p.Root, actions, run, func(a scaffold.Action) { fmt.Fprintln(stdout, "  ✓ "+a.Description) })
	if closeErr := run.Close(); err == nil {
		err = closeErr
	}
	if run.Stamp != "" {
		fmt.Fprintf(stdout, "Kept as %s: `%s` puts it back. orai.toml stays, so `%s` sets the project up again.\n", run.Stamp,
			p.Next.Command("orai setup --restore "+run.Stamp), p.Next.Command("orai setup"))
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}
