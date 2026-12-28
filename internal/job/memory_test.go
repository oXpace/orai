package job

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
)

func budgetLab(t *testing.T, budget int64, pause bool) lab {
	t.Helper()
	l := newLab(t, true)
	lanes(l, &config.Jobs{
		Lanes: map[string]config.Lane{"a": {Slots: 1, Tasks: []string{"big"}}, "b": {Slots: 1, Tasks: []string{"big2", "huge"}},
			"c": {Slots: 1, Tasks: []string{"small"}}},
		Tasks:  map[string]config.Task{"big": {Memory: 8 << 30}, "big2": {Memory: 8 << 30}, "huge": {Memory: 20 << 30}},
		Budget: config.Budget{Memory: budget, PauseOnPressure: pause},
	})
	return l
}

func fakePressure(t *testing.T, level *atomic.Int32) {
	t.Helper()
	old := MemoryPressure
	MemoryPressure = func() (int, bool) {
		n := int(level.Load())
		return n, n > 0
	}
	t.Cleanup(func() { MemoryPressure = old })
}

// 시나리오: 예산을 넘으면 함께 시작하지 않는다 / 예산보다 큰 요청은 바로 오류
func TestMemoryBudgetHoldsBackNewJobs(t *testing.T) {
	l := budgetLab(t, 12<<30, false)
	path, open := gate(t)
	l.task(t, "big", waitScript(path))
	l.task(t, "big2", "true")
	l.task(t, "small", "true")
	l.task(t, "huge", "true")
	big := l.start(t, l.p.Root, "big", Options{})
	until(t, "the first to run", func() bool { return count(l, Running) == 1 })
	big2 := l.start(t, l.p.Root, "big2", Options{})
	var v View
	until(t, "the second to wait on the budget", func() bool {
		var ok bool
		v, ok = viewOf(t, l, "big2", Waiting)
		return ok && v.WaitingReason == WaitBudget
	})
	if v.WaitingOn == nil || v.WaitingOn.Detail != "8GiB asked, 8GiB of 12GiB reserved by running jobs" || v.Memory != 8<<30 {
		t.Fatalf("waiting: %+v %+v", v.WaitingOn, v.Record)
	}
	// A job that declares no memory is not held back.
	if r, _, err := l.run(t, "small", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("small: %+v %v", r, err)
	}
	open()
	<-big
	if got := <-big2; got.r.Status != Passed {
		t.Fatalf("big2: %+v", got.r)
	}
	start := time.Now()
	r, _, err := l.run(t, "huge", Options{})
	if err == nil || r.Status != Error || !strings.Contains(r.Error, "more than [jobs.budget] memory 12GiB") || time.Since(start) > 10*time.Second {
		t.Fatalf("huge: %+v %v", r, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(Dir(l.p), "running")); len(entries) != 0 {
		t.Fatalf("running marks left: %v", entries)
	}
}

// 시나리오: 경고 중 단독 job / 경고 중 다른 예약이 있다 / 위험 단계 (가짜 입력) / 읽지 못하면 예산만
func TestMemoryPressureHoldsAndResumes(t *testing.T) {
	l := budgetLab(t, 0, true)
	var level atomic.Int32
	level.Store(2)
	fakePressure(t, &level)
	path, open := gate(t)
	l.task(t, "big", waitScript(path))
	l.task(t, "big2", "true")
	l.task(t, "small", "true")
	pressed := func(detail string) func() bool {
		return func() bool {
			v, ok := viewOf(t, l, "big2", Waiting)
			return ok && v.WaitingReason == WaitPressure && v.WaitingOn.Detail == detail
		}
	}
	// Warn: alone it starts, beside another reservation it waits for that job's end.
	big := l.start(t, l.p.Root, "big", Options{})
	until(t, "the only job to run under a warning", func() bool { return count(l, Running) == 1 })
	big2 := l.start(t, l.p.Root, "big2", Options{})
	until(t, "the second to wait on pressure", pressed("system memory pressure warn (level 2), 8GiB asked, 8GiB reserved by running jobs, no budget set"))
	if r, _, err := l.run(t, "small", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("small under pressure: %+v %v", r, err)
	}
	open()
	<-big
	if got := <-big2; got.r.Status != Passed || !strings.Contains(got.out, "waiting: system memory pressure warn (level 2)") {
		t.Fatalf("big2: %+v %q", got.r, got.out)
	}
	// Critical: even alone it waits, and starts once that is over.
	l.p.Config.Jobs.Budget.Memory = 12 << 30
	level.Store(4)
	big2 = l.start(t, l.p.Root, "big2", Options{})
	until(t, "the job to wait on critical pressure", pressed("system memory pressure critical (level 4), 8GiB asked, 0B of 12GiB reserved by running jobs"))
	level.Store(2)
	if got := <-big2; got.r.Status != Passed {
		t.Fatalf("after critical: %+v", got.r)
	}
	level.Store(0) // cannot be read: the budget alone decides
	if r, _, err := l.run(t, "big2", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("unknown pressure: %+v %v", r, err)
	}
	// Off unless asked for.
	l.p.Config.Jobs.Budget.PauseOnPressure = false
	level.Store(4)
	if r, _, err := l.run(t, "big2", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("pause off: %+v %v", r, err)
	}
}

// 시나리오: 대기 중 취소·시간 초과·출처 불일치 뒤 예약이 남지 않는다
func TestAnEndedWaitLeavesNoMemoryReserved(t *testing.T) {
	l := budgetLab(t, 12<<30, false)
	path, open := gate(t)
	l.task(t, "big", waitScript(path))
	l.task(t, "big2", "true")
	big := l.start(t, l.p.Root, "big", Options{})
	until(t, "the first to run", func() bool { return count(l, Running) == 1 })
	if r, _, _ := l.run(t, "big2", Options{WaitTimeout: 150 * time.Millisecond}); r.Status != WaitTimeout {
		t.Fatalf("wait timeout: %+v", r)
	}
	waiter := l.start(t, l.p.Root, "big2", Options{})
	var id string
	until(t, "big2 to wait", func() bool { v, ok := viewOf(t, l, "big2", Waiting); id = v.ID; return ok })
	Cancel(l.p, id, &strings.Builder{})
	if got := <-waiter; got.r.Status != Cancelled {
		t.Fatalf("cancel: %+v", got.r)
	}
	// Taken at the start, then let go: the code moved while it waited.
	mismatch := l.start(t, l.p.Root, "big2", Options{RequireSameSource: true})
	until(t, "big2 to wait again", func() bool { _, ok := viewOf(t, l, "big2", Waiting); return ok })
	os.WriteFile(filepath.Join(l.p.Root, "moved"), []byte("x"), 0o644)
	open()
	<-big
	if got := <-mismatch; got.r.Status != SourceMismatch {
		t.Fatalf("mismatch: %+v", got.r)
	}
	if n := memoryInUse(l.p, ""); n != 0 {
		t.Fatalf("memory still reserved: %d", n)
	}
	if entries, _ := os.ReadDir(filepath.Join(Dir(l.p), "running")); len(entries) != 0 {
		t.Fatalf("running marks left: %v", entries)
	}
}

// A running mark whose Orai is gone (a runner killed hard) reserves nothing.
func TestADeadRunnerReservesNoMemory(t *testing.T) {
	l := budgetLab(t, 12<<30, false)
	id := "2026-11-30T00-00-00.000Z_pid1_0badc0de"
	openLockDir(runningMark(l.p, id))
	os.WriteFile(runningMark(l.p, id), []byte("8589934592\n"), 0o600)
	if n := memoryInUse(l.p, ""); n != 0 {
		t.Fatalf("a dead runner's mark counted: %d", n)
	}
	alive, _ := openLock(aliveLock(l.p, id))
	defer alive.Close()
	tryLock(alive)
	if n := memoryInUse(l.p, ""); n != 8<<30 {
		t.Fatalf("a live runner's mark: %d", n)
	}
}

// 시나리오(#172): 첫 job의 실패 XML을 둘째 job이 덮어써도 첫 job에는 실패가 남는다
func TestCollectedFilesOutliveTheNextJob(t *testing.T) {
	l := newLab(t, true)
	lanes(l, &config.Jobs{Collect: []string{"build/test-results/**/*.xml"}, Summary: "digest"})
	os.WriteFile(filepath.Join(l.p.Root, ".gitignore"), []byte("/.orai/\n/build/\n/env.txt\n"), 0o644)
	git(t, l.p.Root, "commit", "-qam", "ignore build")
	stale := filepath.Join(l.p.Root, "build", "test-results", "old.xml")
	os.MkdirAll(filepath.Dir(stale), 0o755)
	os.WriteFile(stale, []byte("old"), 0o644)
	old := time.Now().Add(-time.Hour)
	os.Chtimes(stale, old, old)
	l.task(t, "test", "mkdir -p build/test-results/unit && echo \"$1\" > build/test-results/unit/TEST-a.xml\n[ \"$1\" = pass ]")
	l.task(t, "digest", "env | grep '^ORAI_JOB_' | sort > env.txt; cat \"$ORAI_JOB_FILES/build/test-results/unit/TEST-a.xml\"")
	first, _, _ := l.run(t, "test", Options{Args: []string{"fail"}})
	second, _, _ := l.run(t, "test", Options{Args: []string{"pass"}})
	if first.Status != Failed || second.Status != Passed {
		t.Fatalf("%s %s", first.Status, second.Status)
	}
	if strings.Join(first.Files, ",") != "build/test-results/unit/TEST-a.xml" {
		t.Fatalf("collected: %v (the stale file is not this job's)", first.Files)
	}
	data, _ := os.ReadFile(filepath.Join(first.FilesDir, "build", "test-results", "unit", "TEST-a.xml"))
	if strings.TrimSpace(string(data)) != "fail" {
		t.Fatalf("the first job's copy: %q", data)
	}
	if strings.Join(first.Summary, "") != "fail" || strings.Join(second.Summary, "") != "pass" {
		t.Fatalf("summaries: %v %v", first.Summary, second.Summary)
	}
	env, _ := os.ReadFile(filepath.Join(l.p.Root, "env.txt"))
	for _, key := range []string{"ORAI_JOB_FILES=" + second.FilesDir, "ORAI_JOB_RECORD=" + filepath.Join(recordDir(l.p, second.ID), "job.json"),
		"ORAI_JOB_CWD=" + l.p.Root, "ORAI_JOB_STARTED_AT=" + second.StartedAt} {
		if !strings.Contains(string(env), key+"\n") {
			t.Errorf("summary env lacks %s:\n%s", key, env)
		}
	}
}

func TestCollectLimits(t *testing.T) {
	l := newLab(t, true)
	lanes(l, &config.Jobs{Collect: []string{"out/*.txt"}})
	oldFiles := CollectMaxFiles
	CollectMaxFiles = 2
	t.Cleanup(func() { CollectMaxFiles = oldFiles })
	l.task(t, "test", "mkdir -p out; for i in 1 2 3; do echo $i > out/$i.txt; done")
	r, out, _ := l.run(t, "test", Options{})
	if len(r.Files) != 2 || !strings.Contains(r.CollectNote, "1 file(s) not copied") || !strings.Contains(out, "collect: ") {
		t.Fatalf("%+v %q", r, out)
	}
}

func TestGlobPattern(t *testing.T) {
	for pattern, cases := range map[string]map[string]bool{
		"build/test-results/**/*.xml": {"build/test-results/a.xml": true, "build/test-results/x/y/a.xml": true, "build/a.xml": false, "build/test-results/a.txt": false},
		"*.xml":                       {"a.xml": true, "d/a.xml": false},
		"**/TEST-?.xml":               {"TEST-a.xml": true, "a/b/TEST-b.xml": true, "a/TEST-ab.xml": false},
	} {
		re, err := globPattern(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for path, want := range cases {
			if re.MatchString(path) != want {
				t.Errorf("%s ~ %s: want %v", pattern, path, want)
			}
		}
	}
}

// 시나리오(#172): 자리 파일을 닫은 자식은 자리를 쥐지 않는다. 남은 것으로 기록·경고한다
func TestAChildThatClosedTheSlotIsLeftOverNotWaitedFor(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	defer open()
	started := filepath.Join(t.TempDir(), "child.started")
	// The child closes fd 3 (Python's close_fds=True) and starts a session of its own.
	l.task(t, "spawn", "(exec 3>&-; touch '"+started+"'; "+strings.TrimSuffix(waitScript(path), "\n")+") &\nwhile [ ! -e '"+started+"' ]; do sleep 0.02; done; sleep 0.1")
	l.task(t, "follow", "true")
	first, out, err := l.run(t, "spawn", Options{})
	if err != nil || first.Status != Passed || len(first.Leftover) == 0 || !strings.Contains(out, "warning: the task left") {
		t.Fatalf("spawn: %+v %v %q", first, err, out)
	}
	r, out, err := l.run(t, "follow", Options{WaitTimeout: 5 * time.Second})
	if err != nil || r.Status != Passed || strings.Contains(out, "waiting") {
		t.Fatalf("follow must start beside the child: %+v %v %q", r, err, out)
	}
}

// 시나리오(#172): 자식을 띄운 뒤 PGID를 기록하기 전에 Orai가 죽었다. 다음 job은 기다리고
// cancel은 자리를 쥔 프로세스를 lsof로 찾아 끝낸다
func TestADeadOraiWithoutAGroupIsFoundByItsSlot(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "next", "true")
	id := "2026-11-30T00-00-00.000Z_pid1_0badc0de"
	f, _ := openLock(runLock(l.p))
	tryLock(f)
	f.Truncate(0)
	f.WriteAt([]byte(id+"\n"), 0)
	task := exec.Command("sh", "-c", "trap '' TERM; sleep 30")
	task.ExtraFiles = []*os.File{f}
	task.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := task.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(-task.Process.Pid, syscall.SIGKILL); _, _ = task.Process.Wait() })
	f.Close()
	if err := write(l.p, &Record{Schema: 1, ID: id, Task: "ghost", Status: Running, Cwd: l.p.Root, Worktree: l.p.Root,
		DeadlineAt: stamp(time.Now().Add(time.Hour))}); err != nil {
		t.Fatal(err)
	}
	if r, _, _ := l.run(t, "next", Options{WaitTimeout: 300 * time.Millisecond}); r.Status != WaitTimeout || r.StartedAt != "" {
		t.Fatalf("next started beside the task: %+v", r)
	}
	v, err := Cancel(l.p, id, &strings.Builder{})
	if err != nil || v.LockHeld {
		t.Fatalf("cancel: %+v %v", v, err)
	}
	if r, _, err := l.run(t, "next", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("after cancel: %+v %v", r, err)
	}
}

