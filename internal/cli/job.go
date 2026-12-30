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

const jobHelp = `usage: orai job run <task> [--timeout DURATION] [--wait-timeout DURATION] [--require-same-source] [--json] [-- ARGS...]
       orai job list [--json]
       orai job show <ID> [--json]
       orai job wait <ID> [--timeout DURATION] [--json]
       orai job cancel <ID> [--json]
       orai job detach [--log FILE] [--json] -- COMMAND [ARGS...]

Run a mise task of this worktree as a job: one job at a time for the whole project
(every worktree) unless orai.toml declares lanes, so tests and builds of different roles
do not collide, and the result is kept with the code it ran on so other roles can read
it.

  run <task>            run exactly that task (and what it depends on) from the mise
                        tasks of the current folder, then wait until it ends. No
                        patterns or several tasks. Another running job is waited for,
                        as long as it is alive or within its limit
  -- ARGS...            pass everything after -- to the task unchanged (mise run <task>
                        -- ARGS); the job records them
  --timeout D           limit of the run itself (default 60m), e.g. 10m; with wait, of
                        the waiting
  --wait-timeout D      give up waiting for the slot after D (default: no limit)
  --require-same-source
                        end without running the task when the code at the start is
                        not the code when it was asked for (HEAD or files changed
                        while it waited): result source_mismatch. Without it the job
                        runs on the code as it is then and records that it changed
  list                  every job of the project and its result; a waiting job says
                        why ([waiting: ...])
  show <ID>             one job: result, summary, the end of its log, whether its
                        worktree still holds the same code, the resources it took,
                        and while it waits, why: waiting_reason lane, worktree,
                        resource, yield or stale, and waiting_on (the lane or
                        resource, the job and pid holding it)
  wait <ID>             wait until a job someone already started ends, whatever its
                        result; one that has ended returns at once. Prints the result
                        line and exits as run does. After --timeout D (default 60m) it
                        stops waiting with exit 124, says where the job stands and
                        leaves it running. Use this, not a loop that looks for words in
                        the output
  cancel <ID>           end a waiting or running job: the task's whole process group
                        gets TERM, then KILL after 10s. Waits for the job to end
  detach -- COMMAND     inside a job's task only: start COMMAND without the job's slot,
                        for what must outlive the job (an emulator, a server). It runs
                        in a session of its own without input, cancel and the limit
                        leave it running, and the command returns at once with its
                        pid. Anything else the task leaves running keeps the slot,
                        and the next job waits for it
  --log FILE            where the detached command's output goes (default
                        .orai/jobs/<ID>/detached.log)

results: passed (exit 0), failed, changed (the code changed while it ran), timeout,
wait_timeout, interrupted, cancelled, source_mismatch, error (exit 1). A long job outlives a tool's time limit: run
it with the calling tool's background execution. Records stay in .orai/jobs.
Send the job ID with ` + "`orai send`" + ` or ` + "`orai reply`" + ` to share a result.

lanes, resources and summary, in orai.toml (orai.local.toml may change them for this
computer):
  [jobs]
  summary = "job-summary"      # a mise task run after each job (30s limit) with
                               # ORAI_JOB_ID, ORAI_JOB_TASK, ORAI_JOB_STATUS, ORAI_JOB_LOG,
                               # ORAI_JOB_FILES, ORAI_JOB_RECORD (job.json), ORAI_JOB_CWD,
                               # ORAI_JOB_STARTED_AT; its first 30 lines are kept as the
                               # summary. Its failure is shown and never changes the result
  collect = ["build/test-results/**/*.xml"]   # files the task made or changed (from its folder,
                               # ** for any folders), copied to .orai/jobs/<ID>/files
                               # before the slots are let go, so the next job cannot
                               # overwrite them first (1000 files, 64MiB)
  [jobs.lanes.build]
  slots = 2                    # jobs of this lane that run at once, one per worktree
  tasks = ["test", "build"]    # the tasks of this lane (a task is in one lane)
  [jobs.lanes.device]
  tasks = ["test-android-ui"]  # slots = 1
  Tasks no lane names run in the lane "default" (one slot unless
  [jobs.lanes.default] says slots). Lanes do not wait for each other.
  [jobs.resources.gradle]
  slots = 1                    # shared by every lane and worktree of the project
  [jobs.resources.android-device]
  values = ["emulator-5554", "emulator-5556"]   # one slot per value; the task reads
                               # the one it took from ORAI_RESOURCE_ANDROID_DEVICE
  [jobs.tasks.test-android-ui]
  requires = ["gradle", "android-device"]
  A task starts only when it holds its lane's slot and a slot of every resource it
  requires; while it waits it holds none of them. A job that has waited yield_after
  ([jobs] yield_after, default "2m") keeps the resources it requires from younger
  jobs, which go on only with other resources. Order is otherwise not guaranteed.
  The task's children inherit every slot it holds (ORAI_JOB_SLOT lists the files).
  A child that closes them (Python's close_fds=True) holds nothing: the job warns of
  what it left running and records it (leftover).

memory, in orai.local.toml (this computer):
  [jobs.tasks.test-android-ui]
  memory = "8GiB"              # expected use; reserved while it runs (orai.toml is fine)
  [jobs.budget]
  memory = "12GiB"             # jobs that declare memory start only while the running
                               # ones' sum and theirs fit; a task asking more fails at once
  pause_on_memory_pressure = true   # and wait under system memory pressure: at warn
                               # (macOS 2; Linux PSI some avg10 from 10%) while another
                               # job of this project reserves memory, at critical (macOS
                               # 4; PSI from 40%) always. Running jobs are never stopped
`

