// Package cli parses arguments, prints results and maps errors to exit codes:
// 0 success; 1 runtime failure (doctor: degraded); 2 usage/config error;
// 3 doctor: a core component is blocked.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/oXpace/orai/internal/channel"
	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/migrate"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/setup"
	"github.com/oXpace/orai/internal/shelf"
	"github.com/oXpace/orai/internal/version"
)

const exitUsage = 2

const runHelp = `usage: orai run <role> [--fresh] [--dry-run] [--quiet] [--project PATH]
       orai <role> ...

Start a role in this terminal, resuming exactly the conversation Orai captured for it.

  --fresh               start a new conversation (the old one stays with the provider)
  --dry-run             print the command, paths and mailbox; start nothing
  -q, --quiet           no summary at start and end; warnings and errors still show

Orai prints to stderr: three lines at start, and at exit how to continue, with a
warning only if something went wrong. Color follows the terminal and NO_COLOR.
`

const statusHelp = `usage: orai status [role] [--json] [--project PATH]

Prints each role's session state as a table to read (one role when named). A role stopped
with Ctrl+Z in its terminal shows 일시정지: it holds the role but answers nothing and
receives no notification (run fg there). Open requests and OpenSpec changes are in
` + "`orai board`" + `.

--json prints JSON instead (for scripts; a list, with one entry when a role is named): the settings in effect (provider, worktree, model, effort)
and which of them orai.local.toml set ("local"; "." means the whole role), whether it
is running, its saved session, whether notifications can be delivered, the last
delivery error, pending mail, and with QMD its part in keeping the index in step
("autosync": looking, standing by, off). "suspended": true marks a running role whose
session is stopped (Ctrl+Z).
`

func init() {
	setup.Leftovers = migrate.Find
	runtime.MCPServers = func(p *project.Project, role config.Role) map[string]map[string]any {
		servers := shelf.MCPServers(p, role.Provider)
		for name, entry := range codegraph.MCPServers(p, role) {
			servers[name] = entry
		}
		return servers
	}
	runtime.Background = func(ctx context.Context, p *project.Project, role config.Role) {
		shelf.AutoSync(ctx, p, role.Name)
	}
	runtime.AutoSyncRole = shelf.AutoSyncRole
}

// Main runs the CLI and returns the process exit code.
func Main(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	mail.SecretWarnings = stderr
	defer func() { mail.SecretWarnings = nil }()
	code, err := dispatch(argv, stdin, stdout, stderr)
	if err == nil {
		return code
	}
	fmt.Fprintln(stderr, "orai: "+err.Error())
	var usage *UsageError
	var cfgErr *config.Error
	var runUsage *runtime.UsageError
	var migration *runtime.MigrationError
	var conflict *scaffold.Conflict
	if errors.As(err, &usage) || errors.As(err, &cfgErr) || errors.As(err, &runUsage) || errors.As(err, &migration) || errors.As(err, &conflict) ||
		project.IsNotFound(err) {
		return exitUsage
	}
	if code == 0 {
		code = 1
	}
	return code
}

func dispatch(argv []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	index, word := firstWord(argv)
	switch {
	case word == "--version" || word == "version":
		fmt.Fprintln(stdout, "orai "+version.String())
		return 0, nil
	case word == "" || word == "-h" || word == "--help" || word == "help":
		fmt.Fprint(stdout, help)
		if word == "" {
			return exitUsage, nil
		}
		return 0, nil
	case strings.HasPrefix(word, "-"):
		return exitUsage, usagef("unrecognized option %s", word)
	case !commands[word]:
		// `orai <role> ...` is short for `orai run <role> ...`.
		argv = append(append(append([]string{}, argv[:index]...), "run"), argv[index:]...)
		word = "run"
	}
	rest := append(append([]string{}, argv[:index]...), argv[index+1:]...)
	if text, ok := commandHelp[word]; ok && wantsHelp(rest) {
		fmt.Fprint(stdout, text)
		return 0, nil
	}
	switch word {
	case "setup":
		return runSetup(rest, stdin, stdout)
	case "upgrade":
		return runUpgrade(rest, stdout)
	case "run":
		return runRole(rest, stdout, stderr)
	case "status":
		return withProject(rest, map[string]bool{"json": false, "changes": false}, func(p *project.Project, o options) (int, error) {
			if o.flag("changes") {
				return exitUsage, usagef("--changes moved: `orai board --changes`")
			}
			switch len(o.args) {
			case 0:
				if o.flag("json") {
					return 0, runtime.Status(p, stdout)
				}
				// Text by default: each role's table, as `orai status <role>` shows it.
				names := p.Config.RoleNames()
				if len(names) == 0 {
					fmt.Fprintln(stdout, p.Next.Guidance("no roles in orai.toml; `orai setup --role NAME=PROVIDER` adds one"))
					return 0, nil
				}
				if err := runtime.StatusRoles(p, stdout); err != nil {
					return 1, err
				}
				return 0, nil
			case 1:
				if o.flag("json") {
					return 0, runtime.StatusOf(p, o.args[0], stdout)
				}
				return 0, runtime.StatusRole(p, o.args[0], stdout)
			}
			return exitUsage, usagef("usage: orai status [role] [--json]")
		})
	case "doctor":
		return runDoctor(rest, stdout)
	case "msg":
		return runMessage(rest, stdin, stdout)
	case "inbox", "send", "reply":
		// The same commands as `orai msg <action>`, one word shorter.
		return runMessage(append([]string{word}, rest...), stdin, stdout)
	case "search":
		return runSearch(rest, stdout)
	case "read":
		return runRead(rest, stdout)
	case "trace":
		return runTrace(rest, stdout)
	case "board":
		return runBoard(rest, stdout)
	case "handoff":
		return runHandoff(rest, stdin, stdout)
	case "code":
		return runCode(rest, stdout)
	case "job":
		return runJob(rest, stdout, stderr)
	case "todo":
		return runTodo(rest, stdin, stdout)
	case "role":
		return runRoleCommand(rest, stdout)
	case "review":
		return runReview(rest, stdin, stdout)
	case "shelf":
		if o, err := parse(rest, map[string]bool{"project": true}); err == nil && len(o.args) == 0 {
			fmt.Fprint(stdout, shelfHelp)
			return exitUsage, nil
		}
		return withProject(rest, nil, func(p *project.Project, o options) (int, error) {
			if len(o.args) != 1 || !shelfActions[o.args[0]] {
				return exitUsage, usagef("usage: orai shelf init|recover|sync|refresh|check|stop (`orai shelf --help` explains each)")
			}
			return 0, shelf.Lifecycle(p, o.args[0], stdout)
		})
	case "_capture":
		// The hook command names no project: a role session carries it in ORAI_PROJECT,
		// whatever folder the session moved to. Outside one there is nothing to capture.
		if !hasFlag(rest, "project") {
			root := os.Getenv("ORAI_PROJECT")
			if root == "" {
				return 0, nil
			}
			rest = append([]string{"--project", root}, rest...)
		}
		// The turn hooks (Interrupt, StopFailure, Stop) only record; they must never fail:
		// a Stop hook that exits 2 keeps Claude from ending the turn.
		input, err := io.ReadAll(stdin)
		if err != nil {
			return 0, nil
		}
		var event struct {
			Name string `json:"hook_event_name"`
		}
		_ = json.Unmarshal(input, &event)
		code, err := withProject(rest, nil, func(p *project.Project, _ options) (int, error) {
			return 0, runtime.Capture(p, bytes.NewReader(input), stdout)
		})
		if event.Name != "" && event.Name != "SessionStart" {
			return 0, nil
		}
		return code, err
	case "_channel":
		ch, err := channel.FromEnv(version.String())
		if err != nil {
			return 1, err
		}
		return 0, ch.Run(stdin, stdout)
	}
	return exitUsage, usagef("unknown command %s", word)
}

