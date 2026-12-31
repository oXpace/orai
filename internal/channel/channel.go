// Package channel is the minimal Claude MCP channel: it announces pending mail and never
// consumes it. Transport is newline-delimited JSON-RPC on stdio. The launcher owns
// identity, session selection and process lifetime; the channel owns only readiness.
package channel

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/desktop"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/work"
)

var protocolVersions = map[string]bool{"2024-11-05": true, "2025-03-26": true, "2025-06-18": true, "2025-11-25": true}

// Fallback is how often pending mail is re-checked when no inbox event arrives.
var Fallback = 2 * time.Second

type Channel struct {
	Role, Nonce, Version string
	StateDir             string
	Pending              func() ([]string, error)
	Watch                func(ctx context.Context, wake func()) error
	// Header reads a pending ID's kind and notify (nil: none is passive, all are 기타).
	Header func(id string) mail.Head
	// UserNotice, when set, shows the user mailbox's new mail on the desktop; only the
	// channel that notifies for its role runs it.
	UserNotice *providers.UserNotice
	// OffBy names the variables that make Claude Code drop this channel's notifications
	// (providers.ChannelsOffBy): then it announces nothing and is never recorded as ready.
	OffBy string

	out       io.Writer
	outMu     sync.Mutex
	stateMu   sync.Mutex
	handshake bool
	inited    bool
	client    bool
	ready     bool // the handshake is done and channel_ready was called
	lastError *string
	wake      chan struct{}

	// Only the channel holding the role's channel lock notifies and writes the channel
	// state; another one stands by (issue 82). retired is a channel of a run that is not
	// the registered one: it gave the lock up and never takes it again.
	owner    bool
	retired  bool
	lockFile *os.File
	// notified is each pending ID this channel announced and when it first did (Unix
	// seconds); lastNotified is the latest announcement.
	notified     map[string]float64
	lastNotified float64
}

// FromEnv builds the channel the launcher configured through ORAI_* variables.
func FromEnv(version string) (*Channel, error) {
	role, nonce, dir := os.Getenv("ORAI_ROLE"), os.Getenv("ORAI_RUN_NONCE"), os.Getenv("ORAI_STATE_DIR")
	if nonce == "" || dir == "" {
		return nil, fmt.Errorf("ORAI_RUN_NONCE and ORAI_STATE_DIR are required")
	}
	if !config.NamePattern.MatchString(role) {
		return nil, fmt.Errorf("invalid ORAI_ROLE")
	}
	root := mail.Root(os.Getenv("ORAI_MAIL_ROOT"))
	return &Channel{
		Role: role, Nonce: nonce, Version: version, StateDir: dir,
		// Claude Code starts its servers with the `env` of its settings files too.
		OffBy: providers.ChannelsOffBy(os.Environ()),
		Pending: func() ([]string, error) {
			if root == "" {
				return nil, fmt.Errorf("ORAI_MAIL_ROOT is not set")
			}
			// A due follow-up timer becomes a notice first, so it is announced like any
			// new message; a failure keeps the timer for the next pass.
			_, _ = work.PromoteFollowUps(root, role, time.Now())
			return root.Pending(role)
		},
		Watch: func(ctx context.Context, wake func()) error { return root.Watch(ctx, role, Fallback, wake) },
		Header: func(id string) mail.Head {
			if root == "" {
				return mail.Head{}
			}
			return root.Head(role, id)
		},
		UserNotice: &providers.UserNotice{Files: state.RoleFiles{Dir: dir, Role: config.UserHandle}, Provider: "claude", Nonce: nonce,
			Pending: func() ([]string, error) { return root.Pending(config.UserHandle) },
			Passive: func(id string) bool { return root.Passive(config.UserHandle, id) },
			Header:  func(id string) mail.Header { return root.Unread(config.UserHandle, id) },
			Show:    desktop.Notifier()},
	}, nil
}

func (c *Channel) files() state.RoleFiles { return state.RoleFiles{Dir: c.StateDir, Role: c.Role} }

func (c *Channel) statePath() string { return c.files().ClaudeChannel() }

