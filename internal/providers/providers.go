// Package providers builds provider CLI arguments and the native channel each CLI uses
// for notifications: `codex queue --thread` for Codex, a local MCP channel for Claude.
package providers

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

const NoticePrefix = "오라이: 새 메시지\nIDs: "

// Notice carries only new message IDs; the role receives them with `orai inbox <ID>`.
// Settle is how long a notifier waits after finding new mail before it notifies, so
// messages that arrive together go out in one notification. A variable for tests.
var Settle = time.Second

// Fresh returns the pending IDs not yet announced. When there are some and settle is
// set, it waits and reads again, so the IDs that arrived meanwhile join them.
func Fresh(pending func() ([]string, error), announced map[string]bool) ([]string, []string, error) {
	for round := 0; ; round++ {
		ids, err := pending()
		if err != nil {
			return nil, nil, err
		}
		var fresh []string
		for _, id := range ids {
			if !announced[id] {
				fresh = append(fresh, id)
			}
		}
		if len(fresh) == 0 || round > 0 || Settle <= 0 {
			return ids, fresh, nil
		}
		time.Sleep(Settle)
	}
}

// Wakes decides what to announce of the fresh IDs: all of them when any wakes, none
// when every one is passive (notify: passive). Held IDs stay unannounced, so they ride
// along with the next notification that wakes. passive nil means none is passive.
func Wakes(fresh []string, passive func(string) bool) []string {
	if passive == nil {
		return fresh
	}
	for _, id := range fresh {
		if !passive(id) {
			return fresh
		}
	}
	return nil
}

// Remember returns the IDs to count as announced after a check: every pending one
// except the fresh ones held back.
func Remember(pending []string, fresh, announced []string) map[string]bool {
	held := map[string]bool{}
	if len(announced) == 0 {
		for _, id := range fresh {
			held[id] = true
		}
	}
	out := map[string]bool{}
	for _, id := range pending {
		if !held[id] {
			out[id] = true
		}
	}
	return out
}

// CachedPassive wraps a header check so each ID is read once per connection.
func CachedPassive(check func(string) bool) func(string) bool {
	if check == nil {
		return nil
	}
	seen := map[string]bool{}
	return func(id string) bool {
		value, ok := seen[id]
		if !ok {
			value = check(id)
			seen[id] = value
		}
		return value
	}
}

func Notice(ids []string) string {
	full := append([]string(nil), ids...)
	sort.Strings(full) // full IDs start with the time: arrival order
	sorted := make([]string, len(full))
	for i, id := range full {
		sorted[i] = mail.ShortID(id) // orai inbox, read and reply take the short form
	}
	return NoticePrefix + strings.Join(sorted, ", ")
}

// ChannelNotice is Notice for the Claude channel. Claude shows a channel message after
// the server's name ("orai: "), so the text leaves out its own "오라이: ".
func ChannelNotice(ids []string) string {
	return strings.TrimPrefix(Notice(ids), "오라이: ")
}

