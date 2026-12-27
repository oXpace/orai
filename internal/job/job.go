// Package job runs one declared mise task at a time per project, in the caller's
// worktree and with the caller's permissions, and records the result with the code it
// ran on under .orai/jobs. There is no runner process: the caller waits.
package job

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

// Statuses. waiting and running are written while a job is under way; the rest end it.
const (
	Waiting     = "waiting"
	Running     = "running"
	Passed      = "passed"
	Failed      = "failed"
	Changed     = "changed"
	Timeout     = "timeout"
	WaitTimeout = "wait_timeout"
	Interrupted = "interrupted"
	Error       = "error"
	// Cancelled: `orai job cancel` ended it. SourceMismatch: --require-same-source found
	// other code at the start than when it was asked for, so the task did not run.
	Cancelled      = "cancelled"
	SourceMismatch = "source_mismatch"
)

// EnvJob marks a job's children with the project root, so a nested `orai job run` in
// the same project fails at once instead of waiting for its own lock.
const EnvJob = "ORAI_JOB"

// Package-level so tests can swap them.
var (
	MiseCommand = "mise"
	// DefaultTimeout limits a run (D7: the most common CI job limit).
	DefaultTimeout = 60 * time.Minute
	// StaleGrace is how long a slot may look abandoned before a waiter gives up.
	StaleGrace = time.Minute
	// KillGrace is how long Orai lets mise stop on its own before killing it.
	KillGrace = 10 * time.Second
	// SummaryTimeout limits the project's summary task.
	SummaryTimeout = 30 * time.Second
	Poll           = time.Second
	Now            = time.Now
)

// Record is .orai/jobs/<ID>/job.json.
type Record struct {
	Schema int      `json:"schema"`
	ID     string   `json:"id"`
	Task   string   `json:"task"`
	Args   []string `json:"args,omitempty"`
	Lane   string   `json:"lane,omitempty"`
	Slot   int      `json:"slot,omitempty"` // 1-based, within the lane
	// Requires are the resources the task requires ([jobs.tasks]); Resources the slots
	// of them it took.
	Requires  []string       `json:"requires,omitempty"`
	Resources []HeldResource `json:"resources,omitempty"`
	// WaitingReason and WaitingOn say why a waiting job waits (absent once it runs).
	WaitingReason string     `json:"waiting_reason,omitempty"`
	WaitingOn     *WaitingOn `json:"waiting_on,omitempty"`
	// Memory is the task's expected memory in bytes ([jobs.tasks] memory), reserved
	// against [jobs.budget] while it runs.
	Memory int64 `json:"memory,omitempty"`
	// Files are the files [jobs] collect matched, copied under FilesDir before the slots
	// were let go; CollectNote says what was left out or failed.
	FilesDir    string   `json:"files_dir,omitempty"`
	Files       []string `json:"files,omitempty"`
	CollectNote string   `json:"collect_note,omitempty"`
	// Leftover are processes the task started that still ran when it ended, neither
	// detached nor (when the slots were let go) holding a slot.
	Leftover []Process `json:"leftover,omitempty"`
	// ProcessNote says that ps failed, so Leftover or a stop may be incomplete.
	ProcessNote   string  `json:"process_note,omitempty"`
	Role          string  `json:"role,omitempty"`
	Worktree      string  `json:"worktree"`
	Cwd           string  `json:"cwd"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	StartedAt     string  `json:"started_at,omitempty"`
	DeadlineAt    string  `json:"deadline_at,omitempty"`
	EndedAt       string  `json:"ended_at,omitempty"`
	TaskExitCode  *int    `json:"task_exit_code"`
	Source        *Source `json:"source"`
	SourceChanged *bool   `json:"source_changed"`
	// QueuedSource is the code when the job was asked for; ChangedWhileWaiting says
	// whether Source (the code at the start) differs from it.
	QueuedSource        *Source `json:"queued_source,omitempty"`
	ChangedWhileWaiting *bool   `json:"changed_while_waiting,omitempty"`
	// PGID is the task's process group, so a cancel can end what it started.
	PGID  int    `json:"pgid,omitempty"`
	Error string `json:"error,omitempty"`
	Log   string `json:"log"`
	// Summary is what the project's summary task printed ([jobs] summary).
	Summary      []string `json:"summary,omitempty"`
	SummaryError string   `json:"summary_error,omitempty"`
}

// UsageError is a mistake in what was asked (exit code 2); nothing was run or recorded.
type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

// Options for Run.
type Options struct {
	Task        string
	Args        []string // passed to the task after --
	Role        string
	Timeout     time.Duration // 0: DefaultTimeout
	WaitTimeout time.Duration // 0: wait as long as the slot is legitimately held
	// RequireSameSource ends the job without running it when the code at the start is
	// not the code it was asked for.
	RequireSameSource bool
}

func Dir(p *project.Project) string     { return filepath.Join(p.StateDir(), "jobs") }
func runLock(p *project.Project) string { return filepath.Join(Dir(p), "run.lock") }

// slotLock is slot i (0-based) of lane; the default lane's first is run.lock, as before
// lanes.
func slotLock(p *project.Project, lane string, i int) string {
	if lane == "" || (lane == config.DefaultLane && i == 0) {
		return runLock(p)
	}
	return filepath.Join(Dir(p), "slots", fmt.Sprintf("%s-%d.lock", lane, i+1))
}

// worktreeLock keeps a lane of several slots to one job per worktree.
func worktreeLock(p *project.Project, lane, worktree string) string {
	sum := sha256.Sum256([]byte(worktree))
	return filepath.Join(Dir(p), "slots", lane+"-wt-"+hex.EncodeToString(sum[:6])+".lock")
}

func cancelMark(p *project.Project, id string) string {
	return filepath.Join(recordDir(p, id), "cancel")
}

func cancelled(p *project.Project, id string) bool {
	_, err := os.Stat(cancelMark(p, id))
	return err == nil
}
func recordDir(p *project.Project, id string) string { return filepath.Join(Dir(p), id) }
func aliveLock(p *project.Project, id string) string {
	return filepath.Join(recordDir(p, id), "alive.lock")
}

var idPattern = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d-\d\d-\d\d\.\d{3}Z_pid\d+_[0-9a-f]{8}$`)

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z07:00") }