// writeState records this channel's readiness, last error and what it notified; only
// the owner writes, so a standby channel never overwrites the one that notifies.
func (c *Channel) writeState() {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if !c.owner {
		return
	}
	var lastError any
	if c.lastError != nil {
		lastError = *c.lastError
	}
	value := map[string]any{"nonce": c.Nonce, "pid": os.Getpid(), "ready": c.ready && c.OffBy == "", "last_error": lastError}
	if c.OffBy != "" {
		value["off_by"] = c.OffBy
	}
	if len(c.notified) > 0 {
		notified := map[string]any{}
		for id, at := range c.notified {
			notified[id] = at
		}
		value["notified"] = notified
	}
	if c.lastNotified > 0 {
		value["last_notified_at"] = c.lastNotified
	}
	_ = state.WriteJSON(c.statePath(), value)
}

// tryOwn takes the role's channel lock if it is free. The lock file stays open while
// this channel owns it; closing it (or the process ending) lets a standby take over.
func (c *Channel) tryOwn() bool {
	file, err := os.OpenFile(c.files().ChannelLock(), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return false
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return false
	}
	c.stateMu.Lock()
	c.owner, c.lockFile = true, file
	c.stateMu.Unlock()
	c.setStandby("")
	return true
}

// release gives the channel lock up.
func (c *Channel) release() {
	c.stateMu.Lock()
	file := c.lockFile
	c.owner, c.lockFile = false, nil
	c.stateMu.Unlock()
	if file != nil {
		file.Close()
	}
}

// setStandby keeps this channel's entry in the role's standby file current: present
// (with reason, if any) while it does not own the lock or was retired, gone otherwise.
// Each channel keys its entry by pid and nonce.
func (c *Channel) setStandby(reason string) { c.standbyEntry(reason, reason != "" || !c.isOwner()) }

func (c *Channel) isOwner() bool {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return c.owner
}

var standbyMu sync.Mutex

func (c *Channel) standbyEntry(reason string, present bool) {
	standbyMu.Lock()
	defer standbyMu.Unlock()
	path := c.files().ChannelStandby()
	entries, _ := state.ReadJSON(path)
	if entries == nil {
		entries = map[string]any{}
	}
	key := strconv.Itoa(os.Getpid()) + "/" + c.Nonce
	if present {
		entry := map[string]any{"nonce": c.Nonce, "pid": os.Getpid(), "since": float64(time.Now().Unix())}
		if old, ok := entries[key].(map[string]any); ok && old["since"] != nil {
			entry["since"] = old["since"]
		}
		if reason != "" {
			entry["reason"] = reason
		}
		entries[key] = entry
	} else {
		if _, ok := entries[key]; !ok {
			return
		}
		delete(entries, key)
	}
	if len(entries) == 0 {
		_ = os.Remove(path)
		return
	}
	_ = state.WriteJSON(path, entries)
}

// ownerPID is the pid the role's channel state names, for the standby message.
func (c *Channel) ownerPID() string {
	current, _ := state.ReadJSON(c.statePath())
	if pid, ok := current["pid"].(float64); ok {
		return strconv.Itoa(int(pid))
	}
	return "?"
}

// registered reports whether the role's state names this channel's run. A state that
// cannot be read (missing, or caught mid-write) says nothing against it: only a state
// naming another run retires the channel.
func (c *Channel) registered() bool {
	current, err := state.ReadJSON(c.files().State())
	if err != nil || current == nil {
		return true
	}
	nonce, ok := current["nonce"].(string)
	return !ok || nonce == c.Nonce
}

// setError records a changed error ("" clears it) and persists it once per change.
func (c *Channel) setError(message string) {
	c.stateMu.Lock()
	changed := (c.lastError == nil) != (message == "") || (c.lastError != nil && *c.lastError != message)
	if message == "" {
		c.lastError = nil
	} else {
		c.lastError = &message
	}
	c.stateMu.Unlock()
	if changed {
		c.writeState()
	}
}

func (c *Channel) emit(value map[string]any) {
	data, _ := json.Marshal(value)
	c.outMu.Lock()
	defer c.outMu.Unlock()
	_, _ = c.out.Write(append(data, '\n'))
}

func (c *Channel) result(id any, value any) {
	c.emit(map[string]any{"jsonrpc": "2.0", "id": id, "result": value})
}

func (c *Channel) fail(id any, code int, message string) {
	c.emit(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}})
}

