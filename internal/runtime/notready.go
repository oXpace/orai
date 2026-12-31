package runtime

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/state"
)

// NotReady is why a running role gets no notification. Detail is the error, where there
// is one; Since is when its run started or, after that, its conversation was recorded.
type NotReady struct {
	Reason string    `json:"reason"`
	Detail string    `json:"detail,omitempty"`
	Since  time.Time `json:"since"`
}

// Reasons of NotReady.
const (
	HookNotRun      = "hook_not_run"     // the SessionStart hook has not answered in this run
	HookRefused     = "hook_refused"     // it answered, and its conversation was not taken
	DeliveryFailed  = "delivery_failed"  // the last notification failed
	NotifierWaiting = "notifier_waiting" // the Codex notifier or Claude channel has not started or said it is ready
	ChannelOff      = "channel_off"      // Claude Code drops the channel; Detail names the variables that make it
)

// NotReadyGrace is how long after its start a role may be not ready without a warning:
// the hook and the channel answer some seconds after the provider opens.
const NotReadyGrace = time.Minute

// Lasting reports whether the role should have been ready by now.
func (n *NotReady) Lasting(now time.Time) bool {
	return n.Reason == ChannelOff || now.Sub(n.Since) >= NotReadyGrace // nothing to wait for
}

// Text is the reason as status and the sending commands show it.
func (n *NotReady) Text() string {
	text := map[string]string{
		HookNotRun:      "hook이 아직 돌지 않음",
		HookRefused:     "hook이 신원 기록을 거부함",
		DeliveryFailed:  "알림 실패",
		NotifierWaiting: "알림 연결이 아직 준비되지 않음",
		ChannelOff:      "Claude Code가 알림을 받지 않음",
	}[n.Reason]
	if n.Detail != "" {
		detail, _, _ := strings.Cut(n.Detail, "\n")
		text += ": " + detail
	}
	return text
}

func notReady(files state.RoleFiles, provider string, current, delivery map[string]any) *NotReady {
	n := &NotReady{Reason: NotifierWaiting, Since: time.Now()}
	// The launch writes the state, and the capture writes it again.
	if info, err := os.Stat(files.State()); err == nil {
		n.Since = info.ModTime()
	}
	thisRun := delivery["nonce"] == current["nonce"]
	switch {
	case thisRun && str(delivery, "off_by") != "":
		n.Reason, n.Detail = ChannelOff, str(delivery, "off_by")
	case thisRun && delivery["last_error"] != nil:
		n.Reason, n.Detail = DeliveryFailed, fmt.Sprint(delivery["last_error"])
	case current["captured_at"] == nil:
		n.Reason = HookNotRun
		hook, _ := state.ReadJSON(files.Hook())
		if at, ok := hook["refused_at"].(float64); ok && !time.Unix(0, int64(at*1e9)).Before(n.Since.Truncate(time.Millisecond)) {
			n.Reason, n.Detail = HookRefused, str(hook, "refused_reason")
		}
	}
	return n
}

// recordRefusal keeps why the hook's conversation was not taken, beside the last hook run
// that was. The next capture clears it.
func recordRefusal(files state.RoleFiles, nonce string, reason error, now time.Time) {
	value, _ := state.ReadJSON(files.Hook())
	if value == nil {
		value = map[string]any{}
	}
	value["refused_at"], value["refused_reason"], value["refused_nonce"] = float64(now.UnixNano())/1e9, reason.Error(), nonce
	_ = state.WriteJSON(files.Hook(), value)
}

// notReadyAdvice is what the user does about n in the role's terminal.
func notReadyAdvice(name, provider string, n *NotReady) string {
	reopen := fmt.Sprintf("quit it and open it again with `orai %s`", name)
	switch {
	case n.Reason == HookNotRun && provider == "codex":
		return fmt.Sprintf("In the %s terminal, trust Orai's SessionStart hook in /hooks and send a first message; if that does not help, %s", name, reopen)
	case n.Reason == ChannelOff:
		return fmt.Sprintf("To get notifications, quit %s and open it with `orai %s` without %s (shell, mise environment, or `env` in Claude Code's settings); as it is, have it run `orai inbox`",
			name, name, n.Detail)
	case n.Reason == NotifierWaiting && provider == "claude":
		return fmt.Sprintf("In the %s terminal, check in /mcp that the orai channel is connected; if that does not help, %s", name, reopen)
	}
	return fmt.Sprintf("In the %s terminal, %s", name, reopen)
}
