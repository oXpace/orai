// Package job runs one declared mise task at a time per project, in the caller's
// worktree and with the caller's permissions, and records the result with the code it
// ran on under .orai/jobs. There is no runner process: the caller waits.
package job

import (
	"path/filepath"
	"regexp"
	"time"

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

func Dir(p *project.Project) string { return filepath.Join(p.StateDir(), "jobs") }

func recordDir(p *project.Project, id string) string { return filepath.Join(Dir(p), id) }

var idPattern = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d-\d\d-\d\d\.\d{3}Z_pid\d+_[0-9a-f]{8}$`)

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z07:00") }

func write(p *project.Project, r *Record) error {
	return state.WriteJSON(filepath.Join(recordDir(p, r.ID), "job.json"), r)
}

// Terminal reports whether status ends a job.
func Terminal(status string) bool { return status != Waiting && status != Running && status != "" }
