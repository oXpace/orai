package job

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/project"
)

// TestMain lets a task run this test binary as `orai job detach`: the detach then
// happens in a process of its own that inherited the slot, as it does for real.
func TestMain(m *testing.M) {
	if os.Getenv("ORAI_TEST_DETACH") == "1" {
		args, log := os.Args[1:], ""
		if len(args) > 1 && args[0] == "--log" {
			log, args = args[1], args[2:]
		}
		d, err := Detach(args, log)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			var usage *UsageError
			if errors.As(err, &usage) {
				os.Exit(2)
			}
			os.Exit(1)
		}
		fmt.Printf("detached pid %d\n", d.PID)
		os.Exit(0)
	}
	if root := os.Getenv("ORAI_TEST_RUN"); root != "" {
		// A waiting `orai job run` in a process (and process group) of its own.
		Poll, MiseCommand = 20*time.Millisecond, os.Getenv("ORAI_TEST_MISE")
		p, err := project.Load(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := Run(p, root, Options{Task: os.Args[1]}, os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(r.Status)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// detachLab is a lab whose tasks can say `$DETACH COMMAND`; detached processes are
// killed when the test ends.
func detachLab(t *testing.T) lab {
	t.Helper()
	l := newLab(t, true)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DETACH", "ORAI_TEST_DETACH=1 "+self)
	t.Cleanup(func() {
		views, _ := List(l.p)
		for _, v := range views {
			for _, d := range v.Detached {
				_ = syscall.Kill(d.PID, syscall.SIGKILL)
			}
		}
	})
	return l
}

func detachedOf(t *testing.T, l lab, id string) []Detached {
	t.Helper()
	v, err := Show(l.p, id)
	if err != nil {
		t.Fatal(err)
	}
	return v.Detached
}

func pidIn(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

func TestDetachedChildLetsTheNextJobIn(t *testing.T) {
	for name, script := range map[string]string{
		"passed": "env $DETACH sleep 30",
		// the slot is found by file, not by number
		"moved fd": "exec 7<&3 3<&-\nenv $DETACH sleep 30",
		"failed":   "env $DETACH sleep 30\nexit 1",
	} {
		t.Run(name, func(t *testing.T) {
			l := detachLab(t)
			l.task(t, "emu", script)
			l.task(t, "next", "true")
			first, out, err := l.run(t, "emu", Options{})
			if err != nil || !strings.Contains(out, "detached pid") {
				t.Fatalf("%+v %v %q", first, err, out)
			}
			// Held by the 30s sleep, the slot would end the wait after StaleGrace.
			r, out, err := l.run(t, "next", Options{WaitTimeout: 5 * time.Second})
			if err != nil || r.Status != Passed || strings.Contains(out, "waiting") {
				t.Fatalf("the next job must enter at once: %+v %v %q", r, err, out)
			}
			ds := detachedOf(t, l, first.ID)
			if len(ds) != 1 || ds[0].Alive == nil || !*ds[0].Alive || ds[0].Argv[0] != "sleep" {
				t.Fatalf("show must list the detached process alive: %+v", ds)
			}
			if _, err := os.Stat(ds[0].Log); err != nil {
				t.Fatalf("detached log: %v", err)
			}
		})
	}
}

func TestPlainChildKeepsTheSlotAndIsNamed(t *testing.T) {
	l := detachLab(t)
	l.task(t, "spawn", "sleep 30 &\nexit 1")
	l.task(t, "next", "true")
	first, _, err := l.run(t, "spawn", Options{})
	if err != nil || first.Status != Failed {
		t.Fatalf("%+v %v", first, err)
	}
	r, out, err := l.run(t, "next", Options{})
	if err != nil || r.Status != WaitTimeout {
		t.Fatalf("a plain child must keep the slot: %+v %v", r, err)
	}
	for _, want := range []string{"held by pid", "(sleep)", "orai job detach", "orai job cancel " + first.ID} {
		if !strings.Contains(out, want) {
			t.Fatalf("the wait must say %q: %q", want, out)
		}
	}
	if strings.Count(out, "held by") != 2 {
		t.Fatalf("named once when waiting starts and once when it ends: %q", out)
	}
	var cancelOut bytes.Buffer
	if _, err := Cancel(l.p, first.ID, &cancelOut); err != nil {
		t.Fatal(err)
	}
	until(t, "the slot to be free", func() bool { v, _ := Show(l.p, first.ID); return !v.LockHeld })
}

func TestCancelAndLimitLeaveWhatWasDetached(t *testing.T) {
	for _, how := range []string{"cancel", "timeout"} {
		t.Run(how, func(t *testing.T) {
			l := detachLab(t)
			plain := filepath.Join(t.TempDir(), "plain")
			l.task(t, "run", "env $DETACH sleep 30\nsleep 30 & echo $! > "+plain+"\nsleep 30")
			opt := Options{}
			if how == "timeout" {
				opt.Timeout = time.Second
			}
			done := l.start(t, l.p.Root, "run", opt)
			until(t, "the plain child", func() bool { _, err := os.Stat(plain); return err == nil })
			views, _ := List(l.p)
			id := views[len(views)-1].ID
			if how == "cancel" {
				if _, err := Cancel(l.p, id, &bytes.Buffer{}); err != nil {
					t.Fatal(err)
				}
			}
			got := <-done
			want := map[string]string{"cancel": Cancelled, "timeout": Timeout}[how]
			if got.r.Status != want {
				t.Fatalf("got %+v", got.r)
			}
			pid := pidIn(t, plain)
			until(t, "the plain child to end", func() bool { return !alive(pid) })
			ds := detachedOf(t, l, id)
			if len(ds) != 1 || !*ds[0].Alive {
				t.Fatalf("the detached process must outlive %s: %+v", how, ds)
			}
		})
	}
}

func TestDetachOnlyInsideAJob(t *testing.T) {
	l := detachLab(t)
	var usage *UsageError
	if _, err := Detach([]string{"true"}, ""); !errors.As(err, &usage) {
		t.Fatalf("outside a job: %v", err)
	}
	// A job's summary task has the job but no slot: it detaches without closing any.
	l.task(t, "next", "true")
	r, _, err := l.run(t, "next", Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvJob, l.p.Root)
	t.Setenv(EnvJobID, r.ID)
	d, err := Detach([]string{"sh", "-c", "echo \"[$ORAI_JOB$ORAI_JOB_ID]\""}, "")
	if err != nil {
		t.Fatal(err)
	}
	var data []byte
	until(t, "the detached command's output", func() bool { data, _ = os.ReadFile(d.Log); return len(data) > 0 })
	if strings.TrimSpace(string(data)) != "[]" {
		t.Fatalf("the detached process must not carry the job's environment: %q", data)
	}
	if ds := detachedOf(t, l, r.ID); len(ds) != 1 || ds[0].PID != d.PID {
		t.Fatalf("not recorded: %+v", ds)
	}
}
