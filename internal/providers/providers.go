// Package providers builds provider CLI arguments and the native channel each CLI uses
// for notifications: `codex queue --thread` for Codex, a local MCP channel for Claude.
package providers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/proc"
	"github.com/oXpace/orai/internal/state"
)

// NoticeHead starts every notice; the Claude channel leaves out "오라이: ".
const NoticeHead = "오라이: 새 메시지"

// Settle is how long a notifier waits after finding new mail before it notifies, so
// messages that arrive together go out in one notification. A variable for tests.
var Settle = time.Second

// SettleReplies is how long a notice whose waking IDs are all status or answers waits,
// from when the first of them was seen, so a run of progress replies goes out once. A
// request or other message ends the wait. A variable for tests; 0 turns it off.
var SettleReplies = 10 * time.Second

// Group is where a message goes in a notice, in notice order.
type Group int

const (
	GroupRequest Group = iota // todo, review_request, question, decision, brainstorm
	GroupOther                // no kind, an unknown kind, or an unreadable header
	GroupReply                // status, answer, review_response, and passive messages
)

var groupNames = [...]string{"요청", "기타", "상태·답"}

// GroupOf sorts a message by its header: passive ones and replies last, requests first.
func GroupOf(h mail.Head) Group {
	if h.Notify == mail.NotifyPassive {
		return GroupReply
	}
	switch h.Kind {
	case "todo", "review_request", "question", "decision", "brainstorm":
		return GroupRequest
	case "status", "answer", "review_response":
		return GroupReply
	}
	return GroupOther
}

// ReplyHold holds a notice whose waking IDs are all replies for SettleReplies.
type ReplyHold struct{ since time.Time }

// Due reports whether announce goes out now: at once when any ID is not a reply,
// otherwise once SettleReplies has passed since a reply-only notice was first held.
// The wait ends only with Sent, so a failed delivery is retried without a new wait.
func (h *ReplyHold) Due(announce []string, group func(string) Group, now time.Time) bool {
	if len(announce) == 0 {
		h.since = time.Time{}
		return false
	}
	for _, id := range announce {
		if group(id) != GroupReply {
			h.since = time.Time{}
			return true
		}
	}
	if SettleReplies <= 0 {
		return true
	}
	if h.since.IsZero() {
		h.since = now
	}
	return now.Sub(h.since) >= SettleReplies
}

// Sent ends the wait once a notice went out.
func (h *ReplyHold) Sent() { h.since = time.Time{} }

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

// CachedHead wraps a header read so each ID is read once per connection; nil stays
// nil (no header known: no message is passive, every one is 기타).
func CachedHead(read func(string) mail.Head) func(string) mail.Head {
	if read == nil {
		return nil
	}
	seen := map[string]mail.Head{}
	return func(id string) mail.Head {
		value, ok := seen[id]
		if !ok {
			value = read(id)
			seen[id] = value
		}
		return value
	}
}

// Checks turns a header read into the passive and group checks a notifier uses.
func Checks(head func(string) mail.Head) (passive func(string) bool, group func(string) Group) {
	if head == nil {
		return nil, func(string) Group { return GroupOther }
	}
	return func(id string) bool { return head(id).Notify == mail.NotifyPassive },
		func(id string) Group { return GroupOf(head(id)) }
}

// Notice carries the count per group and the short IDs, a line per group, requests
// first; never a body, sender or subject. The role opens them one at a time with `orai inbox <ID>`.
func Notice(ids []string, head func(string) mail.Head) string {
	_, group := Checks(head)
	full := append([]string(nil), ids...)
	sort.Strings(full) // full IDs start with the time: arrival order
	lines := make([][]string, len(groupNames))
	for _, id := range full {
		g := group(id)
		lines[g] = append(lines[g], mail.ShortID(id)) // orai inbox, read and reply take the short form
	}
	var counts, rows []string
	for g, short := range lines {
		if len(short) == 0 {
			continue
		}
		counts = append(counts, fmt.Sprintf("%s %d", groupNames[g], len(short)))
		rows = append(rows, groupNames[g]+" IDs: "+strings.Join(short, ", "))
	}
	return fmt.Sprintf("%s %d건 (%s)\n%s", NoticeHead, len(full), strings.Join(counts, ", "), strings.Join(rows, "\n"))
}

// ChannelNotice is Notice for the Claude channel. Claude shows a channel message after
// the server's name ("orai: "), so the text leaves out its own "오라이: ".
func ChannelNotice(ids []string, head func(string) mail.Head) string {
	return strings.TrimPrefix(Notice(ids, head), "오라이: ")
}

func SessionStartHook(command string) []any {
	return []any{map[string]any{"matcher": "startup|resume|compact|clear",
		"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 10}}}}
}

// TurnHooks run command when a Claude turn is cut (Interrupt: someone stopped it;
// StopFailure: an API error ended it) and when one ends normally (Stop).
func TurnHooks(command string) map[string]any {
	hook := []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 10}}}}
	return map[string]any{"Interrupt": hook, "StopFailure": hook, "Stop": hook}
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

