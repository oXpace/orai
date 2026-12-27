package job

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
)

// mobile is #171's example: each task in a lane of its own, so only resources bind them.
func mobile(l lab, yield time.Duration) {
	lanes(l, &config.Jobs{
		Lanes: map[string]config.Lane{"jvm": {Slots: 1, Tasks: []string{"jvm", "jvm2"}}, "ui": {Slots: 1, Tasks: []string{"ui"}},
			"install": {Slots: 1, Tasks: []string{"install"}}},
		Resources: map[string]config.Resource{"gradle": {Slots: 1}, "device": {Slots: 1, Values: []string{"emulator-5554"}}},
		Tasks: map[string]config.Task{"jvm": {Requires: []string{"gradle"}}, "jvm2": {Requires: []string{"gradle"}},
			"ui": {Requires: []string{"gradle", "device"}}, "install": {Requires: []string{"device"}}},
		YieldAfter: yield,
	})
}

func viewOf(t *testing.T, l lab, task, status string) (View, bool) {
	t.Helper()
	views, _ := List(l.p)
	for _, v := range views {
		if v.Task == task && v.Status == status {
			return v, true
		}
	}
	return View{}, false
}

func marked(path string) bool { _, err := os.Stat(path); return err == nil }

// 시나리오: 자원을 모두 잡아야 시작한다 / 대기 중에는 자원을 쥐지 않는다 / 대기 사유
func TestATaskStartsOnlyWithEveryResource(t *testing.T) {
	l := newLab(t, true)
	mobile(l, time.Hour)
	gradle, freeGradle := gate(t)
	dir := t.TempDir()
	uiRan := filepath.Join(dir, "ui")
	l.task(t, "jvm", waitScript(gradle))
	l.task(t, "ui", "echo \"$ORAI_RESOURCE_DEVICE\" > '"+uiRan+"'")
	l.task(t, "install", "echo \"$ORAI_RESOURCE_DEVICE $ORAI_JOB_SLOT\" > '"+filepath.Join(dir, "install")+"'")
	jvm := l.start(t, l.p.Root, "jvm", Options{})
	until(t, "the JVM test to run", func() bool { _, ok := viewOf(t, l, "jvm", Running); return ok })
	ui := l.start(t, l.p.Root, "ui", Options{})
	var waiting View
	until(t, "the UI test to wait on gradle", func() bool {
		v, ok := viewOf(t, l, "ui", Waiting)
		waiting = v
		return ok && v.WaitingReason == WaitResource && v.WaitingOn != nil && v.WaitingOn.PID > 0
	})
	running, _ := viewOf(t, l, "jvm", Running)
	if on := waiting.WaitingOn; on == nil || on.Resource != "gradle" || on.Job != running.ID || on.PID == 0 {
		t.Fatalf("waiting on: %+v", waiting.WaitingOn)
	}
	// The device is free, so installing goes on while the UI test waits.
	r, _, err := l.run(t, "install", Options{WaitTimeout: 5 * time.Second})
	if err != nil || r.Status != Passed || len(r.Resources) != 1 || r.Resources[0].Value != "emulator-5554" {
		t.Fatalf("install: %+v %v", r, err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "install"))
	if !strings.HasPrefix(string(got), "emulator-5554 ") || !strings.Contains(string(got), filepath.Join("resources", "device-1.lock")) {
		t.Fatalf("install env: %q", got)
	}
	if marked(uiRan) {
		t.Fatal("the UI test ran without gradle")
	}
	freeGradle()
	if got := <-jvm; got.r.Status != Passed {
		t.Fatalf("jvm: %+v", got)
	}
	done := <-ui
	if done.err != nil || done.r.Status != Passed || done.r.WaitingReason != "" || done.r.WaitingOn != nil ||
		len(done.r.Resources) != 2 || done.r.Resources[0].Name != "device" || done.r.Resources[1].Name != "gradle" {
		t.Fatalf("ui: %+v", done.r)
	}
	if !strings.Contains(done.out, "waiting: resource gradle: job "+running.ID) {
		t.Fatalf("ui output: %q", done.out)
	}
	if data, _ := os.ReadFile(uiRan); strings.TrimSpace(string(data)) != "emulator-5554" {
		t.Fatalf("ui env: %q", data)
	}
	if entries, _ := os.ReadDir(filepath.Join(Dir(l.p), "waiting")); len(entries) != 0 {
		t.Fatalf("waiting marks left: %v", entries)
	}
}

