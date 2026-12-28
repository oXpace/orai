package cli

import (
	"errors"
	"os"
	"testing"

	"github.com/oXpace/orai/internal/desktop"

	"github.com/oXpace/orai/internal/runtime"
)

// TestMain keeps every test away from the real Codex app-server and the person's
// ~/.codex.
func TestMain(m *testing.M) {
	desktop.Notifier = func() func(title, body string) error { return nil }
	runtime.CodexHookTrust = func(string) (runtime.HookTrust, error) { return runtime.HookTrust{}, errors.New("not probed in tests") }
	os.Exit(m.Run())
}
