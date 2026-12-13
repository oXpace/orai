package job

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
)

// gate is a file a task waits for, so a test decides when the task ends instead of
// guessing with sleeps.
func gate(t *testing.T) (string, func()) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "open")
	return path, func() { os.WriteFile(path, nil, 0o644) }
}

func waitScript(path string) string {
	return "while [ ! -e '" + path + "' ]; do sleep 0.02; done\n"
}

// until polls cond for up to 10s.
func until(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func count(l lab, status string) int {
	views, _ := List(l.p)
	n := 0
	for _, v := range views {
		if v.Status == status {
			n++
		}
	}
	return n
}

type result struct {
	r   *Record
	out string
	err error
}

func (l lab) start(t *testing.T, cwd, task string, opt Options) chan result {
	t.Helper()
	opt.Task = task
	done := make(chan result, 1)
	go func() {
		var out bytes.Buffer
		r, err := Run(l.p, cwd, opt, &out)
		done <- result{r, out.String(), err}
	}()
	return done
}

// waited runs check while hold keeps the slot, applies change once check waits, then
// lets hold end.
func waited(t *testing.T, l lab, opt Options, change func()) (result, string) {
	t.Helper()
	path, open := gate(t)
	ran := filepath.Join(t.TempDir(), "ran")
	l.task(t, "hold", waitScript(path))
	l.task(t, "check", "echo ran > '"+ran+"'\n")
	holder := l.start(t, l.p.Root, "hold", Options{})
	until(t, "the holder to run", func() bool { return count(l, Running) == 1 })
	waiter := l.start(t, l.p.Root, "check", opt)
	until(t, "the check to wait", func() bool { return count(l, Waiting) == 1 })
	change()
	open()
	if h := <-holder; h.err != nil || h.r.Status == Error {
		t.Fatalf("holder: %+v", h)
	}
	return <-waiter, ran
}

func TestCodeThatChangedWhileWaitingIsRecorded(t *testing.T) {
	l := newLab(t, true)
	got, _ := waited(t, l, Options{}, func() { os.WriteFile(filepath.Join(l.p.Root, "marker"), []byte("after"), 0o644) })
	if got.err != nil || got.r.Status != Passed || got.r.ChangedWhileWaiting == nil || !*got.r.ChangedWhileWaiting {
		t.Fatalf("got %+v", got)
	}
	if !strings.Contains(got.out, "files changed on the same HEAD") {
		t.Fatalf("no note: %q", got.out)
	}
}

func TestACleanWaitIsNotAChange(t *testing.T) {
	l := newLab(t, true)
	got, _ := waited(t, l, Options{RequireSameSource: true}, func() {})
	if got.err != nil || got.r.Status != Passed || got.r.ChangedWhileWaiting == nil || *got.r.ChangedWhileWaiting {
		t.Fatalf("got %+v", got)
	}
}

func TestRequireSameSourceDoesNotRunOtherCode(t *testing.T) {
	l := newLab(t, true)
	got, ran := waited(t, l, Options{RequireSameSource: true}, func() {
		os.WriteFile(filepath.Join(l.p.Root, "marker"), []byte("after"), 0o644)
		git(t, l.p.Root, "add", "marker")
		git(t, l.p.Root, "commit", "-qm", "moved")
	})
	if got.err != nil || got.r.Status != SourceMismatch || !strings.Contains(got.r.Error, "HEAD moved") || got.r.StartedAt == "" {
		t.Fatalf("got %+v", got)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Fatal("the task ran on other code")
	}
}

func TestRequireSameSourceNeedsGit(t *testing.T) {
	l := newLab(t, false)
	l.task(t, "check", "true")
	_, _, err := l.run(t, "check", Options{RequireSameSource: true})
	var usage *UsageError
	if !errors.As(err, &usage) {
		t.Fatalf("err = %v", err)
	}
}

func lanes(l lab, jobs *config.Jobs) { l.p.Config.Jobs = jobs }

func TestALaneRunsItsSlotsInDifferentWorktrees(t *testing.T) {
	l := newLab(t, true)
	lanes(l, &config.Jobs{Lanes: map[string]config.Lane{"build": {Slots: 2, Tasks: []string{"build"}}}})
	other := filepath.Join(t.TempDir(), "wt")
	git(t, l.p.Root, "worktree", "add", "-q", other)
	other, _ = filepath.EvalSymlinks(other)
	path, open := gate(t)
	l.task(t, "build", waitScript(path))
	l.task(t, "lint", "true")
	a := l.start(t, l.p.Root, "build", Options{})
	b := l.start(t, other, "build", Options{})
	until(t, "two builds to run at once", func() bool { return count(l, Running) == 2 })
	c := l.start(t, l.p.Root, "build", Options{})
	until(t, "a third build in the same worktree to wait", func() bool { return count(l, Waiting) == 1 })
	// The default lane is its own: it does not wait for the build lane.
	if r, _, err := l.run(t, "lint", Options{}); err != nil || r.Status != Passed || r.Lane != config.DefaultLane {
		t.Fatalf("lint: %+v %v", r, err)
	}
	open()
	slots := map[int]bool{}
	for _, ch := range []chan result{a, b, c} {
		got := <-ch
		if got.err != nil || got.r.Status != Passed || got.r.Lane != "build" {
			t.Fatalf("build: %+v", got)
		}
		slots[got.r.Slot] = true
	}
	if !slots[1] || !slots[2] {
		t.Fatalf("slots used: %v", slots)
	}
}

func TestCancelAWaitingJob(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	defer open()
	l.task(t, "hold", waitScript(path))
	holder := l.start(t, l.p.Root, "hold", Options{})
	until(t, "the holder to run", func() bool { return count(l, Running) == 1 })
	waiter := l.start(t, l.p.Root, "hold", Options{})
	var id string
	until(t, "the second job to wait", func() bool {
		views, _ := List(l.p)
		for _, v := range views {
			if v.Status == Waiting {
				id = v.ID
			}
		}
		return id != ""
	})
	if v, err := Cancel(l.p, id, &bytes.Buffer{}); err != nil || v.Status != Cancelled {
		t.Fatalf("cancel: %+v %v", v, err)
	}
	if got := <-waiter; got.r.Status != Cancelled || got.r.StartedAt != "" {
		t.Fatalf("waiter: %+v", got)
	}
	open()
	<-holder
}

// A running job's whole process group ends, including a child that ignores TERM and
// still holds the slot it inherited.
func TestCancelEndsWhatTheTaskStarted(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	defer open()
	l.task(t, "stubborn", "sh -c 'trap \"\" TERM; while :; do sleep 0.05; done' &\n"+waitScript(path))
	done := l.start(t, l.p.Root, "stubborn", Options{})
	var id string
	until(t, "the job to run", func() bool {
		views, _ := List(l.p)
		for _, v := range views {
			if v.Status == Running && v.PGID > 0 {
				id = v.ID
			}
		}
		return id != ""
	})
	v, err := Cancel(l.p, id, &bytes.Buffer{})
	if err != nil || v.Status != Cancelled {
		t.Fatalf("cancel: %+v %v", v, err)
	}
	if got := <-done; got.r.Status != Cancelled {
		t.Fatalf("job: %+v", got)
	}
	until(t, "the slot to be free", func() bool { v, _ := Show(l.p, id); return !v.LockHeld })
	if _, err := Cancel(l.p, id, &bytes.Buffer{}); err == nil {
		t.Fatal("cancelling an ended job succeeded")
	}
}

func TestSummaryTaskReadsTheLogAndNeverChangesTheResult(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "echo '3 tests, 1 failed'; exit 1\n")
	l.task(t, "digest", "echo \"$ORAI_JOB_TASK $ORAI_JOB_STATUS\"; tail -1 \"$ORAI_JOB_LOG\"\n")
	lanes(l, &config.Jobs{Summary: "digest"})
	r, out, err := l.run(t, "test", Options{})
	if err != nil || r.Status != Failed || strings.Join(r.Summary, "|") != "test failed|3 tests, 1 failed" {
		t.Fatalf("got %+v %v", r, err)
	}
	if !strings.Contains(out, "summary: 3 tests, 1 failed") {
		t.Fatalf("out %q", out)
	}
	l.task(t, "digest", "echo partial; exit 3\n")
	l.task(t, "test", "true\n")
	r, _, err = l.run(t, "test", Options{})
	if err != nil || r.Status != Passed || r.SummaryError == "" || r.Summary[0] != "partial" {
		t.Fatalf("failing summary: %+v %v", r, err)
	}
}