// CodexArgs starts a new conversation, or resumes exactly sessionID when it is set. The
// role's effort, hook and MCP servers are in its Codex config files (WriteCodexConfig),
// not in the arguments: Codex's -c is deprecated.
//
// --no-daemon keeps the role off Codex's shared app-server daemon. Hooks and commands run
// in the server process with the environment of whoever started it, and the daemon
// outlives that run: a role on it would capture with a stale run nonce and run commands
// under another role's or project's identity. The role's own server ends with the role.
func CodexArgs(role config.Role, sessionID, prompt, root string) []string {
	args := []string{"codex"}
	if sessionID != "" {
		args = append(args, "resume", sessionID)
	}
	args = append(args, "--no-daemon")
	if role.Model != "" {
		args = append(args, "--model", role.Model)
	}
	// Project docs, mail and local state must be reachable from role worktrees. A new
	// conversation saves --add-dir in its workspace roots; Codex 0.178.0+ restores them on
	// resume and refuses a resume whose --add-dir it cannot confirm against them.
	if sessionID == "" {
		args = append(args, "--add-dir", root)
	}
	return append(args, prompt)
}

const ChannelServer = "orai"

// ChannelsOffBy names the variables of env (NAME=value; the last of a name counts) that
// make Claude Code drop channel notifications, "" for none. Channels need the feature flags
// it fetches, and each of these turns the fetching off: two when set to anything at all,
// even 0, the others when true. Claude Code tells the channel nothing about it.
func ChannelsOffBy(env []string) string {
	values := map[string]string{}
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		values[name] = value
	}
	var off []string
	for _, name := range []string{"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", "DISABLE_TELEMETRY"} {
		if values[name] != "" {
			off = append(off, name)
		}
	}
	for _, name := range []string{"CLAUDE_CODE_DISABLE_FEATURE_FLAGS", "DISABLE_GROWTHBOOK", "DO_NOT_TRACK"} {
		switch strings.ToLower(values[name]) {
		case "1", "true", "yes", "on":
			off = append(off, name)
		}
	}
	return strings.Join(off, ", ")
}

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
	hooks := TurnHooks(hook)
	hooks["SessionStart"] = SessionStartHook(hook)
	settings := map[string]any{"hooks": hooks}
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
	// Header reads a pending ID's kind and notify (nil: none is passive, all are 기타).
	Header func(id string) mail.Head
	// UserNotice, when set, shows the user mailbox's new mail on the desktop.
	UserNotice *UserNotice

	delivered map[string]bool
	head      func(string) mail.Head
	headSet   bool
	reRing    ReRing
	hold      ReplyHold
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
	if !n.headSet {
		n.head, n.headSet = CachedHead(n.Header), true
	}
	passive, group := Checks(n.head)
	announce := Wakes(fresh, passive)
	if !n.hold.Due(announce, group, time.Now()) {
		announce = nil // only replies so far: they wait for SettleReplies or a request
	}
	thread, _ := current["session_id"].(string)
	if len(announce) == 0 {
		Record(&n.notified, &n.lastNotified, pending, nil, 0)
		// Nothing new to wake for; one still unreceived long after its notice rings once more.
		if again := n.reRing.Due(ids, time.Now()); len(again) > 0 {
			if err := n.Queue(thread, Notice(again, n.head)); err != nil {
				return false, err
			}
			LedgerReRing(n.Files, "codex", n.Nonce, again, time.Now())
			return true, nil
		}
		return false, nil // nothing, only passive messages, or replies still waiting
	}
	if err := n.Queue(thread, Notice(announce, n.head)); err != nil {
		Record(&n.notified, &n.lastNotified, pending, nil, 0)
		return false, err // delivered stays unchanged, so the next step retries
	}
	n.hold.Sent()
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

// queueLimit ends a stuck `codex queue`. With proc.WaitDelay it stays below the 22
// seconds a closing role waits for its notifier.
var queueLimit = 20 * time.Second

// CodexQueue delivers through the installed Codex CLI.
func CodexQueue(env []string) func(thread, message string) error {
	return func(thread, message string) error {
		var out bytes.Buffer
		err := proc.Run(queueLimit, func(cmd *exec.Cmd) {
			cmd.Env, cmd.Stdout, cmd.Stderr = env, &out, &out
		}, "codex", "queue", "--thread", thread, "--message", message)
		if errors.Is(err, proc.ErrTimeout) {
			return errors.New("codex queue timed out")
		}
		if err != nil {
			return fmt.Errorf("codex queue: %v: %s", err, strings.TrimSpace(out.String()))
		}
		return nil
	}
}
