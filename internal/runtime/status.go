package runtime

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

type RoleStatus struct {
	Role     string `json:"role"`
	Provider string `json:"provider"`
	// The settings in effect, and which of them orai.local.toml set ("." = the whole role).
	Worktree string   `json:"worktree"`
	Model    string   `json:"model,omitempty"`
	Effort   string   `json:"effort,omitempty"`
	Local    []string `json:"local,omitempty"`
	Running  bool     `json:"running"`
	// Suspended is a running role whose session process is stopped (Ctrl+Z in its
	// terminal): it holds the role but answers nothing and no notification lands.
	Suspended     bool `json:"suspended,omitempty"`
	SessionID     any  `json:"session_id"`
	DeliveryReady bool `json:"delivery_ready"`
	LastError     any  `json:"last_error"`
	// NotReady says why a running role gets no notification (absent when it is ready,
	// suspended or has standby channels, which say so themselves).
	NotReady  *NotReady `json:"not_ready,omitempty"`
	Pending   *int      `json:"pending,omitempty"`
	MailError string    `json:"mail_error,omitempty"`
	// AutoSync is how this role's host takes part in keeping the QMD index in step:
	// "looking", "standing by", "off"; absent where QMD is not used.
	AutoSync string `json:"autosync,omitempty"`
	// NotifiedPending counts the unread messages this run's notifier announced, and
	// OldestNotifiedAt is when the oldest of them was first announced (Unix seconds).
	// That Orai sent a notification says nothing about whether the conversation showed
	// or handled it. StandbyChannels are the role's other live Claude channels, waiting
	// for the one that notifies; while any is alive delivery_ready is false.
	// LastHookRun is when the SessionStart hook last captured this role (Codex roles).
	LastHookRun *time.Time `json:"last_hook_run,omitempty"`
	// Guide compares the role's guide with its tracking branch (absent without a guide).
	Guide            *GuideDrift `json:"guide,omitempty"`
	NotifiedPending  int         `json:"notified_pending,omitempty"`
	OldestNotifiedAt float64     `json:"oldest_notified_at,omitempty"`
	StandbyChannels  []int       `json:"standby_channels,omitempty"`
	// TurnCut is how the current session's last turn was cut (absent once a later turn
	// ends normally). A Codex turn a failed model request ended leaves none.
	TurnCut *TurnCut `json:"turn_cut,omitempty"`

	// Unreceived are the unread messages NotifiedPending counts, by ID, with when each was
	// first announced. Not in the JSON.
	Unreceived map[string]time.Time `json:"-"`
	// Whether the delivery record, and so LastError, is of the current run. Not in the JSON.
	deliveryOfThisRun bool
}

// ProcessStopped reports whether pid is stopped by a signal (state T in ps), such as a
// session suspended with Ctrl+Z. Unknown or vanished processes are not stopped.
var ProcessStopped = func(pid int) bool {
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "T")
}

func Status(p *project.Project, out io.Writer) error {
	result := []RoleStatus{}
	for _, name := range p.Config.RoleNames() {
		result = append(result, roleStatus(p, p.Config.Roles[name], true))
	}
	data, _ := json.MarshalIndent(result, "", "  ")
	_, err := fmt.Fprintln(out, string(data))
	return err
}

// StatusOf prints one role's status as Status does, in a one-entry list.
func StatusOf(p *project.Project, name string, out io.Writer) error {
	role, err := findRole(p, name)
	if err != nil {
		return err
	}
	data, _ := json.MarshalIndent([]RoleStatus{roleStatus(p, role, true)}, "", "  ")
	_, err = fmt.Fprintln(out, string(data))
	return err
}

// SessionState is the role's status without its guide, which takes Git to compare.
func SessionState(p *project.Project, role config.Role) RoleStatus { return roleStatus(p, role, false) }

func roleStatus(p *project.Project, role config.Role, guide bool) RoleStatus {
	name := role.Name
	files := p.RoleFiles(name)
	current, _ := state.ReadJSON(files.State())
	delivery, _ := state.ReadJSON(files.Delivery(role.Provider))
	active := state.Locked(files)
	item := RoleStatus{Role: name, Provider: role.Provider, Running: active, SessionID: current["session_id"], AutoSync: AutoSyncRole(p, name, active),
		Worktree: role.Worktree, Model: role.Model, Effort: role.Effort, Local: p.Config.LocalUnder("roles." + name)}
	item.DeliveryReady = active && current["captured_at"] != nil && delivery["nonce"] == current["nonce"] &&
		delivery["ready"] == true
	if active {
		item.LastError = delivery["last_error"]
		item.deliveryOfThisRun = delivery["nonce"] == current["nonce"]
	}
	root := mail.Root(p.MailRoot())
	pending, err := pendingCount(root, name)
	if err != nil {
		item.MailError = err.Error()
	}
	item.Pending = pending
	if active && item.deliveryOfThisRun && root.Initialized() {
		notified, _ := delivery["notified"].(map[string]any)
		if ids, err := root.Pending(name); err == nil && len(notified) > 0 {
			for _, id := range ids {
				if at, ok := notified[id].(float64); ok {
					item.NotifiedPending++
					if item.Unreceived == nil {
						item.Unreceived = map[string]time.Time{}
					}
					item.Unreceived[id] = time.Unix(int64(at), 0)
					if item.OldestNotifiedAt == 0 || at < item.OldestNotifiedAt {
						item.OldestNotifiedAt = at
					}
				}
			}
		}
	}
	if active {
		if pid, ok := current["owner_pid"].(float64); ok && pid > 0 && ProcessStopped(int(pid)) {
			item.Suspended, item.DeliveryReady = true, false
		}
	}
	if active {
		item.TurnCut = turnCut(files, current["session_id"])
	}
	if active && role.Provider == "claude" {
		item.StandbyChannels = standbyChannels(files)
		if len(item.StandbyChannels) > 0 {
			item.DeliveryReady = false
		}
	}
	if active && !item.DeliveryReady && !item.Suspended && len(item.StandbyChannels) == 0 {
		item.NotReady = notReady(files, role.Provider, current, delivery)
	}
	if run := lastHookRun(p, name); run.Valid && role.Provider == "codex" {
		item.LastHookRun = &run.At
	}
	if role.Guide != "" && guide {
		d := guideDrift(p.Root, role.Guide)
		item.Guide = &d
	}
	return item
}

// channelProcess reports whether pid is a live `orai _channel` (a pid in the standby
// file may since have been reused by another program); tests replace it.
var channelProcess = func(pid int) bool {
	if pid <= 0 {
		return false
	}
	out, err := exec.Command("ps", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.Contains(string(out), "_channel")
}

// standbyChannels lists the live Claude channels of the role that wait for the channel
// lock, sorted by pid.
func standbyChannels(files state.RoleFiles) []int {
	entries, _ := state.ReadJSON(files.ChannelStandby())
	seen := map[int]bool{}
	var pids []int
	for _, raw := range entries {
		entry, _ := raw.(map[string]any)
		number, _ := entry["pid"].(float64)
		pid := int(number)
		if seen[pid] || !channelProcess(pid) {
			continue
		}
		seen[pid] = true
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids
}

// pendingCount is nil when the mailbox cannot be read; one not created yet has none.
func pendingCount(root mail.Root, name string) (*int, error) {
	count := 0
	if root.Initialized() {
		ids, err := root.Pending(name)
		if err != nil {
			return nil, err
		}
		count = len(ids)
	}
	return &count, nil
}

// Running reports whether the role's session runs now (its lock is held by a run).
func Running(p *project.Project, name string) bool { return state.Locked(p.RoleFiles(name)) }
