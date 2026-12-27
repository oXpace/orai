package proc

import (
	"bytes"
	"errors"
	"os/exec"
	"testing"
	"time"
)

func run(limit time.Duration, script string) (string, time.Duration, error) {
	var out bytes.Buffer
	begin := time.Now()
	err := Run(limit, func(c *exec.Cmd) { c.Stdout, c.Stderr = &out, &out }, "sh", "-c", script)
	return out.String(), time.Since(begin), err
}

func TestRun(t *testing.T) {
	if out, _, err := run(10*time.Second, "echo hi"); out != "hi\n" || err != nil {
		t.Fatalf("%q %v", out, err)
	}
	var exit *exec.ExitError
	if _, _, err := run(10*time.Second, "exit 3"); !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatal(err)
	}
	if err := Run(time.Second, func(*exec.Cmd) {}, "/no/such/command"); err == nil || errors.Is(err, ErrTimeout) {
		t.Fatal(err)
	}
	// The limit passes before the command can start (#196: a nil Process was killed).
	if _, _, err := run(0, "sleep 5"); err == nil {
		t.Fatal("a limit of zero must fail")
	}
}

// A child that keeps the output pipe open must not stretch the limit.
func TestRunReturnsWhileAChildHoldsTheOutput(t *testing.T) {
	out, took, err := run(300*time.Millisecond, "echo first; sleep 8")
	if !errors.Is(err, ErrTimeout) || out != "first\n" || took > 5*time.Second {
		t.Fatalf("%q %v after %s", out, err, took)
	}
	out, took, err = run(20*time.Second, "sleep 8 & echo done")
	if err != nil || out != "done\n" || took > 5*time.Second {
		t.Fatalf("%q %v after %s", out, err, took)
	}
}