func SessionStartHook(command string) []any {
	return []any{map[string]any{"matcher": "startup|resume|compact|clear",
		"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 10}}}}
}

// TOML renders a value as an inline TOML literal for `codex -c key=value`.
func TOML(value any) string {
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, key := range keys {
			parts[i] = jsonString(key) + " = " + TOML(v[key])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = TOML(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		data, _ := json.Marshal(v)
		return string(data)
	}
}

func jsonString(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

func toAny(servers map[string]map[string]any) map[string]any {
	out := map[string]any{}
	for name, server := range servers {
		out[name] = map[string]any(server)
	}
	return out
}

// CodexArgs starts a new conversation, or resumes exactly sessionID when it is set.
func CodexArgs(role config.Role, sessionID, prompt, hook, root string, servers map[string]map[string]any) []string {
	args := []string{"codex"}
	if sessionID != "" {
		args = append(args, "resume", sessionID)
	}
	if role.Model != "" {
		args = append(args, "--model", role.Model)
	}
	if role.Effort != "" {
		args = append(args, "-c", "model_reasoning_effort="+jsonString(role.Effort))
	}
	args = append(args, "-c", "hooks.SessionStart="+TOML(SessionStartHook(hook)))
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		args = append(args, "-c", "mcp_servers."+name+"="+TOML(map[string]any(servers[name])))
	}
	// Project docs, mail and local state must be reachable from role worktrees.
	return append(args, "--add-dir", root, prompt)
}

const ChannelServer = "orai"

// ClaudeArgs binds a new UUID (newID) for a fresh conversation or resumes sessionID.
func ClaudeArgs(role config.Role, sessionID, newID, prompt, hook, root string, servers map[string]map[string]any,
	displayName string, channel []string) ([]string, string) {
	bound := sessionID
	flag := "--resume"
	if bound == "" {
		bound, flag = newID, "--session-id"
	}
	args := []string{"claude", flag, bound}
	if role.Model != "" {
		args = append(args, "--model", role.Model)
	}
	if role.Effort != "" {
		args = append(args, "--effort", role.Effort)
	}
	args = append(args, "--name", displayName)
	settings := map[string]any{"hooks": map[string]any{"SessionStart": SessionStartHook(hook)}}
	all := toAny(servers)
	all[ChannelServer] = map[string]any{"command": channel[0], "args": channel[1:]}
	settingsJSON, _ := json.Marshal(settings)
	serversJSON, _ := json.Marshal(map[string]any{"mcpServers": all})
	args = append(args, "--settings", string(settingsJSON), "--mcp-config", string(serversJSON),
		"--dangerously-load-development-channels", "server:"+ChannelServer, "--add-dir", root, "--", prompt)
	return args, bound
}

// CodexNotifier queues new IDs into the captured thread and never drains mail.
type CodexNotifier struct {
	Files   state.RoleFiles
	Nonce   string
	Pending func() ([]string, error)
	Queue   func(thread, message string) error
	// Passive reports whether a pending ID carries notify: passive (nil: none does).
	Passive func(id string) bool
	// UserNotice, when set, shows the user mailbox's new mail on the desktop.
	UserNotice *UserNotice

	delivered map[string]bool
	passive   func(string) bool
	reRing    ReRing
	// notified is each pending ID queued into the thread and when it first was (Unix
	// seconds); lastNotified is the latest. Written with every delivery record.
	notified     map[string]float64
	lastNotified float64
}

// Step runs one delivery attempt; call it on every inbox change and periodically.
func (n *CodexNotifier) Step() {
	current, _ := state.ReadJSON(n.Files.State())
	if current == nil || current["nonce"] != n.Nonce || current["captured_at"] == nil {
		return // wait until this run's identity is captured
	}
	if n.delivered == nil {
		n.delivered = map[string]bool{}
	}
	status := map[string]any{"nonce": n.Nonce, "ready": true, "last_error": nil}
	if enqueued, err := n.deliver(current); err != nil {
		status["ready"], status["last_error"] = false, err.Error()
	} else if enqueued {
		status["last_enqueued_at"] = float64(time.Now().UnixNano()) / 1e9
	}
	if len(n.notified) > 0 {
		notified := map[string]any{}
		for id, at := range n.notified {
			notified[id] = at
		}
		status["notified"] = notified
	}
	if n.lastNotified > 0 {
		status["last_notified_at"] = n.lastNotified
	}
	_ = state.WriteJSON(n.Files.CodexDelivery(), status)
	n.UserNotice.Step()
}

func (n *CodexNotifier) deliver(current map[string]any) (bool, error) {
	ids, fresh, err := Fresh(n.Pending, n.delivered)
	if err != nil {
		return false, err
	}
	pending := map[string]bool{}
	for _, id := range ids {
		pending[id] = true
	}
	for id := range n.delivered {
		if !pending[id] {
			delete(n.delivered, id) // consumed; a reappearing ID is new again
		}
	}
	if n.passive == nil {
		n.passive = CachedPassive(n.Passive)
	}
	announce := Wakes(fresh, n.passive)
	thread, _ := current["session_id"].(string)
	if len(announce) == 0 {
		Record(&n.notified, &n.lastNotified, pending, nil, 0)
		// Nothing new to wake for; one still unreceived long after its notice rings once more.
		if again := n.reRing.Due(ids, time.Now()); len(again) > 0 {
			if err := n.Queue(thread, Notice(again)); err != nil {
				return false, err
			}
			LedgerReRing(n.Files, "codex", n.Nonce, again, time.Now())
			return true, nil
		}
		return false, nil // nothing, or only passive messages: no turn for them alone
	}
	if err := n.Queue(thread, Notice(announce)); err != nil {
		Record(&n.notified, &n.lastNotified, pending, nil, 0)
		return false, err // delivered stays unchanged, so the next step retries
	}
	Ledger(n.Files, "codex", n.Nonce, announce, time.Now())
	n.reRing.Announced(announce, time.Now())
	n.delivered = Remember(ids, fresh, announce)
	Record(&n.notified, &n.lastNotified, pending, announce, float64(time.Now().Unix()))
	return true, nil
}

// Record updates a notified record (ID → first notified, Unix seconds) and the latest
// notification time: fresh IDs are added at now, IDs no longer pending are dropped, so
// the record never outgrows the unread mail. It reports whether anything changed.
func Record(notified *map[string]float64, last *float64, pending map[string]bool, fresh []string, now float64) bool {
	changed := false
	for id := range *notified {
		if !pending[id] {
			delete(*notified, id)
			changed = true
		}
	}
	if len(fresh) > 0 {
		if *notified == nil {
			*notified = map[string]float64{}
		}
		for _, id := range fresh {
			if _, seen := (*notified)[id]; !seen {
				(*notified)[id] = now
			}
		}
		*last = now
		changed = true
	}
	return changed
}

// CodexQueue delivers through the installed Codex CLI.
func CodexQueue(env []string) func(thread, message string) error {
	return func(thread, message string) error {
		cmd := exec.Command("codex", "queue", "--thread", thread, "--message", message)
		cmd.Env = env
		done := make(chan error, 1)
		var out []byte
		go func() {
			var err error
			out, err = cmd.CombinedOutput()
			done <- err
		}()
		select {
		case err := <-done:
			if err != nil {
				return fmt.Errorf("codex queue: %v: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		case <-time.After(20 * time.Second):
			_ = cmd.Process.Kill()
			return fmt.Errorf("codex queue timed out")
		}
	}
}
