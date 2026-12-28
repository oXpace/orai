package job

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/project"
)

// fakeMise stands in for mise: `tasks ls --local --json` lists the files in tasks/,
// `run --timeout D NAME` runs tasks/NAME with sh. Real mise is exercised by hand (see
// the change's design); these tests pin Orai's own behavior.
const fakeMise = `#!/bin/sh
dir=$(dirname "$0")/tasks
if [ "$1" = tasks ]; then
  printf '['; sep=''
  for f in "$dir"/*; do [ -e "$f" ] || continue; printf '%s{"name":"%s"}' "$sep" "$(basename "$f")"; sep=','; done
  printf ']\n'; exit 0
fi
[ "$1" = run ] && [ "$2" = --timeout ] || { echo "unexpected: $*" >&2; exit 99; }
task=$4; shift 4; [ "$1" = -- ] && shift
exec sh "$dir/$task" "$@"
`

type lab struct {
	p     *project.Project
	tasks string
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func newLab(t *testing.T, withGit bool) lab {
	t.Helper()
	for _, key := range []string{EnvJob, EnvJobID, EnvJobSlot, "ORAI_ROLE", "ORAI_PROJECT"} {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "mise"), []byte(fakeMise), 0o755); err != nil {
		t.Fatal(err)
	}
	tasks := filepath.Join(bin, "tasks")
	if err := os.Mkdir(tasks, 0o755); err != nil {
		t.Fatal(err)
	}
	old := MiseCommand
	MiseCommand = filepath.Join(bin, "mise")
	oldPoll, oldGrace, oldKill := Poll, StaleGrace, KillGrace
	Poll, StaleGrace, KillGrace = 20*time.Millisecond, 300*time.Millisecond, 200*time.Millisecond
	t.Cleanup(func() { MiseCommand, Poll, StaleGrace, KillGrace = old, oldPoll, oldGrace, oldKill })

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "orai.toml"), []byte("schema = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if withGit {
		if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("/.orai/\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git(t, root, "init", "-q", "-b", "trunk")
		git(t, root, "add", "-A")
		git(t, root, "commit", "-qm", "init")
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return lab{p: p, tasks: tasks}
}

func (l lab) task(t *testing.T, name, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(l.tasks, name), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (l lab) run(t *testing.T, task string, opt Options) (*Record, string, error) {
	t.Helper()
	opt.Task = task
	var out bytes.Buffer
	r, err := Run(l.p, l.p.Root, opt, &out)
	return r, out.String(), err
}

func TestPassesTaskArgumentsUnchanged(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", `for a in "$@"; do printf '<%s>' "$a"; done; echo`)
	args := []string{"--device", "Pixel 9", "--verbose", "te*"}
	r, out, err := l.run(t, "test", Options{Args: args})
	if err != nil || r.Status != Passed {
		t.Fatalf("got %+v %v", r, err)
	}
	if !strings.Contains(out, "<--device><Pixel 9><--verbose><te*>") {
		t.Fatalf("the task did not get the arguments as given: %q", out)
	}
	loaded, err := Load(l.p, r.ID)
	if err != nil || strings.Join(loaded.Args, "|") != strings.Join(args, "|") {
		t.Fatalf("the record does not keep the arguments: %+v %v", loaded, err)
	}
}

func TestRunsExactlyOneDeclaredTask(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "echo hello")
	for _, name := range []string{"te*", "nosuch", ""} {
		r, _, err := l.run(t, name, Options{})
		var usage *UsageError
		if !errors.As(err, &usage) || r != nil {
			t.Fatalf("%q: want a usage error and no record, got %v %v", name, r, err)
		}
	}
	if _, err := os.Stat(Dir(l.p)); !os.IsNotExist(err) {
		t.Fatalf("a refused task left records: %v", err)
	}
	r, out, err := l.run(t, "test", Options{})
	if err != nil || r.Status != Passed || *r.TaskExitCode != 0 {
		t.Fatalf("got %+v %v", r, err)
	}
	if !strings.Contains(out, "hello") || !strings.Contains(out, r.ID) {
		t.Fatalf("output does not follow the task: %q", out)
	}
	saved, err := Load(l.p, r.ID)
	if err != nil || saved.Status != Passed || saved.Source == nil || saved.Source.Head == "" {
		t.Fatalf("record: %+v %v", saved, err)
	}
	info, err := os.Stat(filepath.Join(Dir(l.p), r.ID, "job.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("record permissions: %v %v", info, err)
	}
}

func TestFailureKeepsTheTaskExitCode(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "bad", "exit 7")
	r, _, err := l.run(t, "bad", Options{})
	if err != nil || r.Status != Failed || r.TaskExitCode == nil || *r.TaskExitCode != 7 {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestChangedWhenTheCodeMovesDuringTheRun(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "gen", "echo x > generated.txt")
	r, _, err := l.run(t, "gen", Options{})
	if err != nil || r.Status != Changed || r.SourceChanged == nil || !*r.SourceChanged {
		t.Fatalf("got %+v %v", r, err)
	}
	v, err := Show(l.p, r.ID)
	if err != nil || v.Current == nil || *v.Current {
		t.Fatalf("a job before the change is not current: %+v %v", v, err)
	}
}

func TestSnapshotCoversUncommittedAndUntrackedContent(t *testing.T) {
	l := newLab(t, true)
	before, err := Snapshot(l.p.Root)
	if err != nil || before == nil {
		t.Fatal(before, err)
	}
	os.WriteFile(filepath.Join(l.p.Root, "new.txt"), []byte("a"), 0o644)
	withNew, _ := Snapshot(l.p.Root)
	os.WriteFile(filepath.Join(l.p.Root, "new.txt"), []byte("b"), 0o644)
	edited, _ := Snapshot(l.p.Root)
	os.WriteFile(filepath.Join(l.p.Root, ".gitignore"), []byte("/.orai/\n# edit\n"), 0o644)
	tracked, _ := Snapshot(l.p.Root)
	if *before == *withNew || *withNew == *edited || *edited == *tracked {
		t.Fatalf("hash missed a change: %v %v %v %v", before, withNew, edited, tracked)
	}
	os.MkdirAll(filepath.Join(l.p.Root, ".orai", "x"), 0o700)
	os.WriteFile(filepath.Join(l.p.Root, ".orai", "x", "f"), []byte("ignored"), 0o600)
	ignored, _ := Snapshot(l.p.Root)
	if *ignored != *tracked {
		t.Fatal("ignored files changed the hash")
	}
}

func TestOutsideGitTheResultStaysWithoutSource(t *testing.T) {
	l := newLab(t, false)
	l.task(t, "test", "true")
	r, _, err := l.run(t, "test", Options{})
	if err != nil || r.Status != Passed || r.Source != nil || r.SourceChanged != nil {
		t.Fatalf("got %+v %v", r, err)
	}
	if v, _ := Show(l.p, r.ID); v.Current != nil {
		t.Fatal("current must be unknown outside Git")
	}
}

func TestNestedJobFailsAtOnce(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "true")
	t.Setenv(EnvJob, l.p.Root)
	start := time.Now()
	r, _, err := l.run(t, "test", Options{})
	if err == nil || r != nil || time.Since(start) > 10*time.Second {
		t.Fatalf("nested run: %+v %v", r, err)
	}
}

func TestOutsideTheProjectIsRefused(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "true")
	var out bytes.Buffer
	_, err := Run(l.p, t.TempDir(), Options{Task: "test"}, &out)
	var usage *UsageError
	if !errors.As(err, &usage) {
		t.Fatalf("want a usage error, got %v", err)
	}
}