// 시나리오: 오래 기다린 job에게 양보한다
func TestYoungerJobsYieldToALongWait(t *testing.T) {
	l := newLab(t, true)
	mobile(l, 100*time.Millisecond)
	gradle, freeGradle := gate(t)
	device, freeDevice := gate(t)
	dir := t.TempDir()
	l.task(t, "jvm", waitScript(gradle))
	l.task(t, "install", waitScript(device))
	l.task(t, "ui", "date +%s%N > '"+filepath.Join(dir, "ui")+"'")
	l.task(t, "jvm2", "date +%s%N > '"+filepath.Join(dir, "jvm2")+"'")
	jvm := l.start(t, l.p.Root, "jvm", Options{})
	install := l.start(t, l.p.Root, "install", Options{})
	until(t, "gradle and the device in use", func() bool { return count(l, Running) == 2 })
	ui := l.start(t, l.p.Root, "ui", Options{})
	until(t, "the UI test to wait", func() bool { return count(l, Waiting) == 1 })
	time.Sleep(150 * time.Millisecond) // past yield_after
	jvm2 := l.start(t, l.p.Root, "jvm2", Options{})
	freeGradle()
	<-jvm
	// gradle is free, but the UI test has waited longer and requires it: jvm2 yields.
	deadline := time.Now().Add(10 * time.Second)
	for {
		v, ok := viewOf(t, l, "jvm2", Waiting)
		if ok && v.WaitingReason == WaitYield && v.WaitingOn.Resource == "gradle" {
			break
		}
		if time.Now().After(deadline) {
			u, _ := viewOf(t, l, "ui", Waiting)
			t.Fatalf("jvm2 did not yield: %+v %+v / ui %s %+v", v.WaitingReason, v.WaitingOn, u.WaitingReason, u.WaitingOn)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if marked(filepath.Join(dir, "jvm2")) {
		t.Fatal("jvm2 took gradle from the older waiter")
	}
	freeDevice()
	<-install
	if got := <-ui; got.r.Status != Passed {
		t.Fatalf("ui: %+v", got)
	}
	if got := <-jvm2; got.r.Status != Passed || !strings.Contains(got.out, "kept for job") {
		t.Fatalf("jvm2: %+v %q", got.r, got.out)
	}
}

// A job that requires none of the reserved resources, a dead waiter and a young one are
// not yielded to.
func TestYieldIsOnlyForOlderLiveWaitersOfTheSameResource(t *testing.T) {
	l := newLab(t, true)
	mobile(l, 100*time.Millisecond)
	old := time.Now().Add(-time.Hour)
	dead := &Record{Schema: 1, ID: "2026-11-30T00-00-00.000Z_pid1_0badc0de", Task: "ui", Status: Waiting, WaitingReason: WaitResource,
		CreatedAt: stamp(old), Requires: []string{"device", "gradle"}}
	if err := write(l.p, dead); err != nil {
		t.Fatal(err)
	}
	openLockDir(waitingMark(l.p, dead.ID))
	os.WriteFile(waitingMark(l.p, dead.ID), nil, 0o600)
	me := &Record{ID: "2026-12-17T00-00-00.000Z_pid2_0badc0de", CreatedAt: stamp(time.Now()), Requires: []string{"gradle"}}
	if name, _ := reserved(l.p, me); name != "" {
		t.Fatalf("yielded to a dead waiter: %s", name)
	}
	// Alive (its lock held here) and old: reserved. Younger than me: not.
	alive, _ := openLock(aliveLock(l.p, dead.ID))
	defer alive.Close()
	tryLock(alive)
	if name, id := reserved(l.p, me); name != "gradle" || id != dead.ID {
		t.Fatalf("reserved: %s %s", name, id)
	}
	if name, _ := reserved(l.p, &Record{ID: "x", CreatedAt: stamp(old.Add(-time.Minute)), Requires: []string{"gradle"}}); name != "" {
		t.Fatal("an older job yielded to a younger one")
	}
	if name, _ := reserved(l.p, &Record{ID: "y", CreatedAt: stamp(time.Now()), Requires: []string{"other"}}); name != "" {
		t.Fatal("a job requiring other resources yielded")
	}
}

// 시나리오: 대기를 끝내면 자원이 남지 않는다 (취소, 대기 제한, 획득 직후의 재확인)
func TestAnEndedWaitLeavesNoResourceTaken(t *testing.T) {
	l := newLab(t, true)
	mobile(l, time.Hour)
	gradle, freeGradle := gate(t)
	defer freeGradle()
	l.task(t, "jvm", waitScript(gradle))
	l.task(t, "ui", "true")
	l.task(t, "install", "true")
	jvm := l.start(t, l.p.Root, "jvm", Options{})
	until(t, "gradle in use", func() bool { return count(l, Running) == 1 })
	r, _, err := l.run(t, "ui", Options{WaitTimeout: 200 * time.Millisecond})
	if err != nil || r.Status != WaitTimeout || len(r.Resources) != 0 {
		t.Fatalf("ui: %+v %v", r, err)
	}
	ui := l.start(t, l.p.Root, "ui", Options{})
	var id string
	until(t, "the UI test to wait", func() bool { v, ok := viewOf(t, l, "ui", Waiting); id = v.ID; return ok })
	if _, err := Cancel(l.p, id, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if got := <-ui; got.r.Status != Cancelled {
		t.Fatalf("cancelled ui: %+v", got.r)
	}
	// The device was never kept: installing starts at once.
	if r, out, err := l.run(t, "install", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed || strings.Contains(out, "waiting") {
		t.Fatalf("install: %+v %v %q", r, err, out)
	}
	freeGradle()
	<-jvm
	// Free slots, but the wait limit has passed by the time they are taken: the task
	// does not start and nothing stays taken.
	r, _, err = l.run(t, "ui", Options{WaitTimeout: time.Nanosecond})
	if err != nil || r.Status != WaitTimeout || r.StartedAt != "" {
		t.Fatalf("checked after taking: %+v %v", r, err)
	}
	if r, _, err := l.run(t, "ui", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("ui after: %+v %v", r, err)
	}
}

// 시나리오: 남은 자식이 자원을 쥐는 동안 그 자원은 다시 배정되지 않는다 / detach는 놓는다
func TestWhatATaskLeavesKeepsItsResources(t *testing.T) {
	l := detachLab(t)
	mobile(l, time.Hour)
	l.task(t, "install", "sleep 30 &\nenv $DETACH sleep 30")
	l.task(t, "ui", "true")
	first, _, err := l.run(t, "install", Options{})
	if err != nil || first.Status != Passed {
		t.Fatalf("%+v %v", first, err)
	}
	// The plain child keeps the device; the detached one does not.
	r, out, err := l.run(t, "ui", Options{})
	if err != nil || r.Status != WaitTimeout || !strings.Contains(out, "resource device") || !strings.Contains(out, "held by pid") {
		t.Fatalf("ui: %+v %v %q", r, err, out)
	}
	if v, _ := Show(l.p, first.ID); !v.LockHeld {
		t.Fatalf("show must say the device is still held: %+v", v)
	}
	if _, err := Cancel(l.p, first.ID, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if r, _, err := l.run(t, "ui", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed {
		t.Fatalf("after cancel: %+v %v", r, err)
	}
	if ds := detachedOf(t, l, first.ID); len(ds) != 1 || ds[0].Alive == nil || !*ds[0].Alive {
		t.Fatalf("cancel must spare the detached process: %+v", ds)
	}
}

// The wait does not count against the run limit.
func TestWaitingDoesNotEatTheRunLimit(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	l.task(t, "hold", waitScript(path))
	l.task(t, "quick", "sleep 0.1")
	holder := l.start(t, l.p.Root, "hold", Options{})
	until(t, "the holder to run", func() bool { return count(l, Running) == 1 })
	waiter := l.start(t, l.p.Root, "quick", Options{Timeout: 2 * time.Second})
	until(t, "the waiter to wait", func() bool { return count(l, Waiting) == 1 })
	time.Sleep(2500 * time.Millisecond)
	open()
	<-holder
	if got := <-waiter; got.r.Status != Passed {
		t.Fatalf("waiter: %+v", got.r)
	}
}

// A job waiting on something other than a resource (its lane, the budget, memory
// pressure) keeps nothing from younger jobs: the resource would sit idle.
func TestNoYieldToAJobNotWaitingOnAResource(t *testing.T) {
	l := newLab(t, true)
	lanes(l, &config.Jobs{
		Lanes: map[string]config.Lane{"dev": {Slots: 1, Tasks: []string{"ui", "install"}}, "jvm": {Slots: 1, Tasks: []string{"jvm"}},
			"heavy": {Slots: 1, Tasks: []string{"heavy"}}},
		Resources: map[string]config.Resource{"gradle": {Slots: 1}},
		Tasks: map[string]config.Task{"ui": {Requires: []string{"gradle"}}, "jvm": {Requires: []string{"gradle"}},
			"heavy": {Requires: []string{"gradle"}, Memory: 1 << 30}},
		YieldAfter: 50 * time.Millisecond,
		Budget:     config.Budget{PauseOnPressure: true},
	})
	var level atomic.Int32
	level.Store(4) // critical: heavy waits though no other job reserves memory
	fakePressure(t, &level)
	path, open := gate(t)
	l.task(t, "install", waitScript(path))
	l.task(t, "ui", "true")
	l.task(t, "jvm", "true")
	l.task(t, "heavy", "true")
	install := l.start(t, l.p.Root, "install", Options{})
	until(t, "install to hold the lane", func() bool { return count(l, Running) == 1 })
	ui := l.start(t, l.p.Root, "ui", Options{})       // waits on its lane
	heavy := l.start(t, l.p.Root, "heavy", Options{}) // waits on memory pressure
	until(t, "both to wait", func() bool {
		u, uok := viewOf(t, l, "ui", Waiting)
		h, hok := viewOf(t, l, "heavy", Waiting)
		return uok && hok && u.WaitingReason == WaitLane && h.WaitingReason == WaitPressure
	})
	time.Sleep(100 * time.Millisecond) // past yield_after
	if r, out, err := l.run(t, "jvm", Options{WaitTimeout: 5 * time.Second}); err != nil || r.Status != Passed || strings.Contains(out, "kept for job") {
		t.Fatalf("jvm must not yield gradle to jobs that wait on other things: %+v %v %q", r, err, out)
	}
	level.Store(1)
	open()
	for _, ch := range []chan result{install, ui, heavy} {
		if got := <-ch; got.r.Status != Passed {
			t.Fatalf("%+v", got.r)
		}
	}
}
