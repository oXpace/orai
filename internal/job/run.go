package job

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
)

// declared reads the caller's own (non-global) mise tasks and requires an exact name:
// mise itself would also accept patterns and several tasks.
func declared(cwd, task string) error {
	cmd := exec.Command(MiseCommand, "tasks", "ls", "--local", "--json")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return fmt.Errorf("mise tasks ls failed: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return fmt.Errorf("mise: %v", err)
	}
	var tasks []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(out, &tasks); err != nil {
		return fmt.Errorf("mise tasks ls: %v", err)
	}
	var names []string
	for _, t := range tasks {
		if t.Name == task {
			return nil
		}
		names = append(names, t.Name)
	}
	return &UsageError{fmt.Sprintf("no mise task named %q in %s (declared: %s)", task, cwd, strings.Join(names, ", "))}
}

// Run executes opt.Task in cwd as a job of p and returns its record. A *UsageError
// means nothing was run or recorded; any other error comes with an error record when
// one could be written.
func Run(p *project.Project, cwd string, opt Options, out io.Writer) (*Record, error) {
	if strings.TrimSpace(opt.Task) == "" {
		return nil, &UsageError{"usage: orai job run <task>"}
	}
	// From the start, so an interrupt while checking or waiting is recorded, not fatal.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	if located, err := project.Locate(cwd); err != nil || located != p.Root {
		return nil, &UsageError{fmt.Sprintf("%s is not in the project %s or one of its worktrees", cwd, p.Root)}
	}
	if os.Getenv(EnvJob) == p.Root {
		return nil, errors.New("this already runs inside a job of this project; run the task directly instead of nesting `orai job run`")
	}
	if opt.Timeout == 0 {
		opt.Timeout = DefaultTimeout
	}
	if _, err := exec.LookPath(MiseCommand); err != nil {
		return nil, fmt.Errorf("mise is needed to run jobs: %v", err)
	}
	if err := declared(cwd, opt.Task); err != nil {
		return nil, err
	}
	queued, err := snapshot(cwd)
	if err != nil {
		return nil, err
	}
	if opt.RequireSameSource && queued == nil {
		return nil, &UsageError{"--require-same-source compares Git content, and " + cwd + " is not in a Git worktree"}
	}
	lane, slots := p.Config.Jobs.LaneOf(opt.Task)
	now := Now()
	r := &Record{Schema: 1, ID: mail.NewID(now), Task: opt.Task, Args: opt.Args, Lane: lane, Role: opt.Role, Cwd: cwd,
		Worktree: cwd, Status: Waiting, CreatedAt: stamp(now), QueuedSource: queued, Requires: p.Config.Jobs.Requires(opt.Task)}
	if top, err := worktreeTop(cwd); err == nil {
		r.Worktree = top
	}
	r.Log = filepath.Join(recordDir(p, r.ID), "output.log")
	r.Memory = p.Config.Jobs.Memory(opt.Task)
	alive, err := openLock(aliveLock(p, r.ID))
	if err != nil {
		return nil, err
	}
	defer alive.Close()
	if ok, err := tryLock(alive); !ok || err != nil {
		return nil, fmt.Errorf("cannot lock %s: %v", alive.Name(), err)
	}
	if err := write(p, r); err != nil {
		return nil, err
	}
	fail := func(err error) (*Record, error) {
		r.Status, r.Error, r.EndedAt = Error, err.Error(), stamp(Now())
		_ = write(p, r)
		return r, err
	}
	if budget := p.Config.Jobs.Limits().Memory; budget > 0 && r.Memory > budget {
		return fail(fmt.Errorf("task %s declares memory %s, more than [jobs.budget] memory %s: it could never start; lower one of them",
			opt.Task, Size(r.Memory), Size(budget)))
	}

	if slots > 1 {
		own, err := openGroup("worktree", lane, []string{worktreeLock(p, lane, r.Worktree)}, nil)
		if err != nil {
			return fail(err)
		}
		defer own.close()
		status, err := waitAll(p, r, []*group{own}, opt.WaitTimeout, signals, out, nil)
		if err != nil {
			return fail(err)
		}
		if status != "" {
			r.Status, r.EndedAt = status, stamp(Now())
			return r, write(p, r)
		}
	}
	paths := make([]string, slots)
	for i := range paths {
		paths[i] = slotLock(p, lane, i)
	}
	laneGroup, err := openGroup("lane", lane, paths, nil)
	if err != nil {
		return fail(err)
	}
	defer laneGroup.close()
	groups := []*group{laneGroup}
	for _, name := range r.Requires {
		res := p.Config.Jobs.Resources[name]
		paths := make([]string, res.Slots)
		for i := range paths {
			paths[i] = resourceLock(p, name, i)
		}
		g, err := openGroup("resource", name, paths, res.Values)
		if err != nil {
			return fail(err)
		}
		defer g.close()
		groups = append(groups, g)
	}
	var started time.Time
	// Under the admission lock: the record carries the deadline and every slot names
	// this job before another waiter can judge them, so none takes the previous job's
	// ended record for an abandoned slot.
	admitted := func() error {
		r.Slot = laneGroup.taken + 1
		r.Resources = nil
		for _, g := range groups[1:] {
			held := HeldResource{Name: g.name, Slot: g.taken + 1}
			if g.values != nil {
				held.Value = g.values[g.taken]
			}
			r.Resources = append(r.Resources, held)
		}
		started = Now()
		r.Status, r.StartedAt, r.DeadlineAt = Running, stamp(started), stamp(started.Add(opt.Timeout))
		r.WaitingReason, r.WaitingOn = "", nil
		if err := write(p, r); err != nil {
			return err
		}
		if r.Memory > 0 {
			mark := runningMark(p, r.ID)
			if err := openLockDir(mark); err != nil {
				return err
			}
			if err := os.WriteFile(mark, []byte(fmt.Sprintln(r.Memory)), 0o600); err != nil {
				return err
			}
		}
		for _, g := range groups {
			f := g.files[g.taken]
			if err := f.Truncate(0); err != nil {
				return err
			}
			if _, err := f.WriteAt([]byte(r.ID+"\n"), 0); err != nil {
				return err
			}
		}
		return nil
	}
	status, err := waitAll(p, r, groups, opt.WaitTimeout, signals, out, admitted)
	if err != nil {
		return fail(err)
	}
	if status != "" {
		r.Status, r.EndedAt = status, stamp(Now())
		return r, write(p, r)
	}
	defer os.Remove(runningMark(p, r.ID))
	var held []*os.File
	var env, heldPaths []string
	for _, g := range groups {
		held = append(held, g.keep())
		heldPaths = append(heldPaths, g.paths[0])
	}
	for _, res := range r.Resources {
		if res.Value != "" {
			env = append(env, ResourceEnv(res.Name)+"="+res.Value)
		}
	}
	env = append(env, EnvJobSlot+"="+strings.Join(heldPaths, string(os.PathListSeparator)))
	if r.Source, err = snapshot(cwd); err != nil {
		return fail(err)
	}
	if r.QueuedSource != nil && r.Source != nil {
		moved := *r.QueuedSource != *r.Source
		r.ChangedWhileWaiting = &moved
		if moved && opt.RequireSameSource {
			r.Status, r.EndedAt, r.Error = SourceMismatch, stamp(Now()), sourceMoved(r.QueuedSource, r.Source)
			return r, write(p, r)
		}
		if moved {
			fmt.Fprintf(out, "note: %s while the job waited; it runs on the code as it is now\n", sourceMoved(r.QueuedSource, r.Source))
		}
	}
	if err := write(p, r); err != nil {
		return fail(err)
	}
	where := cwd
	if lane != config.DefaultLane || slots > 1 {
		where += fmt.Sprintf(", lane %s slot %d/%d", lane, r.Slot, slots)
	}
	for _, res := range r.Resources {
		where += ", " + res.Name
		if res.Value != "" {
			where += " " + res.Value
		}
	}
	fmt.Fprintf(out, "job %s: running %s in %s (limit %s)\n", r.ID, r.Task, where, Short(opt.Timeout))

	patterns := p.Config.Jobs.Patterns()
	onStart := func(pgid int) {
		r.PGID = pgid
		_ = write(p, r)
	}
	before := matching(p, r.Cwd, patterns)
	res, err := execute(p, r.ID, cwd, opt, held, env, r.Log, signals, out, onStart)
	if err != nil {
		return fail(err)
	}
	exit, interrupted, timedOut := res.exit, res.interrupted, res.timedOut
	ended := Now()
	r.EndedAt = stamp(ended)
	if exit >= 0 {
		r.TaskExitCode = &exit
	}
	after, err := snapshot(cwd)
	if err != nil {
		return fail(err)
	}
	if r.Source != nil && after != nil {
		changed := *after != *r.Source
		r.SourceChanged = &changed
	}
	switch {
	case res.cancelled:
		r.Status = Cancelled
	case interrupted:
		r.Status = Interrupted
	case timedOut || ended.After(started.Add(opt.Timeout)):
		r.Status = Timeout
	case exit != 0:
		r.Status = Failed
	case r.SourceChanged != nil && *r.SourceChanged:
		r.Status = Changed
	default:
		r.Status = Passed
	}
	// What the task wrote is copied while the slots are still held, so the next job
	// cannot overwrite it first (#172).
	if len(patterns) > 0 {
		r.FilesDir, r.Files, r.CollectNote = collect(p, r, patterns, before)
		if r.CollectNote != "" {
			fmt.Fprintln(out, "collect: "+r.CollectNote)
		}
	}
	_ = os.Remove(runningMark(p, r.ID))
	// Let go of the slot before the slow steps (recording, the summary task): a waiter
	// that sees this job ended while the slot is still held counts it as abandoned.
	// What the task left running keeps the slots through the handles it inherited.
	for _, g := range groups {
		g.close()
	}
	// After a stop, what was signalled may still be on its way out: only a task that
	// ended by itself is looked at.
	if !res.cancelled && !res.interrupted && !res.timedOut {
		left, err := leftovers(p, r.ID, res.seen)
		r.Leftover = left
		if err == nil {
			err = res.lookErr
		}
		if err != nil {
			r.ProcessNote = "cannot tell what the task left running: " + err.Error()
		}
	} else if res.stopErr != nil {
		r.ProcessNote = "cannot tell whether everything the task started was stopped: " + res.stopErr.Error()
	}
	if r.ProcessNote != "" {
		fmt.Fprintln(out, "warning: "+r.ProcessNote)
	}
	if len(r.Leftover) > 0 {
		var names []string
		for _, l := range r.Leftover {
			names = append(names, fmt.Sprintf("pid %d %s", l.PID, l.Command))
		}
		if HeldSlot(p, r) == "" {
			fmt.Fprintf(out, "warning: the task left %s running without the job slot: the next job may start beside it; wait for it in the task, or start it with `orai job detach`\n",
				strings.Join(names, ", "))
		} else {
			fmt.Fprintf(out, "note: the task left %s running, holding the job slot until it ends\n", strings.Join(names, ", "))
		}
	}
	if summary := p.Config.Jobs; summary != nil && summary.Summary != "" && !res.cancelled {
		if err := write(p, r); err != nil {
			return r, err
		}
		r.Summary, r.SummaryError = summarize(p, r, summary.Summary)
		for _, line := range r.Summary {
			fmt.Fprintln(out, "summary: "+line)
		}
		if r.SummaryError != "" {
			fmt.Fprintln(out, "summary failed: "+r.SummaryError)
		}
	}
	return r, write(p, r)
}

