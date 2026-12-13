package providers

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/state"
)

const sid = "ed936671-e8a5-4d6d-a38f-c5bcc152ab10"

type harness struct {
	files   state.RoleFiles
	pending [][]string
	queue   []error
	calls   []string
}

func newHarness(t *testing.T, captured bool, nonce string) *harness {
	h := &harness{files: state.RoleFiles{Dir: t.TempDir(), Role: "lead"}}
	value := map[string]any{"nonce": nonce, "session_id": sid, "captured_at": nil}
	if captured {
		value["captured_at"] = 1.0
	}
	if err := state.WriteJSON(h.files.State(), value); err != nil {
		t.Fatal(err)
	}
	return h
}

func (h *harness) notifier() *CodexNotifier {
	return &CodexNotifier{Files: h.files, Nonce: "run-one",
		Pending: func() ([]string, error) {
			if len(h.pending) == 0 {
				return nil, nil
			}
			next := h.pending[0]
			h.pending = h.pending[1:]
			return next, nil
		},
		Queue: func(thread, message string) error {
			if thread != sid {
				return errors.New("wrong thread " + thread)
			}
			h.calls = append(h.calls, message)
			if len(h.queue) > 0 {
				err := h.queue[0]
				h.queue = h.queue[1:]
				return err
			}
			return nil
		}}
}

func delivery(t *testing.T, h *harness) map[string]any {
	value, err := state.ReadJSON(h.files.CodexDelivery())
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestQueueNotifiesExactSessionWithoutRepeating(t *testing.T) {
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"message-one"}, {"message-one"}}
	n := h.notifier()
	n.Step()
	n.Step()
	if len(h.calls) != 1 || h.calls[0] != "오라이: 새 메시지\nIDs: message-one" {
		t.Fatalf("calls %q", h.calls)
	}
	if delivery(t, h)["ready"] != true {
		t.Fatal("not ready")
	}
}

func TestQueueOnlyNewIDsAndRetriesFailedDelivery(t *testing.T) {
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"a"}, {"a"}, {"a", "b"}, {"a", "b"}, {}, {"c"}}
	h.queue = []error{errors.New("offline")}
	n := h.notifier()
	for range 6 {
		n.Step()
	}
	want := []string{"IDs: a", "IDs: a", "IDs: b", "IDs: c"}
	if len(h.calls) != len(want) {
		t.Fatalf("calls %q", h.calls)
	}
	for i, suffix := range want {
		if !strings.HasSuffix(h.calls[i], suffix) || strings.Contains(h.calls[i], "AGENTS") {
			t.Fatalf("call %d %q", i, h.calls[i])
		}
	}
	if delivery(t, h)["ready"] != true {
		t.Fatal("not ready after recovery")
	}
}

func TestQueueWaitsForMatchingCapture(t *testing.T) {
	for _, tc := range []struct {
		captured bool
		nonce    string
	}{{true, "old-run"}, {false, "run-one"}} {
		h := newHarness(t, tc.captured, tc.nonce)
		h.pending = [][]string{{"x"}}
		h.notifier().Step()
		if len(h.calls) != 0 || len(h.pending) != 1 {
			t.Fatalf("%+v: delivered before capture", tc)
		}
	}
}

func TestQueueFailureReportsErrorAndKeepsMailForRetry(t *testing.T) {
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"m"}}
	h.queue = []error{errors.New("queue unavailable")}
	h.notifier().Step()
	d := delivery(t, h)
	if d["ready"] != false || d["last_error"] != "queue unavailable" {
		t.Fatalf("delivery %v", d)
	}
}

func TestCodexArgsInjectHookAndServers(t *testing.T) {
	role := config.Role{Name: "lead", Provider: "codex", Effort: "medium"}
	args := CodexArgs(role, "", "prompt", "hook cmd", "/root", map[string]map[string]any{"shelf-x": {"url": "u"}})
	joined := strings.Join(args, "\n")
	for _, want := range []string{`model_reasoning_effort="medium"`, `hooks.SessionStart=[{"hooks" = [{"command" = "hook cmd"`,
		`mcp_servers.shelf-x={"url" = "u"}`, "--add-dir\n/root\nprompt"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %v", want, args)
		}
	}
}

// openspec role-sessions "같은 실행에서 clear한다": both providers call the hook on clear.
func TestSessionStartHookRunsOnClear(t *testing.T) {
	const want = "startup|resume|compact|clear"
	role := config.Role{Name: "lead"}
	codex := CodexArgs(role, "", "prompt", "hook cmd", "/root", nil)
	if !strings.Contains(strings.Join(codex, "\n"), `"matcher" = "`+want+`"`) {
		t.Fatalf("codex %v", codex)
	}
	claude, _ := ClaudeArgs(role, "", "id", "prompt", "hook cmd", "/root", nil, "p/lead", []string{"orai", "_channel"})
	if !strings.Contains(strings.Join(claude, "\n"), `"matcher":"`+want+`"`) {
		t.Fatalf("claude %v", claude)
	}
}

