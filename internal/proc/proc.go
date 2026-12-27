// Package proc runs an external command within a time limit.
package proc

import (
	"context"
	"errors"
	"os/exec"
	"time"
)

// ErrTimeout is Run's error when the limit ended the command.
var ErrTimeout = errors.New("timed out")

// WaitDelay is how long Run waits for the output pipes once the command itself is gone:
// a child it started may hold them open far longer than the limit.
const WaitDelay = time.Second

// Run runs argv, set up by prepare, and ends it at limit. It returns within limit + WaitDelay. A command that
// succeeded while a child of its still holds the output is a success with the output so
// far.
func Run(limit time.Duration, prepare func(*exec.Cmd), argv ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.WaitDelay = WaitDelay
	prepare(cmd)
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	if err != nil && ctx.Err() != nil {
		return ErrTimeout
	}
	return err
}