func write(p *project.Project, r *Record) error {
	return state.WriteJSON(filepath.Join(recordDir(p, r.ID), "job.json"), r)
}

// Terminal reports whether status ends a job.
func Terminal(status string) bool { return status != Waiting && status != Running && status != "" }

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

// openLock opens path for flock without taking it. Go opens files close-on-exec, so a
// child gets the lock only through ExtraFiles.
func openLock(path string) (*os.File, error) {
	if err := state.PrivateDirs(filepath.Dir(path)); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
}

func tryLock(f *os.File) (bool, error) {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

// held reports whether some process holds the lock at path.
func held(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	// Shared, so two readers probing at once do not see each other as the holder.
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return true
	}
	if err == nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	}
	return false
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

// judgeHolder reads who holds the slot and whether waiting on it is legitimate: its
// Orai is alive, or its run deadline has not passed (D7).
func judgeHolder(p *project.Project, path string) (id string, legit bool, note string) {
	data, _ := os.ReadFile(path)
	id = strings.TrimSpace(string(data))
	if !idPattern.MatchString(id) {
		return "", false, "an unknown process holds the job slot"
	}
	r, err := Load(p, id)
	if err != nil {
		return id, false, "job " + id + " (no record)"
	}
	note = fmt.Sprintf("job %s (%s", id, r.Task)
	if r.Role != "" {
		note += ", " + r.Role
	}
	if r.DeadlineAt != "" {
		note += ", runs until " + r.DeadlineAt
	}
	note += ")"
	if Terminal(r.Status) {
		return id, false, note + " ended but something it started still holds the slot"
	}
	if held(aliveLock(p, id)) {
		return id, true, note
	}
	deadline, err := time.Parse(time.RFC3339, r.DeadlineAt)
	return id, err == nil && Now().Before(deadline), note + " lost its Orai process"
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

// look adds root and its descendants as they are now to seen (pid → process group).
func look(seen map[int]int, root int) error {
	table, err := processes()
	if err != nil {
		return err
	}
	under := map[int]bool{root: true}
	for changed := true; changed; {
		changed = false
		for pid, pp := range table {
			if !under[pid] && under[pp[0]] {
				under[pid], changed = true, true
			}
		}
	}
	for pid := range under {
		if pp, ok := table[pid]; ok && pp[1] > 1 {
			seen[pid] = pp[1]
		}
	}
	return nil
}

// processes lists every process as pid → (ppid, pgid); tests replace it.
var processes = func() (map[int][2]int, error) {
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,pgid=").Output()
	if err != nil {
		return nil, toolError("ps", err)
	}
	table := map[int][2]int{}
	for _, line := range strings.Split(string(out), "\n") {
		var pid, ppid, pgid int
		if n, _ := fmt.Sscan(line, &pid, &ppid, &pgid); n == 3 {
			table[pid] = [2]int{ppid, pgid}
		}
	}
	return table, nil
}

// toolError names the tool that failed, with what it said.
func toolError(tool string, err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		return fmt.Errorf("%s: %w: %s", tool, err, strings.TrimSpace(string(exit.Stderr)))
	}
	return fmt.Errorf("%s: %w", tool, err)
}