func runJob(argv []string, stdout, stderr io.Writer) (int, error) {
	if len(argv) > 0 && argv[0] == "detach" {
		return jobDetach(argv[1:], stdout)
	}
	spec := map[string]bool{"json": false, "timeout": true, "wait-timeout": true, "require-same-source": false}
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
		if action != "run" && (o.has("wait-timeout") || o.flag("require-same-source")) {
			return exitUsage, usagef("--wait-timeout and --require-same-source go with `orai job run`")
		}
		if action != "run" && action != "wait" && o.has("timeout") {
			return exitUsage, usagef("--timeout goes with `orai job run` and `orai job wait`")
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
				fmt.Fprintln(stdout, p.Next.Guidance("no jobs yet; `orai job run <task>` runs one"))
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
		case "wait":
			return jobWait(p, o, stdout)
		case "cancel":
			if len(o.args) != 1 {
				return exitUsage, usagef("usage: orai job cancel <ID> [--json]")
			}
			v, err := job.Cancel(p, o.args[0], stdout)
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
			fmt.Fprintf(stdout, "job %s: %s%s\n", v.ID, v.Status, jobDetail(&v.Record))
			if v.LockHeld {
				fmt.Fprintf(stdout, "what it started still holds the job slot: %s\n", job.SlotAdvice(p, job.SlotPath(p, &v.Record), ""))
				return 1, nil
			}
			return 0, nil
		}
		return exitUsage, usagef("usage: orai job run|list|show|wait|cancel|detach ... (`orai job --help`)")
	})
}

