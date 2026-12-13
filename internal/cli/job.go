package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
)

const jobHelp = `usage: orai job run <task> [--timeout DURATION] [--wait-timeout DURATION] [--json] [-- ARGS...]
       orai job list [--json]
       orai job show <ID> [--json]

Run a mise task of this worktree as a job: one job at a time for the whole project
(every worktree), so tests and builds of different roles do not collide, and the result
is kept with the code it ran on so other roles can read it.

  run <task>            run exactly that task (and what it depends on) from the mise
                        tasks of the current folder, then wait until it ends. No
                        patterns or several tasks. Another running job is waited for,
                        as long as it is alive or within its limit
  -- ARGS...            pass everything after -- to the task unchanged (mise run <task>
                        -- ARGS); the job records them
  --timeout D           limit of the run itself (default 60m), e.g. 10m
  --wait-timeout D      give up waiting for the slot after D (default: no limit)
  list                  every job of the project and its result
  show <ID>             one job: result, the end of its log, and whether its worktree
                        still holds the same code

results: passed (exit 0), failed, changed (the code changed while it ran), timeout,
wait_timeout, interrupted, error (exit 1). A long job outlives a tool's time limit: run
it with the calling tool's background execution. Records stay in .orai/jobs.
Send the job ID with ` + "`orai send`" + ` or ` + "`orai reply`" + ` to share a result.
`

func runJob(argv []string, stdout, stderr io.Writer) (int, error) {
	spec := map[string]bool{"json": false, "timeout": true, "wait-timeout": true}
	return withProject(argv, spec, func(p *project.Project, o options) (int, error) {
		if len(o.args) == 0 {
			fmt.Fprint(stdout, jobHelp)
			return exitUsage, nil
		}
		action := o.args[0]
		o.args = o.args[1:]
		if o.dash > 0 {
			o.dash-- // still counts the positionals before --
		}
		if action != "run" && (o.has("timeout") || o.has("wait-timeout")) {
			return exitUsage, usagef("--timeout and --wait-timeout go with `orai job run`")
		}
		switch action {
		case "run":
			return jobRun(p, o, stdout, stderr)
		case "list":
			if len(o.args) != 0 {
				return exitUsage, usagef("usage: orai job list [--json]")
			}
			views, err := job.List(p)
			if err != nil {
				return 1, err
			}
			if o.flag("json") {
				return 0, printJSON(stdout, views)
			}
			if len(views) == 0 {
				fmt.Fprintln(stdout, "no jobs yet; `orai job run <task>` runs one")
				return 0, nil
			}
			for _, v := range views {
				fmt.Fprintln(stdout, jobLine(p, v))
			}
			return 0, nil
		case "show":
			if len(o.args) != 1 {
				return exitUsage, usagef("usage: orai job show <ID> [--json]")
			}
			v, err := job.Show(p, o.args[0])
			if err != nil {
				var usage *job.UsageError
				if errors.As(err, &usage) {
					return exitUsage, usagef("%s", usage.Error())
				}
				return 1, err
			}
			if o.flag("json") {
				return 0, printJSON(stdout, v)
			}
			printJobView(stdout, p, v)
			return 0, nil
		}
		return exitUsage, usagef("usage: orai job run|list|show ... (`orai job --help`)")
	})
}

func jobRun(p *project.Project, o options, stdout, stderr io.Writer) (int, error) {
	named := o.args
	var taskArgs []string
	if o.dash >= 0 {
		named, taskArgs = o.args[:o.dash], o.args[o.dash:]
	}
	if len(named) != 1 {
		return exitUsage, usagef("usage: orai job run <task> [-- ARGS...] (exactly one task name; no patterns; arguments for the task go after --)")
	}
	opt := job.Options{Task: named[0], Args: taskArgs}
	for name, target := range map[string]*time.Duration{"timeout": &opt.Timeout, "wait-timeout": &opt.WaitTimeout} {
		if !o.has(name) {
			continue
		}
		d, err := time.ParseDuration(o.get(name))
		if err != nil || d <= 0 {
			return exitUsage, usagef("--%s expects a positive duration such as 10m, got %q", name, o.get(name))
		}
		*target = d
	}
	role, err := runtime.RoleIdentity()
	if err != nil {
		return 1, err
	}
	opt.Role = role
	cwd, err := os.Getwd()
	if err != nil {
		return 1, err
	}
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}
	// Progress and the task's output go to stderr when stdout carries JSON.
	progress := stdout
	if o.flag("json") {
		progress = stderr
	}
	r, err := job.Run(p, cwd, opt, progress)
	var usage *job.UsageError
	if errors.As(err, &usage) {
		return exitUsage, usagef("%s", usage.Error())
	}
	if r == nil {
		if err == nil {
			err = errors.New("job did not start")
		}
		return 1, fmt.Errorf("job error: %w", err)
	}
	if o.flag("json") {
		if printErr := printJSON(stdout, r); printErr != nil {
			return 1, printErr
		}
	} else {
		fmt.Fprintf(stdout, "job %s: %s%s\n", r.ID, r.Status, jobDetail(r))
		fmt.Fprintf(stdout, "details: orai job show %s\n", r.ID)
	}
	if err != nil {
		return 1, err
	}
	if r.Status != job.Passed {
		return 1, nil
	}
	return 0, nil
}

