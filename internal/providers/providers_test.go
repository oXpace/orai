package providers

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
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
	if len(h.calls) != 1 || h.calls[0] != "오라이: 새 메시지 1건 (기타 1)\n기타 IDs: message-one" {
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

func TestCodexArgsCarryNoDeprecatedOverrides(t *testing.T) {
	role := config.Role{Name: "lead", Provider: "codex", Effort: "medium", Model: "m"}
	args := CodexArgs(role, "sid", "prompt", "/root")
	if strings.Join(args, " ") != "codex resume sid --no-daemon --model m prompt" {
		t.Fatalf("args %q", args)
	}
	for _, a := range args {
		if a == "-c" || a == "--config" || a == "-p" || a == "--profile" {
			t.Fatalf("a deprecated override: %q", args)
		}
	}
}

// Codex 0.178.0+ restores a resumed thread's saved workspace roots and stops before
// resuming when it cannot confirm a passed --add-dir, so only a new conversation adds it.
func TestCodexAddsTheProjectFolderOnlyToANewConversation(t *testing.T) {
	role := config.Role{Name: "dev", Provider: "codex"}
	if got := strings.Join(CodexArgs(role, "", "prompt", "/root"), " "); got != "codex --no-daemon --add-dir /root prompt" {
		t.Fatalf("new conversation %q", got)
	}
	for _, a := range CodexArgs(role, "sid", "prompt", "/root") {
		if a == "--add-dir" {
			t.Fatal("a resume must not pass --add-dir")
		}
	}
}

// Codex's shared daemon runs hooks and commands with the environment of the run that
// started it and outlives it, so every role runs its own server.
func TestCodexRolesRunWithoutTheSharedDaemon(t *testing.T) {
	role := config.Role{Name: "dev", Provider: "codex"}
	for _, sid := range []string{"", "sid"} {
		if !slices.Contains(CodexArgs(role, sid, "prompt", "/root"), "--no-daemon") {
			t.Fatalf("session %q runs on the shared daemon", sid)
		}
	}
}

func TestMergeCodexConfigKeepsTheUsersLines(t *testing.T) {
	user := "developer_instructions = \"keep\"\n\n[mcp_servers.penpot]\ncommand = \"sh\"\n\n[[skills.config]]\npath = \"x\"\nenabled = false\n"
	s := CodexSettings{Effort: "high", Hook: "hook cmd", Servers: map[string]map[string]any{
		"codegraph": {"command": "codegraph", "args": []any{"serve", "--mcp"}, "env": map[string]any{"CODEGRAPH_TELEMETRY": "0"}},
		"penpot":    {"command": "other"},
	}}
	out, notes, err := MergeCodexConfig(user, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"model_reasoning_effort = \"high\"", "[[hooks.SessionStart]]", `matcher = "startup|resume|compact|clear"`,
		`command = "hook cmd"`, `statusMessage = "Orai session context"`,
		"[[hooks.Interrupt]]", "[[hooks.Stop]]", `statusMessage = "Orai turn record"`, "[mcp_servers.codegraph]", `args = ["serve", "--mcp"]`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if !strings.Contains(out, user) || strings.Count(out, "[mcp_servers.penpot]") != 1 || len(notes) != 1 || !strings.Contains(notes[0], "penpot") {
		t.Fatalf("the user's lines changed or the clash went unnoticed:\n%s\n%v", out, notes)
	}
	again, _, err := MergeCodexConfig(out, s)
	if err != nil || again != out {
		t.Fatalf("merging twice changed it:\n%s", again)
	}
	back, _, err := MergeCodexConfig(out, CodexSettings{})
	if err != nil || back != user {
		t.Fatalf("removing Orai's settings did not give the user's file back:\n%q\n%q", back, user)
	}
	if _, notes, _ := MergeCodexConfig("model_reasoning_effort = \"low\"\n", CodexSettings{Effort: "high"}); len(notes) != 1 {
		t.Fatalf("the user's own effort must win and be noted: %v", notes)
	}
	if _, _, err := MergeCodexConfig("not = [toml", s); err == nil {
		t.Fatal("an unreadable file was merged")
	}
	if _, _, err := MergeCodexConfig("[hooks]\nSessionStart = []\n", s); err == nil {
		t.Fatal("a clash with the user's hooks table must be an error, not a broken file")
	}
}

// openspec role-sessions "같은 실행에서 clear한다": both providers call the hook on clear.
func TestSessionStartHookRunsOnClear(t *testing.T) {
	const want = "startup|resume|compact|clear"
	role := config.Role{Name: "lead"}
	codex, _, err := MergeCodexConfig("", CodexSettings{Hook: "hook cmd"})
	if err != nil || !strings.Contains(codex, `matcher = "`+want+`"`) {
		t.Fatalf("codex %q %v", codex, err)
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
	n.Header = func(id string) mail.Head {
		reads[id]++
		if id == "p" {
			return mail.Head{Kind: "status", Notify: mail.NotifyPassive}
		}
		return mail.Head{Kind: "question"}
	}
	n.Step()
	n.Step()
	if len(h.calls) != 0 {
		t.Fatalf("a passive message alone notified: %q", h.calls)
	}
	n.Step()
	if len(h.calls) != 1 || h.calls[0] != "오라이: 새 메시지 2건 (요청 1, 상태·답 1)\n요청 IDs: w\n상태·답 IDs: p" {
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
		Header:  func(string) mail.Header { return mail.Header{From: "dev"} },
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
	ReRingAfter = 400 * time.Millisecond // wide enough that two Steps under -race load fall inside it
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"a", "b"}, {"a", "b"}, {"a"}, {"a"}, {"a"}}
	n := h.notifier()
	n.Step() // a, b announced
	n.Step() // too soon: nothing
	if len(h.calls) != 1 {
		t.Fatalf("calls before the delay: %q", h.calls)
	}
	time.Sleep(450 * time.Millisecond)
	n.Step() // b was received meanwhile; a rings once more
	n.Step()
	time.Sleep(450 * time.Millisecond)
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

// Scenario: 사람이 Esc로 끊었다 (Claude settings carry the turn hooks)
func TestClaudeSettingsCarryTheTurnHooks(t *testing.T) {
	args, _ := ClaudeArgs(config.Role{Name: "dev"}, "", "id", "prompt", "hook cmd", "/root", nil, "p/dev", []string{"orai", "_channel"})
	var settings struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string } `json:"hooks"`
		} `json:"hooks"`
	}
	for i, a := range args {
		if a == "--settings" {
			if err := json.Unmarshal([]byte(args[i+1]), &settings); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, event := range []string{"SessionStart", "Interrupt", "StopFailure", "Stop"} {
		if h := settings.Hooks[event]; len(h) != 1 || h[0].Hooks[0].Command != "hook cmd" {
			t.Fatalf("%s: %+v", event, settings.Hooks)
		}
	}
}

func TestCodexQueueReportsFailureAndTimeout(t *testing.T) {
	bin := t.TempDir()
	saved := queueLimit
	t.Cleanup(func() { queueLimit = saved })
	path := bin + string(os.PathListSeparator) + os.Getenv("PATH")
	t.Setenv("PATH", path)
	fake := func(script string) {
		if err := os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	queue := CodexQueue([]string{"PATH=" + path})
	fake("echo no such thread >&2; exit 1")
	if err := queue("t", "m"); err == nil || !strings.Contains(err.Error(), "no such thread") {
		t.Fatal(err)
	}
	fake("sleep 5")
	queueLimit = 200 * time.Millisecond
	if err := queue("t", "m"); err == nil || err.Error() != "codex queue timed out" {
		t.Fatal(err)
	}
}
