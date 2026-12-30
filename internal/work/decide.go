package work

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/mail"
)

// AnsweredError is a second answer to a request for a decision that me already decided;
// it was not sent.
type AnsweredError struct {
	Request string // full ID of the request
	Answer  string // full ID of me's earlier answer
}

func (e *AnsweredError) Error() string {
	return fmt.Sprintf("decision request %s was already answered (%s); nothing was sent", mail.ShortID(e.Request), mail.ShortID(e.Answer))
}

// replyLockWait is how long an answer waits for another one of the same mailbox to be
// sent. Tests replace it.
var replyLockWait = 5 * time.Second

// Reply is mail's Reply, except that a second answer to a request for a decision is
// refused before it is sent: the requester would hold two decisions. Only me's own
// answers naming exactly that request count, by the rule that closes it in Open, and only
// an answer that would close it again is refused. What cannot be read or locked never
// stops an answer (a broad check refused valid ones: AMQ #3061, reverted by #3068).
// lockPath orders answers sent at the same time.
func Reply(root mail.Root, me, id, body, kind, lockPath string) (mail.SendResult, error) {
	if kind == "" || kind == "decision" || kind == "answer" {
		msg, err := root.Original(me, id)
		if h := msg.Header; err == nil && h.Kind == "decision" && IsRequest(h) && h.From != me {
			defer replyLock(lockPath)()
			if answer := decided(root, me, msg); answer != "" {
				return mail.SendResult{}, &AnsweredError{Request: h.ID, Answer: answer}
			}
		}
	}
	return root.Reply(me, id, body, kind)
}

// decided is the latest of me's answers that closed request, "" without one or when the
// mailbox cannot be read.
func decided(root mail.Root, me string, request mail.Message) string {
	_, sent, err := root.Mailbox(me)
	if err != nil {
		return ""
	}
	latest := ""
	for _, a := range sent {
		if a.Header.From != me || !contains(a.Header.Refs, request.Header.ID) || !contains(a.Header.To, request.Header.From) {
			continue
		}
		if _, closed, _ := requestStatus(request, []mail.Message{a}); closed && a.Header.ID > latest {
			latest = a.Header.ID // IDs start with the UTC time
		}
	}
	return latest
}

// replyLock takes the lock at path, waiting up to replyLockWait, and returns what
// releases it. Without the lock the answer goes on, only unordered.
func replyLock(path string) func() {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return func() {}
	}
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return func() {}
	}
	for deadline := time.Now().Add(replyLockWait); ; time.Sleep(20 * time.Millisecond) {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil || time.Now().After(deadline) {
			return func() { file.Close() } // closing releases the lock
		}
	}
}