func TestOneJobAtATimeAcrossCallers(t *testing.T) {
	l := newLab(t, true)
	marker := filepath.Join(t.TempDir(), "running")
	// Fails if another job is inside at the same time.
	l.task(t, "test", `if ! mkdir "`+marker+`" 2>/dev/null; then echo overlap; exit 3; fi; sleep 0.2; rmdir "`+marker+`"`)
	var wg sync.WaitGroup
	results := make([]*Record, 3)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], _, _ = l.run(t, "test", Options{})
		}(i)
	}
	wg.Wait()
	for _, r := range results {
		if r == nil || r.Status != Passed {
			t.Fatalf("jobs overlapped or failed: %+v", r)
		}
	}
}

func TestChildHoldingTheSlotKeepsTheNextJobWaiting(t *testing.T) {
	l := newLab(t, true)
	// The task leaves a child that inherited the slot (fd 3) and lives on.
	l.task(t, "spawn", "(sleep 0.6) & echo started")
	l.task(t, "next", "true")
	first, _, err := l.run(t, "spawn", Options{})
	if err != nil || first.Status != Passed {
		t.Fatalf("%+v %v", first, err)
	}
	start := time.Now()
	r, out, err := l.run(t, "next", Options{})
	if err != nil {
		t.Fatal(err)
	}
	// The first job ended, so its slot looks abandoned: StaleGrace (300ms) ends the
	// wait unless the child let go first.
	if r.Status != WaitTimeout && r.Status != Passed {
		t.Fatalf("got %+v", r)
	}
	if r.Status == Passed && time.Since(start) < 100*time.Millisecond {
		t.Fatal("the next job started while the child held the slot")
	}
	if r.Status == WaitTimeout && (!strings.Contains(out, "held by pid") || !strings.Contains(out, "sleep")) {
		t.Fatalf("wait_timeout must name the process holding the slot: %q", out)
	}
}

