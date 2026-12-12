package runtime

import (
	"errors"
	"os"
	"testing"
)

// TestMain keeps every test away from the real Codex app-server and the person's
// ~/.codex: a test that wants an answer sets CodexHookTrust itself.
func TestMain(m *testing.M) {
	CodexHookTrust = func(string) (string, error) { return "", errors.New("not probed in tests") }
	os.Exit(m.Run())
}
