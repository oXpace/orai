// Package job runs one declared mise task at a time per project, in the caller's
// worktree and with the caller's permissions, and records the result with the code it
// ran on under .orai/jobs. There is no runner process: the caller waits.
package job

import (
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
	Poll      = time.Second
	Now       = time.Now
)

// Record is .orai/jobs/<ID>/job.json.
type Record struct {
	Schema        int      `json:"schema"`
	ID            string   `json:"id"`
	Task          string   `json:"task"`
	Args          []string `json:"args,omitempty"`
	Role          string   `json:"role,omitempty"`
	Worktree      string   `json:"worktree"`
	Cwd           string   `json:"cwd"`
	Status        string   `json:"status"`
	CreatedAt     string   `json:"created_at"`
	StartedAt     string   `json:"started_at,omitempty"`
	DeadlineAt    string   `json:"deadline_at,omitempty"`
	EndedAt       string   `json:"ended_at,omitempty"`
	TaskExitCode  *int     `json:"task_exit_code"`
	Source        *Source  `json:"source"`
	SourceChanged *bool    `json:"source_changed"`
	Error         string   `json:"error,omitempty"`
	Log           string   `json:"log"`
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
}

func Dir(p *project.Project) string                  { return filepath.Join(p.StateDir(), "jobs") }
func runLock(p *project.Project) string              { return filepath.Join(Dir(p), "run.lock") }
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
	now := Now()
	r := &Record{Schema: 1, ID: mail.NewID(now), Task: opt.Task, Args: opt.Args, Role: opt.Role, Cwd: cwd, Worktree: cwd,
		Status: Waiting, CreatedAt: stamp(now)}
	if top, err := worktreeTop(cwd); err == nil {
		r.Worktree = top
	}
	r.Log = filepath.Join(recordDir(p, r.ID), "output.log")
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

	slot, err := openLock(runLock(p))
	if err != nil {
		return fail(err)
	}
	defer slot.Close() // closing (not unlocking) leaves the lock with a child that inherited it
	status, err := wait(p, slot, opt.WaitTimeout, signals, out)
	if err != nil {
		return fail(err)
	}
	if status != "" {
		r.Status, r.EndedAt = status, stamp(Now())
		return r, write(p, r)
	}

	started := Now()
	r.Status, r.StartedAt, r.DeadlineAt = Running, stamp(started), stamp(started.Add(opt.Timeout))
	if err := write(p, r); err != nil {
		return fail(err)
	}
	// Right after the record carries the deadline, so a waiter reading the ID can judge
	// it, and before the slow first steps: until then the slot still names the previous
	// job, whose ended record a waiter would take for an abandoned slot.
	if err := slot.Truncate(0); err != nil {
		return fail(err)
	}
	if _, err := slot.WriteAt([]byte(r.ID+"\n"), 0); err != nil {
		return fail(err)
	}
	if r.Source, err = snapshot(cwd); err != nil {
		return fail(err)
	}
	if err := write(p, r); err != nil {
		return fail(err)
	}
	fmt.Fprintf(out, "job %s: running %s in %s (limit %s)\n", r.ID, r.Task, cwd, Short(opt.Timeout))

	exit, interrupted, timedOut, err := execute(cwd, p.Root, opt, slot, r.Log, signals, out)
	if err != nil {
		return fail(err)
	}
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
	return r, write(p, r)
}

// wait takes the run slot. It returns "" once the slot is ours, or the status that
// ended the wait (wait_timeout, interrupted).
func wait(p *project.Project, slot *os.File, limit time.Duration, signals <-chan os.Signal, out io.Writer) (string, error) {
	begin := Now()
	announced, staleHolder := "\x00", ""
	var staleSince time.Time
	for {
		ok, err := tryLock(slot)
		if err != nil {
			return "", err
		}
		if ok {
			return "", nil
		}
		holder, legit, note := judgeHolder(p)
		if holder != announced {
			announced = holder
			fmt.Fprintf(out, "waiting: %s\n", note)
		}
		now := Now()
		if legit {
			staleSince, staleHolder = time.Time{}, ""
		} else if staleSince.IsZero() || staleHolder != holder {
			staleSince, staleHolder = now, holder
		} else if now.Sub(staleSince) >= StaleGrace {
			fmt.Fprintf(out, "the job slot is held without a running job (%s); find the process with: lsof %s\n",
				note, runLock(p))
			return WaitTimeout, nil
		}
		if limit > 0 && now.Sub(begin) >= limit {
			fmt.Fprintf(out, "gave up after waiting %s (--wait-timeout)\n", limit)
			return WaitTimeout, nil
		}
		select {
		case <-signals:
			return Interrupted, nil
		case <-time.After(Poll):
		}
	}
}

// judgeHolder reads who holds the slot and whether waiting on it is legitimate: its
// Orai is alive, or its run deadline has not passed (D7).
func judgeHolder(p *project.Project) (id string, legit bool, note string) {
	data, _ := os.ReadFile(runLock(p))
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

// execute runs mise with the slot inherited and output going to the log, and follows
// the log onto out. It returns the task's exit code (-1 if it has none).
func execute(cwd, root string, opt Options, slot *os.File, logPath string, signals <-chan os.Signal, out io.Writer) (int, bool, bool, error) {
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return -1, false, false, err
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
	cmd.ExtraFiles = []*os.File{slot}
	cmd.Env = append(os.Environ(), EnvJob+"="+root)
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return -1, false, false, fmt.Errorf("start mise: %v", err)
	}
	logFile.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stopFollow := follow(logPath, out)
	deadline := time.NewTimer(opt.Timeout + KillGrace)
	defer deadline.Stop()
	var interrupted, timedOut bool
	var kill <-chan time.Time
	var waitErr error
loop:
	for {
		select {
		case waitErr = <-done:
			break loop
		case <-signals:
			if !interrupted {
				interrupted = true
				_ = cmd.Process.Signal(syscall.SIGTERM)
				kill = time.After(KillGrace)
			}
		case <-kill:
			_ = cmd.Process.Kill()
		case <-deadline.C:
			timedOut = true
			_ = cmd.Process.Kill()
		}
	}
	stopFollow()
	if waitErr == nil {
		return 0, interrupted, timedOut, nil
	}
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		return exitErr.ExitCode(), interrupted, timedOut, nil
	}
	return -1, interrupted, timedOut, waitErr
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
	return &r, nil
}

// View is a record as read now: a job whose Orai died shows as interrupted (the file is
// not changed), Current says whether its worktree still holds the same code, and
// LockHeld whether the slot is still taken in its name.
type View struct {
	Record
	Current  *bool `json:"current"`
	LockHeld bool  `json:"lock_held"`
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
	if data, err := os.ReadFile(runLock(p)); err == nil && strings.TrimSpace(string(data)) == r.ID {
		v.LockHeld = held(runLock(p))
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
			continue // a job still writing its first record
		}
		views = append(views, view(p, r, now))
	}
	return views, nil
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

// RunLockPath is where the slot lives, for `lsof` advice.
func RunLockPath(p *project.Project) string { return runLock(p) }
