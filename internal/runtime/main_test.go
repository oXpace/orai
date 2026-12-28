package runtime

import (
	"errors"
	"os"
	"testing"

	"github.com/oXpace/orai/internal/desktop"
)

// TestMain keeps every test away from the real Codex app-server and the person's
// ~/.codex: a test that wants an answer sets CodexHookTrust itself.
func TestMain(m *testing.M) {
	desktop.Notifier = func() func(title, body string) error { return nil }
	CodexHookTrust = func(string) (HookTrust, error) { return HookTrust{}, errors.New("not probed in tests") }
	os.Exit(m.Run())
}
