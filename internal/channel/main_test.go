package channel

import (
	"os"
	"testing"

	"github.com/oXpace/orai/internal/desktop"
)

// TestMain keeps every test off the real desktop: FromEnv gets no notifier.
func TestMain(m *testing.M) {
	desktop.Notifier = func() func(title, body string) error { return nil }
	os.Exit(m.Run())
}