func jobDetail(r *job.Record) string {
	var parts []string
	if r.TaskExitCode != nil && *r.TaskExitCode != 0 {
		parts = append(parts, fmt.Sprintf("task exit %d", *r.TaskExitCode))
	}
	if r.Status == job.Changed {
		parts = append(parts, "the worktree's code changed while it ran")
	}
	if r.Error != "" {
		parts = append(parts, r.Error)
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

func codeNote(v job.View) string {
	switch {
	case v.StartedAt == "":
		return "code: not run"
	case v.Source == nil:
		return "code: cannot compare (not Git)"
	case v.Current == nil:
		return "code: cannot compare now"
	case *v.Current:
		return "code: same as now"
	default:
		return "code: changed since (not the current code's result)"
	}
}

func jobLine(p *project.Project, v job.View) string {
	where := v.Worktree
	if rel, err := filepath.Rel(p.Root, v.Worktree); err == nil && !strings.HasPrefix(rel, "..") {
		where = rel
	}
	who := ""
	if v.Role != "" {
		who = " " + v.Role
	}
	task := v.Task
	if len(v.Args) > 0 {
		task += " -- " + quoteArgs(v.Args)
	}
	line := fmt.Sprintf("%s  %-12s %s%s  %s  %s", v.ID, v.Status, task, who, where, codeNote(v))
	if v.LockHeld && job.Terminal(v.Status) {
		line += "  [what it started still holds the job slot]"
	}
	return line
}

func printJobView(out io.Writer, p *project.Project, v job.View) {
	fmt.Fprintf(out, "job %s: %s%s\n", v.ID, v.Status, jobDetail(&v.Record))
	fmt.Fprintf(out, "  task:     %s\n", v.Task)
	if len(v.Args) > 0 {
		fmt.Fprintf(out, "  args:     %s\n", quoteArgs(v.Args))
	}
	if v.Role != "" {
		fmt.Fprintf(out, "  role:     %s\n", v.Role)
	}
	fmt.Fprintf(out, "  worktree: %s\n", v.Worktree)
	fmt.Fprintf(out, "  created:  %s\n", v.CreatedAt)
	if v.StartedAt != "" {
		fmt.Fprintf(out, "  started:  %s (limit %s)\n", v.StartedAt, v.DeadlineAt)
	}
	if v.EndedAt != "" {
		fmt.Fprintf(out, "  ended:    %s\n", v.EndedAt)
	}
	if v.Source != nil {
		head := v.Source.Head
		if head == "" {
			head = "(no commit)"
		}
		fmt.Fprintf(out, "  head:     %s\n", head)
	}
	fmt.Fprintf(out, "  %s\n", codeNote(v))
	if v.LockHeld && job.Terminal(v.Status) {
		fmt.Fprintf(out, "  the job slot is still held by what it started; find it with: lsof %s\n", job.RunLockPath(p))
	}
	fmt.Fprintf(out, "  log:      %s\n", v.Log)
	if tail := logTail(v.Log, 20); tail != "" {
		fmt.Fprintf(out, "\n--- last lines of the log ---\n%s", tail)
	}
}

func logTail(path string, n int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if len(lines) > n {
			lines = lines[1:]
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// quoteArgs shows task arguments as a shell would need them typed.
func quoteArgs(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a != "" && strings.IndexFunc(a, func(r rune) bool {
			return !(r == '-' || r == '_' || r == '.' || r == '/' || r == '=' || r == ':' || r == ',' || r == '@' || r == '+' ||
				(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
		}) < 0 {
			out[i] = a
			continue
		}
		out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(out, " ")
}
