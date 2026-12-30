package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/docowners"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/migrate"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/shelf"
	"github.com/oXpace/orai/internal/tools"
	"github.com/oXpace/orai/internal/upgrade"
	"github.com/oXpace/orai/internal/version"
)

const doctorHelp = `usage: orai doctor [--deep] [--json] [--project PATH]

Check this project without changing anything, and list what to do next.

  --deep                also run real shelf searches and the code graph symbol lookup
                        (loads the search models; the first run may download them),
                        and ask Claude Code whether another MCP server is named shelf
  --json                machine-readable report (every field, including details)

marks: ✓ healthy   ✗ blocked/unsupported   ! degraded/not-ready
       - not configured (optional feature off)   · not checked in this mode

exit codes: 0 healthy, 1 something needs attention, 2 usage or orai.toml error,
3 a core component (provider CLI, login, mailboxes) is blocked.

setup.migrations lists what an older Orai left behind that no other check reports
(a copied code graph PID file, a QMD index the built-in search no longer uses);
checks that already report such a leftover (project, shelf.registration,
shelf.engine) say that ` + "`orai setup`" + ` settles it.

hook.codex asks Codex (codex app-server, read-only, up to 5 seconds) whether it
trusts the Orai hook, only when a Codex role has run on this computer.
guide.<role> compares each role guide with its upstream branch as of the last
fetch; orai never fetches.
openspec.schema and openspec.lifecycle appear when openspec/config.yaml names a schema
of its own or links presets: a schema OpenSpec cannot find, presets it cannot read,
and changes that Orai's lifecycle actions do not reach. --deep also validates
openspec/schemas.
docs.stale names documents, or sections of them, whose [docs.owners] paths changed after they were last
updated or checked (git history and uncommitted changes), patterns that match no file,
and documents or headings it cannot compare; it never changes the exit code. A document that needs
no correction is recorded as checked by a ` + "`Docs-Checked: <document>`" + ` line in the last
paragraph of a commit message. In a role's worktree it compares that worktree.

What --deep verifies is set in orai.toml:
  [integrations.shelf.smoke]      lex / vec: two queries; expect: the document
                                 (path from the project folder) both must return
  [integrations.codegraph]       smoke_symbol: a symbol the index must contain
Without them, --deep only checks that searches return something.
`

// Diagnose is the full component list shown by `orai doctor` and `orai setup`.
func Diagnose(p *project.Project, deep bool) []doctor.Check {
	local := runtime.Diagnose(p)
	checks := append([]doctor.Check{}, local[:1]...)
	checks = append(checks, doctor.ToolChecks(p.Config.Providers())...)
	checks = append(checks, local[1:]...)
	checks = append(checks, shelf.Diagnose(p, deep)...)
	checks = append(checks, codegraph.Diagnose(p, deep)...)
	checks = append(checks, openspec.Diagnose(p, deep)...)
	checks = append(checks, scaffold.LifecycleChecks(p)...)
	checks = append(checks, roleenv.Check(p)...)
	checks = append(checks, docowners.Check(p, callerFolder(p)))
	checks = append(checks, tools.PathCheck(p), upgrade.Check(p, version.String()))
	checks = append(checks, scaffold.Diagnose(p.Root), scaffold.OverlapCheck(p.Root))
	found := migrate.Find(p.Root)
	return append(migrate.Annotate(checks, found), migrate.Check(found))
}

func runDoctor(argv []string, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "deep": false, "json": false})
	if err != nil {
		return exitUsage, err
	}
	target := o.get("project")
	if target == "" {
		if target, err = os.Getwd(); err != nil {
			return 1, err
		}
	}
	deep := o.flag("deep")
	var checks []doctor.Check
	context := map[string]any{}
	header := "No Orai project here: " + target
	p, err := project.Load(target)
	next := project.Next{}
	if err == nil {
		next = project.NextAt(o.get("project"), p.Root)
		p.Next = next
	} else if abs, absErr := filepath.Abs(target); absErr == nil {
		next = project.NextAt(o.get("project"), abs)
	}
	var cfgErr *config.Error
	switch {
	case project.IsNotFound(err):
		checks = []doctor.Check{doctor.New("project", doctor.NotConfigured, err.Error(),
			"`orai setup` (add roles with --role NAME=PROVIDER; see `orai setup --help`)").WithCore()}
	case errors.As(err, &cfgErr):
		fix := "Fix orai.toml; the message names the key"
		if located, lerr := project.Locate(target); lerr == nil {
			for _, l := range migrate.Find(located) {
				if l.Owner == "project" && l.Apply != nil {
					fix += "; or `orai setup` converts it (" + l.Plan + "), keeping a backup"
				}
			}
		}
		checks = []doctor.Check{doctor.New("project", doctor.Blocked, err.Error(), fix).WithCore()}
	case err != nil:
		return 1, err
	default:
		checks = Diagnose(p, deep)
		context = map[string]any{"project": p.Root, "deep": deep}
		header = "Orai project: " + p.Root
	}
	if !o.flag("json") {
		checks = doctor.WithDefaultSteps(checks)
	}
	checks = doctor.Reword(checks, next.Guidance)
	if o.flag("json") {
		return doctor.Report(stdout, checks, context), nil
	}
	fmt.Fprintf(stdout, "%s (orai %s)\n\n", header, version.String())
	code := doctor.Render(stdout, checks, true, "Status")
	fmt.Fprintln(stdout, next.Guidance("\nDetails as JSON: `orai doctor --json`. What each mark means: `orai doctor --help`."))
	return code, nil
}