// wantsHelp reports whether argv asks for help: `-h`/`--help` in flag position (not
// after `--`, and not as the value of the preceding flag, e.g. `--body --help`).
func wantsHelp(argv []string) bool {
	o, _ := parse(argv, map[string]bool{"project": true, "preset": true, "branch": true, "role": true, "as": true,
		"limit": true, "body": true, "file": true, "kind": true, "thread": true, "in": true, "also": true, "timeout": true, "wait-timeout": true, "name": true, "before": true, "since": true,
		"dry-run": false, "no-tools": false, "local": false, "fresh": false, "quiet": false, "q": false, "deep": false, "json": false, "peek": false, "headers": false, "again": false, "all": false})
	return o.flag("help")
}

func withProject(argv []string, spec map[string]bool, fn func(*project.Project, options) (int, error)) (int, error) {
	full := map[string]bool{"project": true}
	for k, v := range spec {
		full[k] = v
	}
	o, err := parse(argv, full)
	if err != nil {
		return exitUsage, err
	}
	target := o.get("project")
	if target == "" {
		if target, err = os.Getwd(); err != nil {
			return 1, err
		}
	}
	p, err := project.Load(target)
	if err != nil {
		return exitUsage, err
	}
	p.Next = project.NextAt(o.get("project"), p.Root)
	code, err := fn(p, o)
	return code, guided(p, err)
}

// guidedError is an error whose message names commands to run on p.
type guidedError struct {
	error
	text string
}

func (e guidedError) Error() string { return e.text }
func (e guidedError) Unwrap() error { return e.error }

// guided rewrites the commands an error names; a usage line stays as it is.
func guided(p *project.Project, err error) error {
	var usage *UsageError
	if err == nil || errors.As(err, &usage) {
		return err
	}
	if text := p.Next.Guidance(err.Error()); text != err.Error() {
		return guidedError{err, text}
	}
	return err
}

// terminalIn and terminalOut report whether setup talks to a person: a character
// device that is not the null device (a child with no stdin reads /dev/null, which is a
// character device too). Tests replace them.
var terminalIn = func(r io.Reader) bool { f, ok := r.(*os.File); return ok && realTerminal(f) }

var terminalOut = func(w io.Writer) bool { f, ok := w.(*os.File); return ok && realTerminal(f) }

func realTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

func runRole(argv []string, stdout, stderr io.Writer) (int, error) {
	flags := map[string]bool{"fresh": false, "dry-run": false, "quiet": false, "q": false}
	return withProject(argv, flags, func(p *project.Project, o options) (int, error) {
		if len(o.args) != 1 {
			return exitUsage, usagef("usage: orai run <role> [--fresh] [--dry-run] [--quiet]")
		}
		return runtime.Launch(p, o.args[0], o.flag("fresh"), o.flag("dry-run"), o.flag("quiet") || o.flag("q"),
			stdout, stderr)
	})
}

func printJSON(out io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}

// isTerminal is a variable so tests can simulate an interactive terminal.
var isTerminal = func(r io.Reader) bool {
	file, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