// 시나리오(#172): 상태를 쓰다 깨진 기록은 빈 큐가 아니다
func TestADamagedRecordIsNotAnEmptyQueue(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "next", "true")
	id := "2026-11-30T00-00-00.000Z_pid1_0badc0de"
	os.MkdirAll(recordDir(l.p, id), 0o700)
	os.WriteFile(filepath.Join(recordDir(l.p, id), "job.json"), []byte("{\"id\": \"2026"), 0o600)
	views, err := List(l.p)
	if err != nil || len(views) != 1 || views[0].Status != Error || !strings.Contains(views[0].Error, "unreadable record") {
		t.Fatalf("list: %+v %v", views, err)
	}
	f, _ := openLock(runLock(l.p))
	defer f.Close()
	tryLock(f)
	f.WriteAt([]byte(id+"\n"), 0)
	if r, out, _ := l.run(t, "next", Options{}); r.Status != WaitTimeout || !strings.Contains(out, "(no record)") {
		t.Fatalf("a slot named by a damaged record: %+v %q", r, out)
	}
}

// Cancelling a running job that reserved memory spares its detached process and frees
// the reservation.
func TestCancelFreesMemoryAndSparesDetached(t *testing.T) {
	l := detachLab(t)
	lanes(l, &config.Jobs{Tasks: map[string]config.Task{"emu": {Memory: 1 << 30}}, Budget: config.Budget{Memory: 2 << 30}})
	path, open := gate(t)
	defer open()
	l.task(t, "emu", "env $DETACH sleep 30\n"+waitScript(path))
	job := l.start(t, l.p.Root, "emu", Options{})
	var id string
	until(t, "the job to run", func() bool {
		v, ok := viewOf(t, l, "emu", Running)
		id = v.ID
		return ok && memoryInUse(l.p, "") == 1<<30
	})
	until(t, "the detach", func() bool { return len(detachedOf(t, l, id)) == 1 })
	Cancel(l.p, id, &strings.Builder{})
	if got := <-job; got.r.Status != Cancelled {
		t.Fatalf("%+v", got.r)
	}
	if memoryInUse(l.p, "") != 0 {
		t.Fatal("memory still reserved")
	}
	if ds := detachedOf(t, l, id); ds[0].Alive == nil || !*ds[0].Alive {
		t.Fatalf("detached: %+v", ds)
	}
}