func TestWaitTimeoutAndLegitimateHolder(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "slow", "sleep 1")
	l.task(t, "next", "true")
	done := make(chan *Record)
	go func() { r, _, _ := l.run(t, "slow", Options{}); done <- r }()
	waitRunning(t, l)
	// The holder is alive: StaleGrace does not end the wait, only --wait-timeout does.
	r, out, err := l.run(t, "next", Options{WaitTimeout: 500 * time.Millisecond})
	if err != nil || r.Status != WaitTimeout || r.StartedAt != "" {
		t.Fatalf("got %+v %v", r, err)
	}
	if !strings.Contains(out, "slow") {
		t.Fatalf("the waiter must name the running job: %q", out)
	}
	if slow := <-done; slow.Status != Passed {
		t.Fatalf("slow: %+v", slow)
	}
	// And without a limit it waits past StaleGrace for a live holder.
	go func() { r, _, _ := l.run(t, "slow", Options{}); done <- r }()
	waitRunning(t, l)
	r, _, err = l.run(t, "next", Options{})
	<-done
	if err != nil || r.Status != Passed {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestTimeoutEndsTheRun(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "hang", "exec sleep 60")
	start := time.Now()
	r, _, err := l.run(t, "hang", Options{Timeout: 200 * time.Millisecond})
	if err != nil || r.Status != Timeout {
		t.Fatalf("got %+v %v", r, err)
	}
	if time.Since(start) > 20*time.Second {
		t.Fatal("Orai did not stop mise after the limit")
	}
}

