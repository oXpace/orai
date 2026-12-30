package providers

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/work"
)

// UserNoticeRetry is how long a failed desktop notice waits before the next attempt.
var UserNoticeRetry = time.Minute

// UserNotice tells the person at this computer that the user mailbox got mail: one
// desktop notice per batch, "user에게 새 메시지 N건 (결정 1) (보낸 역할)", never a subject,
// a body or an ID list. Every role notifier runs it; a lock and a shared record of what was announced
// keep one notice per message whichever notifier takes the pass, and let another take
// over when a role ends.
type UserNotice struct {
	// Files are the user handle's files in the role-state directory.
	Files    state.RoleFiles
	Provider string // the notifier running this pass, for the ledger
	Nonce    string
	Pending  func() ([]string, error)
	Passive  func(id string) bool
	// Header is the header of the unread user message id (zero when it cannot be read).
	Header func(id string) mail.Header
	// Show is the desktop notifier; nil turns the notice off (tests, unsupported OS).
	Show func(title, body string) error
}

func (u *UserNotice) lockPath() string {
	return filepath.Join(u.Files.Dir, u.Files.Role+".notice.lock")
}
func (u *UserNotice) seenPath() string {
	return filepath.Join(u.Files.Dir, u.Files.Role+".notice.json")
}

// Step runs one pass; a pass that cannot take the lock leaves it to the notifier that has it.
func (u *UserNotice) Step() {
	if u == nil || u.Show == nil || u.Pending == nil {
		return
	}
	file, err := os.OpenFile(u.lockPath(), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	if syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return
	}
	defer syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
	seen, _ := state.ReadJSON(u.seenPath())
	announced, _ := seen["announced"].(map[string]any)
	now := time.Now()
	if after, ok := seen["retry_after"].(float64); ok && float64(now.Unix()) < after {
		return // the last notice failed: wait before another child process
	}
	ids, err := u.Pending()
	if err != nil {
		return
	}
	var fresh []string
	next := map[string]any{}
	for _, id := range ids {
		if at, ok := announced[id]; ok {
			next[id] = at // still unread: keep it, so it is not announced again
			continue
		}
		if u.Passive != nil && u.Passive(id) {
			continue // like a role, a passive message alone wakes no one
		}
		fresh = append(fresh, id)
	}
	if len(fresh) > 0 {
		if err := u.Show("오라이", UserNoticeText(fresh, u.Header)); err != nil {
			// Not recorded as shown: try again after UserNoticeRetry, not on every pass.
			_ = state.WriteJSON(u.seenPath(), map[string]any{"announced": announced,
				"retry_after": float64(now.Add(UserNoticeRetry).Unix()), "last_error": err.Error()})
			return
		}
		for _, id := range fresh {
			next[id] = float64(now.Unix())
		}
		Ledger(u.Files, u.Provider+"/desktop", u.Nonce, fresh, now)
	}
	if len(next) != len(announced) || len(fresh) > 0 || seen["retry_after"] != nil {
		_ = state.WriteJSON(u.seenPath(), map[string]any{"announced": next})
	}
}

// UserNoticeText is the notice body: the count, the requests among them that wait for an
// answer by kind, and the senders; no subject, no body and no IDs.
// A sender that is not a valid handle (another tool may write the header) shows as "?".
func UserNoticeText(ids []string, header func(string) mail.Header) string {
	from, requests := map[string]bool{}, map[string]int{}
	for _, id := range ids {
		var h mail.Header
		if header != nil {
			h = header(id)
		}
		if work.IsRequest(h) {
			requests[h.Kind]++
		}
		name := h.From
		if !config.NamePattern.MatchString(name) {
			name = "?"
		}
		from[name] = true
	}
	names := make([]string, 0, len(from))
	for name := range from {
		names = append(names, name)
	}
	sort.Strings(names)
	var waiting []string
	for _, kind := range work.RequestKinds {
		if n := requests[kind]; n > 0 {
			waiting = append(waiting, fmt.Sprintf("%s %d", work.KindTitles[kind], n))
		}
	}
	asks := ""
	if len(waiting) > 0 {
		asks = " (" + strings.Join(waiting, ", ") + ")"
	}
	return fmt.Sprintf("%s에게 새 메시지 %d건%s (%s)", config.UserHandle, len(ids), asks, strings.Join(names, ", "))
}