func TestPSILevels(t *testing.T) {
	for text, want := range map[string]int{
		"some avg10=0.00 avg60=0.00 avg300=0.00 total=0\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=0\n": 1,
		"some avg10=12.50 avg60=3.00 avg300=1.00 total=99\n":                                               2,
		"some avg10=55.00 avg60=3.00 avg300=1.00 total=99\n":                                               4,
	} {
		if got, ok := psiLevel(text); !ok || got != want {
			t.Errorf("%q: %d %v", text, got, ok)
		}
	}
	if _, ok := psiLevel("garbage"); ok {
		t.Error("garbage read as a level")
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[int64]string{8 << 30: "8GiB", 3 << 29: "1.5GiB", 512 << 20: "512MiB", 100: "100B"} {
		if got := Size(n); got != want {
			t.Errorf("%d: %s", n, got)
		}
	}
}

// Back to back: a job that writes nothing collects nothing, not the previous job's file.
func TestCollectTakesOnlyThisJobsFiles(t *testing.T) {
	l := newLab(t, true)
	lanes(l, &config.Jobs{Collect: []string{"out/**/*.xml", "out/top.xml"}})
	os.WriteFile(filepath.Join(l.p.Root, ".gitignore"), []byte("/.orai/\n/out/\n"), 0o644)
	git(t, l.p.Root, "commit", "-qam", "ignore out")
	l.task(t, "write", "mkdir -p out/a; echo x > out/a/r.xml; echo y > out/top.xml")
	l.task(t, "quiet", "true")
	a, _, _ := l.run(t, "write", Options{})
	b, _, _ := l.run(t, "quiet", Options{})
	if strings.Join(a.Files, ",") != "out/a/r.xml,out/top.xml" || len(b.Files) != 0 || b.FilesDir != "" {
		t.Fatalf("a %v, b %v %q", a.Files, b.Files, b.FilesDir)
	}
}

func TestLiteralRoot(t *testing.T) {
	for pattern, want := range map[string]string{"build/test-results/**/*.xml": "build/test-results", "*.xml": "", "a/b.xml": "a/b.xml", "a/[x]/c": "a"} {
		if got := literalRoot(pattern); got != filepath.FromSlash(want) {
			t.Errorf("%s: %q", pattern, got)
		}
	}
}

// 시나리오(#199): 수정 시각이 1초 단위인 파일 / 이어 달린 두 job
func TestCollectComparesWithTheFilesBeforeTheTask(t *testing.T) {
	l := newLab(t, true)
	lanes(l, &config.Jobs{Collect: []string{"out/*.xml"}})
	os.WriteFile(filepath.Join(l.p.Root, ".gitignore"), []byte("/.orai/\n/out/\n"), 0o644)
	git(t, l.p.Root, "commit", "-qam", "ignore out")
	os.Mkdir(filepath.Join(l.p.Root, "out"), 0o755)
	os.WriteFile(filepath.Join(l.p.Root, "out", "old.xml"), []byte("old"), 0o644)
	// touch -t gives whole seconds, here long before the job started.
	l.task(t, "write", "echo x > out/new.xml; touch -t 202001010000.00 out/new.xml")
	l.task(t, "rewrite", "echo longer > out/new.xml; touch -t 202001010000.00 out/new.xml")
	l.task(t, "quiet", "true")
	for _, c := range []struct{ task, want string }{{"write", "out/new.xml"}, {"quiet", ""}, {"rewrite", "out/new.xml"}, {"quiet", ""}} {
		r, out, err := l.run(t, c.task, Options{})
		if err != nil || strings.Join(r.Files, ",") != c.want {
			t.Fatalf("%s collected %v, want %q (%v %s)", c.task, r.Files, c.want, err, out)
		}
	}
}

// 시나리오(#199): ps 실패 / lsof 실패
func TestAFailedPsOrLsofIsNotNothing(t *testing.T) {
	l := newLab(t, true)
	l.task(t, "slow", "sleep 0.3")
	l.task(t, "stuck", "sleep 30")
	oldPs, oldLsof := processes, lsofHolders
	t.Cleanup(func() { processes, lsofHolders = oldPs, oldLsof })
	processes = func() (map[int][2]int, error) { return nil, errors.New("ps: not permitted") }
	r, out, err := l.run(t, "slow", Options{})
	if err != nil || r.Status != Passed || !strings.Contains(r.ProcessNote, "ps: not permitted") || !strings.Contains(out, "warning: cannot tell what the task left running") {
		t.Fatalf("%+v %v %q", r, err, out)
	}
	if r, out, err = l.run(t, "stuck", Options{Timeout: 100 * time.Millisecond}); err != nil || r.Status != Timeout ||
		!strings.Contains(out, "cannot tell whether everything the task started was stopped") {
		t.Fatalf("%+v %v %q", r, err, out)
	}
	lsofHolders = func(string) ([]int, error) { return nil, errors.New("lsof: not found") }
	if text := SlotAdvice(l.p, runLock(l.p), ""); !strings.Contains(text, "cannot name (lsof: not found") {
		t.Fatal(text)
	}
	processes, lsofHolders = oldPs, oldLsof
	if r, _, _ = l.run(t, "slow", Options{}); r.ProcessNote != "" {
		t.Fatalf("a working ps leaves no note: %q", r.ProcessNote)
	}
	// Nothing found is not a failure.
	idle := filepath.Join(t.TempDir(), "idle")
	os.WriteFile(idle, nil, 0o600)
	if pids, err := lsofHolders(idle); err != nil || len(pids) != 0 {
		t.Fatal(pids, err)
	}
	gone := exec.Command("true")
	gone.Run()
	if names, err := commands([]int{gone.Process.Pid}); err != nil || len(names) != 0 {
		t.Fatal(names, err)
	}
}
