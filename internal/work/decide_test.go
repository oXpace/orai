package work

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
)

// askDecision is a mailbox where engineer asked manager for a decision, and the lock path.
func askDecision(t *testing.T) (mail.Root, string, string) {
	t.Helper()
	root := newRoot(t)
	sent, err := root.Send("engineer", []string{"manager"}, "어느 DB?", mail.SendOptions{Kind: "decision", Thread: "decision/db"})
	if err != nil {
		t.Fatal(err)
	}
	return root, sent.ID, filepath.Join(t.TempDir(), "open-requests", "manager.reply.lock")
}

// Contract tests for fix-setup-and-message-guidance (#236).
func TestOnlyOneOfTheDecisionsSentAtOnceIsDelivered(t *testing.T) {
	root, id, lock := askDecision(t)
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() { _, errs[i] = Reply(root, "manager", id, "답", "", lock) })
	}
	wg.Wait()
	sent := 0
	for _, err := range errs {
		var answered *AnsweredError
		switch {
		case err == nil:
			sent++
		case !errors.As(err, &answered) || answered.Request != id:
			t.Fatal(err)
		}
	}
	if received, _, _ := root.Mailbox("engineer"); sent != 1 || len(received) != 1 {
		t.Fatalf("sent %d, engineer holds %d", sent, len(received))
	}
}

func TestWhatCannotBeReadOrLockedDoesNotStopADecision(t *testing.T) {
	t.Run("앞선 답을 읽지 못한다", func(t *testing.T) {
		root, id, lock := askDecision(t)
		first, err := Reply(root, "manager", id, "1번", "", lock)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(string(root), "agents", "manager", "outbox", "sent", first.ID+".md")
		if err := os.WriteFile(path, []byte("broken"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Reply(root, "manager", id, "2번", "", lock); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("잠금을 만들지 못한다", func(t *testing.T) {
		root, id, _ := askDecision(t)
		file := filepath.Join(t.TempDir(), "file")
		os.WriteFile(file, nil, 0o600)
		if _, err := Reply(root, "manager", id, "1번", "", filepath.Join(file, "lock")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("잠금이 풀리지 않는다", func(t *testing.T) {
		root, id, lock := askDecision(t)
		old := replyLockWait
		replyLockWait = 50 * time.Millisecond
		t.Cleanup(func() { replyLockWait = old })
		os.MkdirAll(filepath.Dir(lock), 0o700)
		held, err := os.Create(lock)
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		if err := syscall.Flock(int(held.Fd()), syscall.LOCK_EX); err != nil {
			t.Fatal(err)
		}
		if _, err := Reply(root, "manager", id, "1번", "", lock); err != nil {
			t.Fatal(err)
		}
	})
}