// Scenario: 알린 뒤 받지 않았다 / 받은 뒤 (Codex)
func TestCodexNotifierRecordsWhatItQueued(t *testing.T) {
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"a", "b"}, {"b"}}
	n := h.notifier()
	n.Step()
	first := delivery(t, h)
	notified, _ := first["notified"].(map[string]any)
	if len(notified) != 2 || notified["a"] == nil || first["last_notified_at"] == nil {
		t.Fatalf("after queueing: %v", first)
	}
	if records, _, _ := ReadLedger(h.files, "a"); len(records) != 1 || records[0].Provider != "codex" || records[0].Nonce != "run-one" {
		t.Fatalf("ledger %+v", records)
	}
	n.Step()
	second := delivery(t, h)
	notified, _ = second["notified"].(map[string]any)
	if len(notified) != 1 || notified["b"] != first["notified"].(map[string]any)["b"] {
		t.Fatalf("after a was received: %v", second)
	}
}

// Scenario: 수락 회신만 왔다 / 뒤이어 깨우는 메시지가 왔다 (Codex)
func TestCodexHoldsPassiveMessagesForTheNextNotification(t *testing.T) {
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"p"}, {"p"}, {"p", "w"}}
	n := h.notifier()
	reads := map[string]int{}
	n.Passive = func(id string) bool { reads[id]++; return id == "p" }
	n.Step()
	n.Step()
	if len(h.calls) != 0 {
		t.Fatalf("a passive message alone notified: %q", h.calls)
	}
	n.Step()
	if len(h.calls) != 1 || !strings.Contains(h.calls[0], "IDs: p, w") {
		t.Fatalf("calls %q", h.calls)
	}
	if reads["p"] != 1 {
		t.Fatalf("header of p read %d times", reads["p"])
	}
}

// Scenario: user에게 새 메시지 (Codex): the notifier runs the user notice on each step.
func TestCodexNotifierShowsUserMail(t *testing.T) {
	h := newHarness(t, true, "run-one")
	n := h.notifier()
	var shown []string
	n.UserNotice = &UserNotice{Files: state.RoleFiles{Dir: h.files.Dir, Role: "user"}, Provider: "codex", Nonce: "run-one",
		Pending: func() ([]string, error) { return []string{"u1", "u2"}, nil },
		Sender:  func(string) string { return "dev" },
		Show:    func(title, body string) error { shown = append(shown, body); return nil }}
	n.Step()
	n.Step()
	if len(shown) != 1 || shown[0] != "user에게 새 메시지 2건 (dev)" {
		t.Fatalf("shown %v", shown)
	}
}

// 시나리오: 받지 않은 알림 / 그 사이에 받았다 (Codex)
func TestCodexRingsAnUnreceivedNoticeOnceMore(t *testing.T) {
	saved := ReRingAfter
	t.Cleanup(func() { ReRingAfter = saved })
	ReRingAfter = 30 * time.Millisecond
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"a", "b"}, {"a", "b"}, {"a"}, {"a"}, {"a"}}
	n := h.notifier()
	n.Step() // a, b announced
	n.Step() // too soon: nothing
	if len(h.calls) != 1 {
		t.Fatalf("calls before the delay: %q", h.calls)
	}
	time.Sleep(40 * time.Millisecond)
	n.Step() // b was received meanwhile; a rings once more
	n.Step()
	time.Sleep(40 * time.Millisecond)
	n.Step() // never a third time
	if len(h.calls) != 2 || !strings.Contains(h.calls[1], "IDs: a") || strings.Contains(h.calls[1], "b") {
		t.Fatalf("calls %q", h.calls)
	}
	records, _, _ := ReadLedger(h.files, "a")
	if len(records) != 2 || records[0].ReRing || !records[1].ReRing {
		t.Fatalf("ledger %+v", records)
	}
	if again, _, _ := ReadLedger(h.files, "b"); len(again) != 1 {
		t.Fatalf("b was received and must not ring again: %+v", again)
	}
}

func TestReRingOffAtZero(t *testing.T) {
	saved := ReRingAfter
	t.Cleanup(func() { ReRingAfter = saved })
	ReRingAfter = 0
	var r ReRing
	r.Announced([]string{"a"}, time.Now().Add(-time.Hour))
	if due := r.Due([]string{"a"}, time.Now()); len(due) != 0 {
		t.Fatalf("due %v", due)
	}
}