func TestInterruptIsRecordedEvenIfTheTaskSucceeds(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "trap 'exit 0' TERM; sleep 2 & wait")
	go func() {
		time.Sleep(300 * time.Millisecond)
		syscall.Kill(os.Getpid(), syscall.SIGINT)
	}()
	r, _, err := l.run(t, "test", Options{})
	if err != nil || r.Status != Interrupted {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestDeadOraiShowsAsInterrupted(t *testing.T) {
	l := newLab(t, true)
	id := "2026-11-30T00-00-00.000Z_pid1_0123abcd"
	r := &Record{Schema: 1, ID: id, Task: "test", Status: Running, Cwd: l.p.Root, Worktree: l.p.Root}
	if err := write(l.p, r); err != nil {
		t.Fatal(err)
	}
	views, err := List(l.p)
	if err != nil || len(views) != 1 || views[0].Status != Interrupted {
		t.Fatalf("got %+v %v", views, err)
	}
	saved, _ := Load(l.p, id)
	if saved.Status != Running {
		t.Fatal("reading must not rewrite the record")
	}
}

func TestLoadRejectsPathsOutsideJobs(t *testing.T) {
	l := newLab(t, true)
	for _, id := range []string{"../../orai.toml", "x/../y", ""} {
		var usage *UsageError
		if _, err := Load(l.p, id); !errors.As(err, &usage) {
			t.Fatalf("%q: %v", id, err)
		}
	}
}

func TestStartTimeIsStartedAtAndOldRecordsStillRead(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "true")
	r, _, err := l.run(t, "test", Options{})
	if err != nil || r.StartedAt == "" {
		t.Fatalf("got %+v %v", r, err)
	}
	data, err := os.ReadFile(filepath.Join(Dir(l.p), r.ID, "job.json"))
	if err != nil || !strings.Contains(string(data), `"started_at": "`+r.StartedAt+`"`) || strings.Contains(string(data), "onStartat") {
		t.Fatalf("the record must name the start time started_at: %s %v", data, err)
	}

	// 0.13.0 wrote it as onStartat.
	id := "2026-12-13T00-00-00.000Z_pid1_0123abcd"
	dir := filepath.Join(Dir(l.p), id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	old := `{"schema":1,"id":"` + id + `","task":"test","status":"passed","onStartat":"2026-12-13T00:00:01Z"}`
	if err := os.WriteFile(filepath.Join(dir, "job.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(l.p, id)
	if err != nil || loaded.StartedAt != "2026-12-13T00:00:01Z" {
		t.Fatalf("an 0.13.0 record lost its start time: %+v %v", loaded, err)
	}
}

func TestShort(t *testing.T) {
	for d, want := range map[time.Duration]string{time.Hour: "1h", 10 * time.Minute: "10m", 90 * time.Second: "1m30s", 2 * time.Second: "2s"} {
		if got := Short(d); got != want {
			t.Errorf("%v: %q", d, got)
		}
	}
}

// holdSlot makes the slot look taken by a job whose Orai is gone: the record says
// running until deadline, the slot names it, and this test holds the flock.
func holdSlot(t *testing.T, l lab, deadline time.Time) {
	t.Helper()
	id := "2026-11-30T00-00-00.000Z_pid1_0badc0de"
	r := &Record{Schema: 1, ID: id, Task: "ghost", Status: Running, Cwd: l.p.Root, Worktree: l.p.Root,
		DeadlineAt: stamp(deadline)}
	if err := write(l.p, r); err != nil {
		t.Fatal(err)
	}
	f, err := openLock(runLock(l.p))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	if ok, err := tryLock(f); !ok || err != nil {
		t.Fatal(ok, err)
	}
	f.Truncate(0)
	f.WriteAt([]byte(id+"\n"), 0)
}

// A job that has just taken the slot names itself there before its slow first steps
// (hashing the work tree), so a waiter does not take the previous job's ended record
// for an abandoned slot and give up (seen on CI as a wait_timeout).
func TestANewHolderNamesItselfBeforeItsFirstSteps(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "test", "true")
	if r, _, err := l.run(t, "test", Options{}); err != nil || r.Status != Passed {
		t.Fatalf("first job: %+v %v", r, err)
	}
	old := snapshot
	t.Cleanup(func() { snapshot = old })
	var once sync.Once
	slow := make(chan struct{})
	snapshot = func(dir string) (*Source, error) {
		once.Do(func() { close(slow); time.Sleep(3 * StaleGrace) })
		return old(dir)
	}
	done := make(chan *Record)
	go func() { r, _, _ := l.run(t, "test", Options{}); done <- r }()
	<-slow
	r, out, err := l.run(t, "test", Options{})
	if err != nil || r.Status != Passed {
		t.Fatalf("waiter: %+v %v %q", r, err, out)
	}
	if r := <-done; r == nil || r.Status != Passed {
		t.Fatalf("holder: %+v", r)
	}
}

func TestDeadHolderIsWaitedForUntilItsDeadline(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "next", "true")
	// The clock starts before the slot is taken, so slow setup on a CI machine eats
	// into the deadline instead of making the wait look short.
	start := time.Now()
	holdSlot(t, l, start.Add(600*time.Millisecond))
	r, out, err := l.run(t, "next", Options{})
	if err != nil || r.Status != WaitTimeout || !strings.Contains(out, "lsof") {
		t.Fatalf("got %+v %v %q", r, err, out)
	}
	// Deadline (600ms) then StaleGrace (300ms): not the grace alone.
	if waited := time.Since(start); waited < 850*time.Millisecond {
		t.Fatalf("gave up after %v, before the holder's deadline and grace", waited)
	}
}

func TestDeadHolderPastItsDeadlineEndsAfterTheGrace(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "next", "true")
	holdSlot(t, l, time.Now().Add(-time.Second))
	start := time.Now()
	r, _, err := l.run(t, "next", Options{})
	if err != nil || r.Status != WaitTimeout {
		t.Fatalf("got %+v %v", r, err)
	}
	// Only StaleGrace (300ms) applies; the bound is loose for busy machines but far
	// below waiting on a live holder (which never ends here).
	if waited := time.Since(start); waited > 20*time.Second {
		t.Fatalf("waited %v for a holder past its deadline", waited)
	}
	if v, _ := Show(l.p, "2026-11-30T00-00-00.000Z_pid1_0badc0de"); v.Status != Interrupted || !v.LockHeld {
		t.Fatalf("the dead holder: %+v", v)
	}
}