// jobDetach is `orai job detach`: it belongs to the job in the environment, not to the
// project of the current folder, which the task may have left.
func jobDetach(argv []string, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"log": true, "json": false})
	if err != nil {
		return exitUsage, err
	}
	if o.dash != 0 || len(o.args) == 0 {
		return exitUsage, usagef("usage: orai job detach [--log FILE] [--json] -- COMMAND [ARGS...]")
	}
	d, err := job.Detach(o.args, o.get("log"))
	var usage *job.UsageError
	if errors.As(err, &usage) {
		return exitUsage, usagef("%s", usage.Error())
	}
	if err != nil {
		return 1, err
	}
	if o.flag("json") {
		return 0, printJSON(stdout, d)
	}
	fmt.Fprintf(stdout, "detached pid %d (log %s)\n", d.PID, d.Log)
	return 0, nil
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
	opt := job.Options{Task: named[0], Args: taskArgs, RequireSameSource: o.flag("require-same-source")}
	for name, target := range map[string]*time.Duration{"timeout": &opt.Timeout, "wait-timeout": &opt.WaitTimeout} {
		if err := durationOption(o, name, target); err != nil {
			return exitUsage, err
		}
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
		printJobResult(stdout, p, r)
	}
	if err != nil {
		return 1, err
	}
	if r.Status != job.Passed {
		return 1, nil
	}
	return 0, nil
}

// exitWaitLimit is timeout(1)'s code: the wait ended, not the job.
const exitWaitLimit = 124

func jobWait(p *project.Project, o options, stdout io.Writer) (int, error) {
	if len(o.args) != 1 {
		return exitUsage, usagef("usage: orai job wait <ID> [--timeout DURATION] [--json]")
	}
	limit := job.DefaultWait
	if err := durationOption(o, "timeout", &limit); err != nil {
		return exitUsage, err
	}
	v, ended, err := job.Wait(p, o.args[0], limit)
	if err != nil {
		var usage *job.UsageError
		if errors.As(err, &usage) {
			return exitUsage, usagef("%s", usage.Error())
		}
		return 1, err
	}
	switch {
	case o.flag("json"):
		if err := printJSON(stdout, v); err != nil {
			return 1, err
		}
	case ended:
		printJobResult(stdout, p, &v.Record)
	default:
		fmt.Fprintf(stdout, "job %s: still %s (waited %s; the job goes on)\n", v.ID, v.Status, job.Short(limit))
		if w := waitingText(v); w != "" {
			fmt.Fprintf(stdout, "waiting: %s\n", w)
		}
		if v.DeadlineAt != "" {
			fmt.Fprintf(stdout, "its limit: %s\n", v.DeadlineAt)
		}
		fmt.Fprintf(stdout, "wait again: %s\n", p.Next.Command("orai job wait "+v.ID))
	}
	switch {
	case !ended:
		return exitWaitLimit, nil
	case v.Status != job.Passed:
		return 1, nil
	}
	return 0, nil
}

// durationOption sets target from --name when it was given.
func durationOption(o options, name string, target *time.Duration) error {
	if !o.has(name) {
		return nil
	}
	d, err := time.ParseDuration(o.get(name))
	if err != nil || d <= 0 {
		return usagef("--%s expects a positive duration such as 10m, got %q", name, o.get(name))
	}
	*target = d
	return nil
}

func printJobResult(out io.Writer, p *project.Project, r *job.Record) {
	fmt.Fprintf(out, "job %s: %s%s\n", r.ID, r.Status, jobDetail(r))
	fmt.Fprintf(out, "details: %s\n", p.Next.Command("orai job show "+r.ID))
}