// sourceMoved says how the code changed between two snapshots.
func sourceMoved(before, after *Source) string {
	if before.Head != after.Head {
		return fmt.Sprintf("HEAD moved from %s to %s", shortHead(before.Head), shortHead(after.Head))
	}
	return "files changed on the same HEAD " + shortHead(after.Head)
}

func shortHead(head string) string {
	if head == "" {
		return "(no commit)"
	}
	if len(head) > 12 {
		return head[:12]
	}
	return head
}

type outcome struct {
	exit                             int // -1 when the task has none
	interrupted, timedOut, cancelled bool
	seen                             map[int]int // the task's processes seen while it ran: pid → group
	lookErr                          error       // why none could be seen, when no look worked
	stopErr                          error       // why a stop may have missed the task's own groups
}

// execute runs mise in its own process group with the slot inherited and output going
// to the log, and follows the log onto out. An interrupt, a cancel or the limit ends the
// whole group: TERM, then KILL after KillGrace. started gets the group's ID.
func execute(p *project.Project, id, cwd string, opt Options, slots []*os.File, env []string, logPath string, signals <-chan os.Signal, out io.Writer, started func(int)) (outcome, error) {
	res := outcome{exit: -1, seen: map[int]int{}}
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return res, err
	}
	// Whole seconds: mise reads durations like "3600s".
	seconds := int64((opt.Timeout + time.Second - 1) / time.Second)
	argv := []string{"run", "--timeout", fmt.Sprintf("%ds", seconds), opt.Task}
	if len(opt.Args) > 0 {
		argv = append(append(argv, "--"), opt.Args...)
	}
	cmd := exec.Command(MiseCommand, argv...)
	cmd.Dir = cwd
	cmd.Stdout, cmd.Stderr = logFile, logFile // a file, not a pipe: leftover children cannot hold Orai open
	cmd.ExtraFiles = slots
	cmd.Env = append(append(os.Environ(), EnvJob+"="+p.Root, EnvJobID+"="+id), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return res, fmt.Errorf("start mise: %v", err)
	}
	logFile.Close()
	pgid := cmd.Process.Pid
	started(pgid)
	// mise runs each task in a process group of its own, so the groups to end are mise's
	// and those of everything under it, read before mise is gone and its children are
	// handed to init. What the task detached (a session, so a group, of its own) stays.
	groups := map[int]bool{}
	looked := false
	group := func(sig syscall.Signal) {
		groups[pgid] = true
		under, err := descendantGroups(pgid)
		if err != nil {
			res.stopErr = err
		}
		for _, g := range under {
			groups[g] = true
		}
		detached := detachedPIDs(p, id)
		for g := range groups {
			if !detached[g] {
				_ = syscall.Kill(-g, sig)
			}
		}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stopFollow := follow(logPath, out)
	deadline := time.NewTimer(opt.Timeout + KillGrace)
	defer deadline.Stop()
	tick := time.NewTicker(Poll)
	defer tick.Stop()
	var kill <-chan time.Time
	stop := func() {
		if kill == nil {
			group(syscall.SIGTERM)
			kill = time.After(KillGrace)
		}
	}
	var waitErr error
loop:
	for {
		select {
		case waitErr = <-done:
			break loop
		case <-signals:
			res.interrupted = true
			stop()
		case <-tick.C:
			if err := look(res.seen, pgid); err != nil && !looked {
				res.lookErr = err
			} else if err == nil {
				looked, res.lookErr = true, nil
			}
			if !res.cancelled && cancelled(p, id) {
				res.cancelled = true // said after the log stops: out is the follower's until then
				stop()
			}
		case <-kill:
			group(syscall.SIGKILL)
		case <-deadline.C:
			res.timedOut = true
			group(syscall.SIGKILL)
		}
	}
	if kill != nil || res.timedOut {
		group(syscall.SIGKILL) // what the task started and left behind
	}
	stopFollow()
	if res.cancelled {
		fmt.Fprintln(out, "cancelled: the task's process group was stopped")
	}
	if waitErr == nil {
		res.exit = 0
		return res, nil
	}
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		res.exit = exitErr.ExitCode()
		return res, nil
	}
	return res, waitErr
}

