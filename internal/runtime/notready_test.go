package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/state"
)

// Issue #182: a role that runs but gets no notification says why, and doctor flags it
// once the grace after its start has passed.
func TestNotReadyRoleSaysWhy(t *testing.T) {
	f := newFixture(t)
	lock, err := state.RoleLock(f.files)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	role := f.p.Config.Roles["lead"]
	role.Guide = ""
	f.p.Config.Roles["lead"] = role
	f.state(t, map[string]any{"status": "running", "captured_at": nil, "session_id": nil})
	reason := func() string {
		t.Helper()
		if n := SessionState(f.p, role).NotReady; n != nil {
			return n.Reason
		}
		return ""
	}
	if got := reason(); got != HookNotRun {
		t.Fatalf("before the hook: %q", got)
	}
	if check := roleCheck(t, f, "lead"); check.Status != doctor.Healthy {
		t.Fatalf("flagged while starting: %+v", check)
	}

	// The hook of another run is refused, and says so.
	if _, err := f.capture(t, f.event(nil), "other-run", "lead"); err == nil {
		t.Fatal("a stale hook was accepted")
	}
	n := SessionState(f.p, role).NotReady
	if n == nil || n.Reason != HookRefused || !strings.Contains(n.Detail, "stale launch hook") {
		t.Fatalf("after a refusal: %+v", n)
	}
	started := time.Now().Add(-2 * time.Minute)
	if err := os.Chtimes(f.files.State(), started, started); err != nil {
		t.Fatal(err)
	}
	check := roleCheck(t, f, "lead")
	if check.Status != doctor.Degraded || !strings.Contains(check.Reason, "refused") || !strings.Contains(check.NextAction, "orai lead") {
		t.Fatalf("doctor: %+v", check)
	}

	// The refusal of an earlier run is not this one's.
	later := time.Now().Add(time.Second)
	if err := os.Chtimes(f.files.State(), later, later); err != nil {
		t.Fatal(err)
	}
	if got := reason(); got != HookNotRun {
		t.Fatalf("a new run: %q", got)
	}

	// Captured: the refusal is cleared, and the notifier is what is waited for.
	if _, err := f.capture(t, f.event(nil), "run-one", "lead"); err != nil {
		t.Fatal(err)
	}
	if hook, _ := state.ReadJSON(f.files.Hook()); hook["refused_at"] != nil || hook["ran_at"] == nil {
		t.Fatalf("hook record: %v", hook)
	}
	if got := reason(); got != NotifierWaiting {
		t.Fatalf("captured: %q", got)
	}
	deliver := func(ready bool, failure any) {
		t.Helper()
		if err := state.WriteJSON(f.files.CodexDelivery(), map[string]any{"nonce": "run-one", "ready": ready, "last_error": failure}); err != nil {
			t.Fatal(err)
		}
	}
	deliver(false, "queue failed")
	if n := SessionState(f.p, role).NotReady; n == nil || n.Reason != DeliveryFailed || n.Detail != "queue failed" {
		t.Fatalf("failed: %+v", n)
	}
	deliver(true, nil)
	if got := reason(); got != "" {
		t.Fatalf("ready: %q", got)
	}
}

// A channel Claude Code drops is never ready: status names the variable, and doctor says
// so at once, not after the grace.
func TestADroppedChannelIsNotReadyAtOnce(t *testing.T) {
	f := newFixture(t)
	role := f.p.Config.Roles["lead"]
	role.Guide, role.Provider = "", "claude"
	f.p.Config.Roles["lead"] = role
	lock, err := state.RoleLock(f.files)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	transcript := filepath.Join(f.p.Root, "transcript.jsonl")
	if err := os.WriteFile(transcript, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.state(t, map[string]any{"provider": "claude", "status": "running", "captured_at": 1.0, "transcript": transcript})
	if err := state.WriteJSON(f.files.ClaudeChannel(), map[string]any{"nonce": "run-one", "ready": false,
		"last_error": nil, "off_by": "DO_NOT_TRACK"}); err != nil {
		t.Fatal(err)
	}
	item := SessionState(f.p, role)
	if item.DeliveryReady || item.NotReady == nil || item.NotReady.Reason != ChannelOff || !item.NotReady.Lasting(time.Now()) {
		t.Fatalf("%+v", item.NotReady)
	}
	var out strings.Builder
	if err := StatusRole(f.p, "lead", &out); err != nil || !strings.Contains(out.String(), "준비 안 됨 · Claude Code가 알림을 받지 않음: DO_NOT_TRACK") {
		t.Fatalf("status: %v\n%s", err, out.String())
	}
	check := roleCheck(t, f, "lead")
	if check.Status != doctor.Degraded || !strings.Contains(check.Reason, "DO_NOT_TRACK") || !strings.Contains(check.NextAction, "without DO_NOT_TRACK") {
		t.Fatalf("doctor: %+v", check)
	}
}