// A job whose Orai died leaves its task holding the slot; cancel ends that task's group
// and records the job as cancelled.
func TestCancelEndsATaskThatOutlivedItsOrai(t *testing.T) {
	l := newLab(t, true)
	id := "2026-11-30T00-00-00.000Z_pid1_0badc0de"
	f, err := openLock(runLock(l.p))
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := tryLock(f); !ok || err != nil {
		t.Fatal(ok, err)
	}
	f.Truncate(0)
	f.WriteAt([]byte(id+"\n"), 0)
	cmd := exec.Command("sh", "-c", "trap '' TERM; while :; do sleep 0.05; done")
	cmd.ExtraFiles = []*os.File{f}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	f.Close() // only the task holds the slot now
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	r := &Record{Schema: 1, ID: id, Task: "ghost", Status: Running, Cwd: l.p.Root, Worktree: l.p.Root,
		StartedAt: stamp(time.Now()), DeadlineAt: stamp(time.Now().Add(time.Hour)), PGID: cmd.Process.Pid}
	if err := write(l.p, r); err != nil {
		t.Fatal(err)
	}
	v, err := Cancel(l.p, id, &bytes.Buffer{})
	if err != nil || v.Status != Cancelled || v.LockHeld {
		t.Fatalf("cancel: %+v %v", v, err)
	}
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		t.Fatal("the task survived")
	}
}