func (c *Channel) activate() {
	if c.inited && c.client && !c.ready {
		c.stateMu.Lock()
		c.ready = true
		c.stateMu.Unlock()
		c.writeState()
		select {
		case c.wake <- struct{}{}:
		default:
		}
	}
}

func validID(raw json.RawMessage) (any, bool) {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return nil, false
	}
	switch v := value.(type) {
	case string:
		return v, true
	case float64:
		return int64(v), v == float64(int64(v))
	}
	return nil, false
}

func (c *Channel) dispatch(line []byte) {
	var request map[string]json.RawMessage
	if err := json.Unmarshal(line, &request); err != nil {
		var probe any
		if json.Unmarshal(line, &probe) != nil {
			c.fail(nil, -32700, "Parse error")
		} else {
			c.fail(nil, -32600, "Invalid Request")
		}
		return
	}
	var version, method string
	if json.Unmarshal(request["jsonrpc"], &version) != nil || version != "2.0" ||
		json.Unmarshal(request["method"], &method) != nil {
		c.fail(nil, -32600, "Invalid Request")
		return
	}
	rawID, hasID := request["id"]
	var id any
	if hasID {
		var ok bool
		if id, ok = validID(rawID); !ok {
			c.fail(nil, -32600, "Invalid Request")
			return
		}
	}
	if !hasID {
		if method == "notifications/initialized" && c.handshake {
			c.inited = true
			c.activate()
		}
		return
	}
	params := map[string]any{}
	if raw, ok := request["params"]; ok && json.Unmarshal(raw, &params) != nil {
		c.fail(id, -32602, "Invalid params")
		return
	}
	switch {
	case method == "initialize":
		requested, ok := params["protocolVersion"].(string)
		if !ok {
			c.fail(id, -32602, "protocolVersion is required")
			return
		}
		c.handshake = true
		if !protocolVersions[requested] {
			requested = "2025-06-18"
		}
		c.result(id, map[string]any{
			"protocolVersion": requested,
			"capabilities":    map[string]any{"experimental": map[string]any{"claude/channel": map[string]any{}}, "tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "orai", "version": c.Version},
			"instructions":    "Call channel_ready when this channel connects. Follow the orai skill when a mail notification arrives.",
		})
	case method == "ping":
		c.result(id, map[string]any{})
	case !c.inited:
		c.fail(id, -32000, "Initialize the channel first")
	case method == "tools/list":
		c.result(id, map[string]any{"tools": []any{map[string]any{
			"name": "channel_ready", "description": "Enable mail notifications for this channel connection.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
		}}})
	case method == "tools/call":
		arguments, hasArgs := params["arguments"]
		args, _ := arguments.(map[string]any)
		if params["name"] != "channel_ready" || (hasArgs && (args == nil || len(args) != 0)) {
			c.fail(id, -32602, "Expected channel_ready with no arguments")
			return
		}
		text := "Orai channel ready."
		if c.OffBy != "" {
			text = "Orai channel connected, but Claude Code drops its notifications because " + c.OffBy + " is set. " +
				"이 세션에는 새 메시지 알림이 오지 않는다. 사용자에게 알리고, 일을 마칠 때마다 `orai inbox`로 확인하라."
		}
		if !c.isOwner() {
			// A result, not an error: an error invites the model to call again. The person
			// reading this conversation sees at once why no notification arrives here.
			text = "Orai channel connected, but the notifications for role " + c.Role + " go to another channel (pid " +
				c.ownerPID() + "). 이 역할의 알림은 다른 채널(pid " + c.ownerPID() + ")이 맡고 있다. " +
				"같은 역할을 다른 터미널에서도 열었는지 확인하라."
		}
		c.result(id, map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}})
		c.client = true
		c.activate()
	default:
		c.fail(id, -32601, "Method not found")
	}
}