// Cancelling a job whose Orai is gone ends what holds its slot, but not a job run
// waiting on that slot in another process: it keeps the slot file open to wait.
func TestCancelOfAnAbandonedSlotSparesTheWaiter(t *testing.T) {
	l := newLab(t, true)
	// Longer than KillGrace, so a KILL pass aimed at the slot would reach it.
	l.task(t, "next", "sleep 1")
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
	// The task outlived its Orai: it alone holds the slot, in a group of its own, and
	// ignores TERM (#172: a grandchild left by a parent that ended first), so only the
	// KILL pass ends it.
	task := exec.Command("sh", "-c", "trap '' TERM; sleep 30")
	task.ExtraFiles = []*os.File{f}
	task.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := task.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = task.Process.Kill(); _, _ = task.Process.Wait() })
	f.Close()
	r := &Record{Schema: 1, ID: id, Task: "ghost", Status: Running, Cwd: l.p.Root, Worktree: l.p.Root,
		PGID: task.Process.Pid, DeadlineAt: stamp(time.Now().Add(time.Hour))}
	if err := write(l.p, r); err != nil {
		t.Fatal(err)
	}

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	waiter := exec.Command(self, "next")
	waiter.Env = append(os.Environ(), "ORAI_TEST_RUN="+l.p.Root, "ORAI_TEST_MISE="+MiseCommand)
	waiter.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout, stderr bytes.Buffer
	waiter.Stdout, waiter.Stderr = &stdout, &stderr
	if err := waiter.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = waiter.Process.Kill() })
	until(t, "the waiter to wait", func() bool { return count(l, Waiting) == 1 })

	var out bytes.Buffer
	start := time.Now()
	v, err := Cancel(l.p, id, &out)
	if took := time.Since(start); took > 20*time.Second { // well before the task's own sleep ends
		t.Fatalf("cancel took %v", took)
	}
	if err != nil || v.Status != Cancelled || v.LockHeld {
		t.Fatalf("the abandoned job: %+v %v %q", v, err, out.String())
	}
	if err := waiter.Wait(); err != nil || strings.TrimSpace(stdout.String()) != Passed {
		t.Fatalf("the waiter must go on and pass: %v %q %q", err, stdout.String(), stderr.String())
	}
}

// A waiting job takes the slot the moment the abandoned task lets go, and writes its own
// ID only after. Cancel reading in that gap sees the old ID on a locked slot; the lock is
// the waiter's, so the old job no longer holds it.
func TestCancelSeesTheWaiterTakeTheSlotBeforeItsID(t *testing.T) {
	l := newLab(t, true)
	ghost := "2026-11-30T00-00-00.000Z_pid1_0badc0de"
	if err := write(l.p, &Record{Schema: 1, ID: ghost, Task: "ghost", Status: Running, Cwd: l.p.Root,
		Worktree: l.p.Root, DeadlineAt: stamp(time.Now().Add(time.Hour))}); err != nil {
		t.Fatal(err)
	}
	// This process is the waiter: a job under way whose Orai has just locked the slot.
	f, err := openLock(runLock(l.p))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if ok, err := tryLock(f); !ok || err != nil {
		t.Fatal(ok, err)
	}
	f.WriteAt([]byte(ghost+"\n"), 0)
	var out bytes.Buffer
	v, err := Cancel(l.p, ghost, &out)
	if err != nil || v.Status != Cancelled || v.LockHeld {
		t.Fatalf("the waiter's lock was taken for the ghost's: %+v %v %q", v, err, out.String())
	}

	// When lsof cannot say who holds the slot, the lock alone decides, as before.
	old := lsofHolders
	lsofHolders = func(string) ([]int, error) { return nil, errors.New("lsof: no") }
	t.Cleanup(func() { lsofHolders = old })
	if !heldByOthers(l.p, runLock(l.p)) {
		t.Fatal("without lsof a held slot must count as held")
	}
}

// Looking up who holds the slot takes time. When the waiter writes its ID and starts its
// task meanwhile, the holder found is the waiter's task: the old job holds nothing (#206).
func TestCancelSeesTheWaiterStartWhileItLooksUpTheHolder(t *testing.T) {
	l := newLab(t, true)
	ghost, next := "2026-11-30T00-00-00.000Z_pid1_0badc0de", "2026-11-30T00-00-01.000Z_pid1_0badc0de"
	r := &Record{Schema: 1, ID: ghost, Task: "ghost", Status: Running, Cwd: l.p.Root, Worktree: l.p.Root}
	f, err := openLock(runLock(l.p))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if ok, err := tryLock(f); !ok || err != nil {
		t.Fatal(ok, err)
	}
	f.WriteAt([]byte(ghost+"\n"), 0)
	old := lsofHolders
	t.Cleanup(func() { lsofHolders = old })
	lsofHolders = func(string) ([]int, error) { return []int{1}, nil }
	if !heldInName(l.p, r) {
		t.Fatal("a slot that names the job and is held by another process is held in its name")
	}
	lsofHolders = func(string) ([]int, error) {
		f.WriteAt([]byte(next+"\n"), 0)
		return []int{1}, nil
	}
	if heldInName(l.p, r) {
		t.Fatal("the slot names the next job now")
	}
}

// waitRunning waits until some job holds the slot and runs, instead of guessing how
// long starting takes on a slow machine.
func waitRunning(t *testing.T, l lab) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		views, _ := List(l.p)
		for _, v := range views {
			if v.Status == Running {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no job started running")
}