// summarize runs the project's summary task on a finished job, within SummaryTimeout.
// Its failure is reported and never changes the job's status.
func summarize(p *project.Project, r *Record, task string) ([]string, string) {
	seconds := int64((SummaryTimeout + time.Second - 1) / time.Second)
	cmd := exec.Command(MiseCommand, "run", "--timeout", fmt.Sprintf("%ds", seconds), task)
	cmd.Dir = r.Cwd
	cmd.Env = append(os.Environ(), EnvJob+"="+p.Root, "ORAI_JOB_ID="+r.ID, "ORAI_JOB_TASK="+r.Task,
		"ORAI_JOB_STATUS="+r.Status, "ORAI_JOB_LOG="+r.Log, "ORAI_JOB_FILES="+r.FilesDir,
		"ORAI_JOB_RECORD="+filepath.Join(recordDir(p, r.ID), "job.json"), "ORAI_JOB_CWD="+r.Cwd,
		"ORAI_JOB_STARTED_AT="+r.StartedAt)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Start(); err != nil {
		return nil, err.Error()
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-time.After(SummaryTimeout + KillGrace):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		return nil, "took longer than " + Short(SummaryTimeout)
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n") {
		if strings.TrimSpace(line) != "" && len(lines) < 30 {
			lines = append(lines, line)
		}
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		return lines, fmt.Sprintf("%s: %v %s", task, err, msg)
	}
	return lines, ""
}

// follow copies what is appended to path onto out until the returned stop is called,
// then copies the rest.
func follow(path string, out io.Writer) func() {
	f, err := os.Open(path)
	if err != nil {
		return func() {}
	}
	quit, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		defer f.Close()
		for {
			_, _ = io.Copy(out, f)
			select {
			case <-quit:
				_, _ = io.Copy(out, f)
				return
			case <-time.After(100 * time.Millisecond):
			}
		}
	}()
	return func() { close(quit); <-finished }
}