func (c *Channel) poll(ctx context.Context) {
	announced := map[string]bool{}
	head := providers.CachedHead(c.Header)
	passive, group := providers.Checks(head)
	var reRing providers.ReRing
	var hold providers.ReplyHold
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.wake:
		}
		c.stateMu.Lock()
		ready, owner := c.ready, c.owner
		c.stateMu.Unlock()
		if !ready || !owner {
			continue // never read mail before the role is ready, nor while standing by
		}
		if !c.registered() {
			// Another `orai <role>` registered a new run: this channel's conversation is not
			// the role's. Give the lock to a channel of the registered run, for good.
			c.stateMu.Lock()
			c.ready, c.retired = false, true
			c.stateMu.Unlock()
			c.writeState()
			c.release()
			c.setStandby("not the current run")
			continue
		}
		if c.OffBy != "" {
			// Reading still turns due follow-ups into messages and finds mailbox errors.
			if _, err := c.Pending(); err != nil {
				c.setError(err.Error())
				continue
			}
			c.setError("")
			c.UserNotice.Step()
			continue
		}
		ids, fresh, err := providers.Fresh(c.Pending, announced)
		if err != nil {
			c.setError(err.Error())
			continue
		}
		current := map[string]bool{}
		for _, id := range ids {
			current[id] = true
		}
		// Passive messages alone start no turn; they ride along with the next one that does.
		announce := providers.Wakes(fresh, passive)
		if !hold.Due(announce, group, time.Now()) {
			announce = nil // only replies so far: they wait for SettleReplies or a request
		}
		if len(announce) > 0 {
			c.emit(map[string]any{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params": map[string]any{
				"content": providers.ChannelNotice(announce, head),
				"meta":    map[string]any{"source": "orai", "role": c.Role, "pending_count": strconv.Itoa(len(ids))},
			}})
			hold.Sent()
			providers.Ledger(c.files(), "claude", c.Nonce, announce, time.Now())
			reRing.Announced(announce, time.Now())
		} else if again := reRing.Due(ids, time.Now()); len(again) > 0 {
			// Still unreceived long after its notice (a turn buried it): once more.
			c.emit(map[string]any{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params": map[string]any{
				"content": providers.ChannelNotice(again, head),
				"meta":    map[string]any{"source": "orai", "role": c.Role, "pending_count": strconv.Itoa(len(ids))},
			}})
			providers.LedgerReRing(c.files(), "claude", c.Nonce, again, time.Now())
		}
		announced = providers.Remember(ids, fresh, announce)
		if c.record(current, announce) {
			c.writeState()
		}
		c.setError("")
		c.UserNotice.Step()
	}
}

// record notes the fresh IDs as notified now and forgets the ones no longer pending. It
// reports whether the record changed: the state is written then, not on every check.
func (c *Channel) record(pending map[string]bool, fresh []string) bool {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return providers.Record(&c.notified, &c.lastNotified, pending, fresh, float64(time.Now().Unix()))
}

// Run serves until stdin closes.
func (c *Channel) Run(in io.Reader, out io.Writer) error {
	c.out = out
	c.wake = make(chan struct{}, 1)
	if err := state.PrivateDirs(c.StateDir); err != nil {
		return err
	}
	if c.tryOwn() {
		c.writeState()
	} else {
		c.setStandby("")
	}
	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	workers.Add(3)
	go func() { defer workers.Done(); c.poll(ctx) }()
	go func() { defer workers.Done(); c.standBy(ctx) }()
	go func() {
		defer workers.Done()
		push := func() {
			select {
			case c.wake <- struct{}{}:
			default:
			}
		}
		if err := c.Watch(ctx, push); err != nil {
			// No inbox to watch yet (or no inotify/kqueue): keep checking on a timer.
			ticker := time.NewTicker(Fallback)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					push()
				}
			}
		}
	}()
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		c.dispatch(scanner.Bytes())
	}
	cancel()
	workers.Wait()
	c.stateMu.Lock()
	c.ready = false
	c.stateMu.Unlock()
	c.writeState()
	if c.isOwner() {
		c.release()
	} else {
		c.standbyEntry("", false)
	}
	return scanner.Err()
}

// standBy retries the channel lock while another channel holds it, and on taking it
// over writes the state and wakes the poller, which then announces what is pending.
func (c *Channel) standBy(ctx context.Context) {
	ticker := time.NewTicker(Fallback)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		c.stateMu.Lock()
		owner, waiting := c.owner, !c.owner && !c.retired
		c.stateMu.Unlock()
		if owner {
			// The poller checks that this run is still the registered one, so a newer run's
			// standby channel takes over within a tick even when no mail arrives.
			select {
			case c.wake <- struct{}{}:
			default:
			}
			continue
		}
		if !waiting || !c.tryOwn() {
			continue
		}
		c.writeState()
		select {
		case c.wake <- struct{}{}:
		default:
		}
	}
}
