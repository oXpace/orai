package job

import (
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
)

func running(t *testing.T, l lab) string {
	t.Helper()
	var id string
	until(t, "the job to run", func() bool {
		views, _ := List(l.p)
		for _, v := range views {
			if v.Status == Running {
				id = v.ID
			}
		}
		return id != ""
	})
	return id
}

func TestWaitReturnsWhenTheJobEnds(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	l.task(t, "hold", waitScript(path)+"exit 3\n")
	done := l.start(t, l.p.Root, "hold", Options{})
	id := running(t, l)
	if v, ended, err := Wait(l.p, id, 50*time.Millisecond); err != nil || ended || v.Status != Running {
		t.Fatalf("the limit: ended %v, %s %v", ended, v.Status, err)
	}
	open()
	v, ended, err := Wait(l.p, id, 10*time.Second)
	if err != nil || !ended || v.Status != Failed || v.TaskExitCode == nil || *v.TaskExitCode != 3 {
		t.Fatalf("ended %v, %+v %v", ended, v.Record, err)
	}
	<-done
}

func TestWaitCoversTheSlotQueue(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	l.task(t, "hold", waitScript(path))
	l.task(t, "check", "true")
	holder := l.start(t, l.p.Root, "hold", Options{})
	running(t, l)
	waiter := l.start(t, l.p.Root, "check", Options{})
	var id string
	until(t, "the second job to say why it waits", func() bool {
		v, ok := viewOf(t, l, "check", Waiting)
		id = v.ID
		return ok && v.WaitingOn != nil
	})
	if v, ended, err := Wait(l.p, id, 50*time.Millisecond); err != nil || ended || v.WaitingReason != WaitLane {
		t.Fatalf("ended %v, %+v %v", ended, v.Record, err)
	}
	open()
	if v, ended, err := Wait(l.p, id, 10*time.Second); err != nil || !ended || v.Status != Passed {
		t.Fatalf("ended %v, %+v %v", ended, v.Record, err)
	}
	<-holder
	<-waiter
}

// The result is recorded before the summary task runs: a wait returns with the summary.
func TestWaitIncludesTheSummary(t *testing.T) {
	l := newLab(t, true)
	path, open := gate(t)
	l.task(t, "test", "true")
	l.task(t, "sum", waitScript(path)+"echo 3 passed\n")
	lanes(l, &config.Jobs{Summary: "sum"})
	done := l.start(t, l.p.Root, "test", Options{})
	var id string
	until(t, "the result", func() bool {
		v, ok := viewOf(t, l, "test", Passed)
		id = v.ID
		return ok
	})
	go func() { time.Sleep(50 * time.Millisecond); open() }()
	if v, ended, err := Wait(l.p, id, 10*time.Second); err != nil || !ended || len(v.Summary) != 1 {
		t.Fatalf("ended %v, %+v %v", ended, v.Record, err)
	}
	<-done
}