// foundNone reports whether err is how ps and lsof say that nothing matched: exit 1
// without a word.
func foundNone(out []byte, err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == 1 && len(bytes.TrimSpace(out)) == 0 && len(exit.Stderr) == 0
}

// descendantGroups is the process groups of root's descendants other than its own.
func descendantGroups(root int) ([]int, error) {
	table, err := processes()
	if err != nil {
		return nil, err
	}
	under := map[int]bool{root: true}
	for changed := true; changed; {
		changed = false
		for pid, pp := range table {
			if !under[pid] && under[pp[0]] {
				under[pid], changed = true, true
			}
		}
	}
	seen := map[int]bool{}
	var groups []int
	for pid := range under {
		if g := table[pid][1]; pid != root && g > 1 && g != root && !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	return groups, nil
}

// lsofHolders lists the pids that have path open (lsof -t). It fails when lsof could not
// say: it is missing or failed with output of its own.
var lsofHolders = func(path string) (pids []int, err error) {
	out, err := exec.Command("lsof", "-t", path).Output()
	if err != nil && !foundNone(out, err) {
		return nil, toolError("lsof", err)
	}
	for _, field := range strings.Fields(string(out)) {
		var pid int
		if _, err := fmt.Sscan(field, &pid); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

// others is the pids holding path that are not the Orai of a job under way (or in its
// group): those open the slot only to wait on it.
func others(p *project.Project, path string) (pids []int, table map[int][2]int, err error) {
	all, err := lsofHolders(path)
	if err != nil {
		return nil, nil, err
	}
	if table, err = processes(); err != nil {
		return nil, nil, err
	}
	skip := oraiPIDs(p)
	for pid := range skip {
		if g := table[pid][1]; g > 1 {
			skip[-g] = true
		}
	}
	for _, pid := range all {
		if !skip[pid] && !skip[-table[pid][1]] {
			pids = append(pids, pid)
		}
	}
	return pids, table, nil
}

// holders is the process groups of what holds the lock at path, by lsof where there is
// one: a job's task outlives its Orai and mise, and only the slot it inherited leads
// to it. The Orai of a job under way and its group are left alone: it opens the slot
// only to wait on it.
func holders(p *project.Project, path string) ([]int, error) {
	pids, table, err := others(p, path)
	seen := map[int]bool{}
	var groups []int
	for _, pid := range pids {
		if g := table[pid][1]; g > 1 && !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	return groups, err
}

// heldByOthers reports whether the slot at path is held by something other than the Orai
// of a job under way. A waiting job takes the slot the moment its holder lets go and
// writes its own ID only after, so "locked and still naming the old job" alone does not
// mean the old job holds it. When lsof or ps cannot say, the lock alone decides.
func heldByOthers(p *project.Project, path string) bool {
	if !held(path) {
		return false
	}
	pids, _, err := others(p, path)
	return err != nil || len(pids) > 0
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

// Load reads one record. The ID must look like one, so it cannot leave .orai/jobs.
func Load(p *project.Project, id string) (*Record, error) {
	if !idPattern.MatchString(id) {
		return nil, &UsageError{fmt.Sprintf("not a job ID: %q", id)}
	}
	data, err := os.ReadFile(filepath.Join(recordDir(p, id), "job.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no job %s", id)
	}
	if err != nil {
		return nil, err
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("job %s: %v", id, err)
	}
	if r.StartedAt == "" {
		// 0.13.0 wrote the start time as "onStartat".
		var old struct {
			StartedAt string `json:"onStartat"`
		}
		if json.Unmarshal(data, &old) == nil {
			r.StartedAt = old.StartedAt
		}
	}
	return &r, nil
}

// View is a record as read now: a job whose Orai died shows as interrupted (the file is
// not changed), Current says whether its worktree still holds the same code, and
// LockHeld whether the slot is still taken in its name.
type View struct {
	Record
	Current  *bool `json:"current"`
	LockHeld bool  `json:"lock_held"`
	// Detached is what the task started with `orai job detach`, and whether it lives.
	Detached []Detached `json:"detached,omitempty"`
}

// snapshots computes each worktree's current code once per listing.
type snapshots map[string]*Source

func (s snapshots) of(dir string) *Source {
	if src, ok := s[dir]; ok {
		return src
	}
	src, err := Snapshot(dir)
	if err != nil {
		src = nil
	}
	s[dir] = src
	return src
}

func view(p *project.Project, r *Record, now snapshots) View {
	v := View{Record: *r}
	if !Terminal(r.Status) && !held(aliveLock(p, r.ID)) {
		v.Status = Interrupted
	}
	for _, path := range SlotPaths(p, r) {
		if data, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(data)) == r.ID && held(path) {
			v.LockHeld = true
		}
	}
	v.Detached, _ = loadDetached(p, r.ID)
	for i := range v.Detached {
		live := alive(v.Detached[i].PID)
		v.Detached[i].Alive = &live
	}
	if r.Source != nil {
		if current := now.of(r.Cwd); current != nil {
			same := *current == *r.Source
			v.Current = &same
		}
	}
	return v
}

// Show returns one job as read now.
func Show(p *project.Project, id string) (View, error) {
	r, err := Load(p, id)
	if err != nil {
		return View{}, err
	}
	return view(p, r, snapshots{}), nil
}

// List returns every recorded job, oldest first.
func List(p *project.Project) ([]View, error) {
	entries, err := os.ReadDir(Dir(p))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() && idPattern.MatchString(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	views, now := []View{}, snapshots{}
	for _, id := range ids {
		r, err := Load(p, id)
		if err != nil {
			if _, statErr := os.Stat(filepath.Join(recordDir(p, id), "job.json")); errors.Is(statErr, fs.ErrNotExist) {
				continue // a job still writing its first record
			}
			// Records are written whole (rename), so this one is damaged: shown, not
			// taken for no job.
			views = append(views, View{Record: Record{ID: id, Status: Error, Error: "unreadable record: " + err.Error()}})
			continue
		}
		views = append(views, view(p, r, now))
	}
	return views, nil
}

// Damaged is a job record that could not be read.
type Damaged struct {
	ID  string
	Err error
}

// Recent returns the records of the jobs under way and of those written since then,
// oldest first, without comparing code as List does. A job whose Orai died shows as
// interrupted.
func Recent(p *project.Project, since time.Time) ([]Record, []Damaged, error) {
	entries, err := os.ReadDir(Dir(p)) // sorted by name, so by time
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var records []Record
	var damaged []Damaged
	for _, e := range entries {
		id := e.Name()
		if !e.IsDir() || !idPattern.MatchString(id) {
			continue
		}
		info, err := os.Stat(filepath.Join(recordDir(p, id), "job.json"))
		if errors.Is(err, fs.ErrNotExist) {
			continue // a job still writing its first record
		}
		if err == nil && info.ModTime().Before(since) && !held(aliveLock(p, id)) {
			continue
		}
		r, err := Load(p, id)
		if err != nil {
			damaged = append(damaged, Damaged{id, err})
			continue
		}
		if !Terminal(r.Status) && !held(aliveLock(p, id)) {
			// It may have ended between the two looks: read it once more.
			if again, err := Load(p, id); err == nil {
				r = again
			}
			if !Terminal(r.Status) {
				r.Status = Interrupted
			}
		}
		records = append(records, *r)
	}
	return records, damaged, nil
}

// Short prints a duration the way it is typed: 60m, 90s, 1h30m.
func Short(d time.Duration) string {
	text := d.String()
	for _, zero := range []string{"m0s", "h0m"} {
		if strings.HasSuffix(text, zero) {
			text = strings.TrimSuffix(text, zero[1:])
		}
	}
	return text
}

// SlotPath is the slot file a job ran in ("" if it never took one).
func SlotPath(p *project.Project, r *Record) string {
	switch {
	case r.Slot > 0:
		return slotLock(p, r.Lane, r.Slot-1)
	case r.Status != Waiting && r.Lane == "":
		return runLock(p) // recorded before lanes
	}
	return ""
}

// SlotPaths are the slot files a job ran in: its lane's and its resources'.
func SlotPaths(p *project.Project, r *Record) []string {
	var paths []string
	if path := SlotPath(p, r); path != "" {
		paths = append(paths, path)
	}
	for _, res := range r.Resources {
		paths = append(paths, resourceLock(p, res.Name, res.Slot-1))
	}
	return paths
}

// HeldSlot is the first slot file of r that still names r and is held ("" if none).
func HeldSlot(p *project.Project, r *Record) string {
	for _, path := range SlotPaths(p, r) {
		if data, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(data)) == r.ID && held(path) {
			return path
		}
	}
	return ""
}

// heldInName reports whether a slot of r still names r and is held by something other
// than the Orai of a job under way.
func heldInName(p *project.Project, r *Record) bool {
	for _, path := range SlotPaths(p, r) {
		if data, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(data)) == r.ID && heldByOthers(p, path) {
			return true
		}
	}
	return false
}

// Cancel ends a waiting or running job: it leaves a mark the job's Orai acts on within
// a poll, and waits for the job to end. A job whose Orai is gone but whose task still
// holds its slot has its process group ended directly.
func Cancel(p *project.Project, id string, out io.Writer) (View, error) {
	r, err := Load(p, id)
	if err != nil {
		return View{}, err
	}
	if v := view(p, r, snapshots{}); Terminal(v.Status) && !v.LockHeld {
		return v, &UsageError{fmt.Sprintf("job %s already ended (%s)", id, v.Status)}
	}
	if err := os.WriteFile(cancelMark(p, id), []byte(stamp(Now())+"\n"), 0o600); err != nil {
		return View{}, err
	}
	limit := Now().Add(KillGrace + 5*Poll)
	for held(aliveLock(p, id)) && Now().Before(limit) {
		time.Sleep(Poll)
	}
	if r, err = Load(p, id); err != nil {
		return View{}, err
	}
	paths := SlotPaths(p, r)
	// stuck reads the job again and keeps LockHeld only while something other than a
	// waiting job's Orai holds a slot in its name.
	stuck := func() View {
		v := view(p, r, snapshots{})
		v.LockHeld = v.LockHeld && heldInName(p, r)
		return v
	}
	holdersOf := func() []int {
		var groups []int
		for _, path := range paths {
			found, err := holders(p, path)
			if err != nil {
				fmt.Fprintf(out, "warning: cannot tell which processes hold the slot (%v); only the recorded process group is ended\n", err)
			}
			groups = append(groups, found...)
		}
		return groups
	}
	v := stuck()
	if v.LockHeld && !held(aliveLock(p, id)) {
		groups := holdersOf()
		if r.PGID > 0 {
			groups = append(groups, r.PGID)
		}
		fmt.Fprintf(out, "job %s has no Orai process; ending what still holds its slot (process groups %v)\n", id, groups)
		signal := func(sig syscall.Signal) {
			for _, g := range groups {
				_ = syscall.Kill(-g, sig)
			}
		}
		signal(syscall.SIGTERM)
		for wait := Now().Add(KillGrace); v.LockHeld && Now().Before(wait); v = stuck() {
			time.Sleep(Poll)
		}
		if v.LockHeld {
			groups = append(groups, holdersOf()...)
			signal(syscall.SIGKILL)
			time.Sleep(Poll)
			v = stuck()
		}
	}
	if r.Status == Running || r.Status == Waiting {
		r.Status, r.EndedAt = Cancelled, stamp(Now())
		r.Error = "cancelled after its Orai process was gone"
		if err := write(p, r); err != nil {
			return v, err
		}
		v = stuck()
	}
	return v, nil
}