func jobDetail(r *job.Record) string {
	var parts []string
	if r.TaskExitCode != nil && *r.TaskExitCode != 0 {
		parts = append(parts, fmt.Sprintf("task exit %d", *r.TaskExitCode))
	}
	if r.Status == job.Changed {
		parts = append(parts, "the worktree's code changed while it ran")
	}
	if r.ChangedWhileWaiting != nil && *r.ChangedWhileWaiting && r.Status != job.SourceMismatch {
		parts = append(parts, "the code changed while it waited")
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
	if w := waitingText(v); w != "" {
		line += "  [waiting: " + w + "]"
	}
	return line
}

// waitingText says why a waiting job waits: the reason, the lane or resource, and the
// job and process holding it ("resource gradle: job <ID>, pid 4312 java").
func waitingText(v job.View) string {
	if v.Status != job.Waiting || v.WaitingReason == "" || v.WaitingOn == nil {
		return ""
	}
	on := *v.WaitingOn
	what := "lane " + on.Lane
	if on.Resource != "" {
		what = "resource " + on.Resource
	}
	var who []string
	if on.Job != "" {
		who = append(who, "job "+on.Job)
	}
	if on.PID > 0 {
		pid := fmt.Sprintf("pid %d", on.PID)
		if on.Command != "" {
			pid += " " + on.Command
		}
		who = append(who, pid)
	}
	if on.Detail != "" {
		who = append(who, on.Detail)
	}
	switch v.WaitingReason {
	case job.WaitYield:
		return fmt.Sprintf("yield: %s is kept for job %s, which has waited longer", what, on.Job)
	case job.WaitWorktree:
		return "worktree: another job of lane " + on.Lane + " runs in this worktree"
	case job.WaitBudget:
		return "memory budget: " + on.Detail
	case job.WaitPressure:
		return "memory pressure: " + on.Detail
	}
	text := what
	if v.WaitingReason == job.WaitStale {
		text = "stale: " + what + ", held by no running job"
	}
	if len(who) > 0 {
		text += " (" + strings.Join(who, ", ") + ")"
	}
	return text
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
	if v.Lane != "" {
		fmt.Fprintf(out, "  lane:     %s", v.Lane)
		if v.Slot > 0 {
			fmt.Fprintf(out, " (slot %d)", v.Slot)
		}
		fmt.Fprintln(out)
	}
	if len(v.Requires) > 0 {
		fmt.Fprintf(out, "  requires: %s\n", strings.Join(v.Requires, ", "))
	}
	for _, res := range v.Resources {
		fmt.Fprintf(out, "  resource: %s (slot %d)", res.Name, res.Slot)
		if res.Value != "" {
			fmt.Fprintf(out, " %s", res.Value)
		}
		fmt.Fprintln(out)
	}
	if v.Memory > 0 {
		fmt.Fprintf(out, "  memory:   %s (reserved while it runs)\n", job.Size(v.Memory))
	}
	if w := waitingText(v); w != "" {
		fmt.Fprintf(out, "  waiting:  %s\n", w)
	}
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
		fmt.Fprintf(out, "  the job slot is still held by what it started: %s\n", job.SlotAdvice(p, job.HeldSlot(p, &v.Record), v.ID))
	}
	for _, d := range v.Detached {
		state := "ended"
		if d.Alive != nil && *d.Alive {
			state = "alive"
		}
		fmt.Fprintf(out, "  detached: pid %d %s (%s), log %s\n", d.PID, quoteArgs(d.Argv), state, d.Log)
	}
	if v.QueuedSource != nil && v.Source != nil && *v.QueuedSource != *v.Source {
		fmt.Fprintf(out, "  asked on: %s (the code changed while it waited)\n", v.QueuedSource.Head)
	}
	fmt.Fprintf(out, "  log:      %s\n", v.Log)
	if len(v.Files) > 0 {
		fmt.Fprintf(out, "  files:    %d in %s\n", len(v.Files), v.FilesDir)
	}
	if v.CollectNote != "" {
		fmt.Fprintf(out, "  collect:  %s\n", v.CollectNote)
	}
	for _, l := range v.Leftover {
		fmt.Fprintf(out, "  left:     pid %d %s (running when the task ended, not detached)\n", l.PID, l.Command)
	}
	if v.ProcessNote != "" {
		fmt.Fprintf(out, "  warning:  %s\n", v.ProcessNote)
	}
	if len(v.Summary) > 0 {
		fmt.Fprintf(out, "\n--- summary ---\n%s\n", strings.Join(v.Summary, "\n"))
	}
	if v.SummaryError != "" {
		fmt.Fprintf(out, "  summary failed: %s\n", v.SummaryError)
	}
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
