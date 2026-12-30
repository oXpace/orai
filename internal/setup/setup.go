// Package setup implements `orai setup`: from an empty project folder to a working Orai
// project in one command.
//
// Order: preflight every file change (scaffold.Plan) -> apply -> run injected tool steps
// (OpenSpec, shelf index, code graph) -> read-only diagnosis. A tool step is skipped, never forced,
// when its tool is missing; each step reports what happened and the diagnosis summary
// says what is left. The caller supplies the tool steps (openspec.SetupStep,
// shelf.SetupStep, codegraph.SetupStep) and the diagnosis function so this package does not depend on
// them.
package setup

import (
	"fmt"
	"io"
	"strings"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/style"
)

// Leftovers finds what older versions left behind (wired by the CLI to the migrate
// package; nil in tests that do not need it).
var Leftovers func(root string) []Leftover

// Run plans and applies `orai setup` on root, then reports tool steps and a diagnosis to
// out. It returns the exit code (1 when a tool step failed) and an error when planning,
// applying or loading failed outright; the caller prints errors (a *scaffold.Conflict is
// a usage error).
//
// steps runs only when tools is true; each receives the freshly loaded project and
// returns one report line. When tools is false, a single fixed line is printed instead
// and steps is not called.
func Run(
	root string,
	opts scaffold.Options,
	dryRun bool,
	tools bool,
	out io.Writer,
	steps []func(*project.Project) string,
	diagnose func(*project.Project) []doctor.Check,
) (int, error) {
	actions, notes, err := scaffold.Plan(root, opts)
	if err != nil {
		return 1, err
	}
	// Left from older versions: told, never applied without a person at a terminal.
	if Leftovers != nil {
		for _, l := range Leftovers(root) {
			notes = append(notes, fmt.Sprintf("left from an older Orai (%s, since %s): %s; `orai setup` applies it", l.ID, l.Since, l.Summary))
		}
	}

	fmt.Fprintf(out, "Project: %s\n", style.Paint(style.Enabled(out), style.Bold, root))

	if dryRun {
		for _, action := range actions {
			mark(out, "·", style.Dim, "Would: "+action.Description)
		}
		for _, note := range notes {
			mark(out, "!", style.Yellow, "Note: "+note)
		}
		if len(actions) == 0 {
			fmt.Fprintln(out, "Already current.")
		} else {
			fmt.Fprintln(out, "Preview only. Run `orai setup` without --dry-run to apply.")
		}
		return 0, nil
	}

	if err := scaffold.Apply(root, actions, func(action scaffold.Action) {
		mark(out, "✓", style.Green, "Applied: "+action.Description)
	}); err != nil {
		return 1, err
	}
	if len(actions) == 0 {
		mark(out, "✓", style.Green, "Files already current.")
	}
	return finish(root, project.Next{}, tools, out, steps, diagnose, notes)
}

// finish runs the tool steps on the project as the files now are, prints the notes and
// the diagnosis, and returns 1 when a tool step failed.
func finish(root string, next project.Next, tools bool, out io.Writer, steps []func(*project.Project) string,
	diagnose func(*project.Project) []doctor.Check, notes []string) (int, error) {
	proj, err := project.Load(root)
	if err != nil {
		return 1, err
	}

	proj.Next = next
	var lines []string
	if tools {
		for _, step := range steps {
			lines = append(lines, step(proj))
		}
	} else {
		lines = []string{"openspec, shelf, codegraph: skipped (--no-tools)"}
	}
	for _, line := range lines {
		stepLine(out, next.Guidance(line))
	}
	notes = append(notes, pendingNotes(proj)...)
	for _, note := range notes {
		mark(out, "!", style.Yellow, "Note: "+next.Guidance(note))
	}

	// The same view as `orai doctor`, limited to what still needs attention.
	fmt.Fprintln(out)
	checks := doctor.Reword(doctor.WithDefaultSteps(diagnose(proj)), next.Guidance)
	doctor.Render(out, checks, false, "Diagnosis")
	if status, _ := doctor.Overall(checks); status != doctor.Healthy {
		fmt.Fprintln(out, next.Guidance("\nSetup is done; the steps above are what is left. Check again with `orai doctor`."))
	} else {
		if names := proj.Config.RoleNames(); len(names) > 0 {
			fmt.Fprintf(out, "\nReady. Start a role in its own terminal: `%s`\n", next.Command("orai "+names[0]))
		} else {
			fmt.Fprintln(out, next.Guidance("\nReady. No roles yet: add them with `orai setup --role NAME=PROVIDER` (for example --role lead=codex --role dev=claude)."))
		}
	}

	for _, line := range lines {
		if strings.Contains(line, "failed") {
			return 1, nil
		}
	}
	return 0, nil
}
