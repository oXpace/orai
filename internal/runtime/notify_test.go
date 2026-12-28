package runtime

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

// Contract tests for keep-one-notifier-per-role (openspec role-sessions: status, doctor).

// runningDev is the claude role "dev" of the fixture, running and captured, with two
// unread messages; it returns their IDs.
func runningDev(t *testing.T, f fixture) []string {
	t.Helper()
	files := f.p.RoleFiles("dev")
	lock, err := state.RoleLock(files)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lock.Close() })
	if err := os.MkdirAll(filepath.Join(f.p.Root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.p.Root, "docs", "dev.md"), []byte("# dev\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	transcript := filepath.Join(f.p.Root, "dev.jsonl")
	if err := os.WriteFile(transcript, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := state.WriteJSON(files.State(), map[string]any{"provider": "claude", "cwd": f.p.Root, "nonce": "n1",
		"status": "running", "session_id": sid, "captured_at": 1.0, "transcript": transcript}); err != nil {
		t.Fatal(err)
	}
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for range 2 {
		sent, err := root.Send("lead", []string{"dev"}, "hello", mail.SendOptions{})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, sent.ID)
	}
	return ids
}

func channelState(t *testing.T, f fixture, notified map[string]any) {
	t.Helper()
	value := map[string]any{"nonce": "n1", "pid": 1, "ready": true, "last_error": nil}
	if notified != nil {
		value["notified"] = notified
	}
	if err := state.WriteJSON(f.p.RoleFiles("dev").ClaudeChannel(), value); err != nil {
		t.Fatal(err)
	}
}

func devTable(t *testing.T, f fixture) string {
	t.Helper()
	var out bytes.Buffer
	if err := StatusRole(f.p, "dev", &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func devJSON(t *testing.T, f fixture) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := StatusOf(f.p, "dev", &out); err != nil {
		t.Fatal(err)
	}
	var list []map[string]any
	if err := json.Unmarshal(out.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	return list[0]
}

// Scenario: 알렸지만 받지 않았다 / status JSON의 호환
func TestStatusShowsMessagesAnnouncedButNotReceived(t *testing.T) {
	f := newFixture(t)
	ids := runningDev(t, f)
	channelState(t, f, nil)
	before := devJSON(t, f)
	if before["delivery_ready"] != true || before["notified_pending"] != nil || before["standby_channels"] != nil {
		t.Fatalf("no record yet: %v", before)
	}
	twelve := float64(time.Now().Add(-12 * time.Minute).Unix())
	channelState(t, f, map[string]any{ids[0]: twelve, ids[1]: float64(time.Now().Unix()), "received-already": 1.0})
	if got := devTable(t, f); !strings.Contains(got, "  알림    준비됨 · 알렸지만 받지 않음 2건 (가장 오래된 것 12분 전)\n") {
		t.Fatalf("table:\n%s", got)
	}
	after := devJSON(t, f)
	if after["notified_pending"] != 2.0 || after["oldest_notified_at"] != twelve || after["delivery_ready"] != true {
		t.Fatalf("json: %v", after)
	}
	for key := range before {
		if _, ok := after[key]; !ok {
			t.Fatalf("lost field %s", key)
		}
	}
}

// Scenario: 같은 역할의 채널이 둘이다
func TestStatusShowsStandbyChannelsAndIsNotReady(t *testing.T) {
	f := newFixture(t)
	runningDev(t, f)
	channelState(t, f, nil)
	alive := map[int]bool{4242: true}
	old := channelProcess
	channelProcess = func(pid int) bool { return alive[pid] }
	t.Cleanup(func() { channelProcess = old })
	if err := state.WriteJSON(f.p.RoleFiles("dev").ChannelStandby(), map[string]any{
		"4242/n1": map[string]any{"pid": 4242, "nonce": "n1", "since": 1.0},
		"999/n0":  map[string]any{"pid": 999, "nonce": "n0", "since": 1.0}, // gone
	}); err != nil {
		t.Fatal(err)
	}
	got := devTable(t, f)
	if !strings.Contains(got, "  알림    준비 안 됨 · 같은 역할의 채널 1개 대기 (pid 4242)\n") {
		t.Fatalf("table:\n%s", got)
	}
	item := devJSON(t, f)
	if item["delivery_ready"] != false || len(item["standby_channels"].([]any)) != 1 {
		t.Fatalf("json: %v", item)
	}
	check := roleCheck(t, f, "dev")
	if check.Status != doctor.Degraded || !strings.Contains(check.NextAction, "orai dev") {
		t.Fatalf("doctor: %+v", check)
	}
}

// Scenario: doctor의 오래된 알림
func TestDoctorFlagsAnAnnouncementLeftUnreceived(t *testing.T) {
	f := newFixture(t)
	ids := runningDev(t, f)
	channelState(t, f, map[string]any{ids[0]: float64(time.Now().Add(-5 * time.Minute).Unix())})
	if check := roleCheck(t, f, "dev"); check.Status != doctor.Healthy {
		t.Fatalf("five minutes: %+v", check)
	}
	channelState(t, f, map[string]any{ids[0]: float64(time.Now().Add(-11 * time.Minute).Unix())})
	check := roleCheck(t, f, "dev")
	if check.Status != doctor.Degraded || !strings.Contains(check.NextAction, "orai inbox") ||
		!strings.Contains(check.NextAction, "dialog") {
		t.Fatalf("eleven minutes: %+v", check)
	}
}

func roleCheck(t *testing.T, f fixture, name string) doctor.Check {
	t.Helper()
	for _, c := range Diagnose(f.p) {
		if c.Component == "role."+name {
			return c
		}
	}
	t.Fatalf("no role.%s check", name)
	return doctor.Check{}
}

// Scenario: Ctrl+Z로 일시정지한 역할 (#99)
func TestStatusAndDoctorTellASuspendedRole(t *testing.T) {
	f := newFixture(t)
	runningDev(t, f)
	channelState(t, f, nil)
	files := f.p.RoleFiles("dev")
	current, _ := state.ReadJSON(files.State())
	current["owner_pid"] = 4343
	if err := state.WriteJSON(files.State(), current); err != nil {
		t.Fatal(err)
	}
	old := ProcessStopped
	stopped := map[int]bool{4343: true}
	ProcessStopped = func(pid int) bool { return stopped[pid] }
	t.Cleanup(func() { ProcessStopped = old })
	got := devTable(t, f)
	if !strings.Contains(got, "  상태    일시정지") || !strings.Contains(got, "fg") || strings.Contains(got, "준비됨") {
		t.Fatalf("table:\n%s", got)
	}
	if item := devJSON(t, f); item["suspended"] != true || item["delivery_ready"] != false || item["running"] != true {
		t.Fatalf("json: %v", item)
	}
	check := roleCheck(t, f, "dev")
	if check.Status != doctor.Degraded || !strings.Contains(check.NextAction, "fg") {
		t.Fatalf("doctor: %+v", check)
	}
	stopped[4343] = false
	if item := devJSON(t, f); item["suspended"] != nil || item["delivery_ready"] != true {
		t.Fatalf("resumed: %v", item)
	}
}

// ProcessStopped reads the real process state: a process stopped with SIGSTOP is T.
func TestProcessStoppedReadsAStoppedProcess(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	if ProcessStopped(cmd.Process.Pid) {
		t.Fatal("running process reported stopped")
	}
	if err := cmd.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !ProcessStopped(cmd.Process.Pid) {
		if time.Now().After(deadline) {
			t.Fatal("stopped process not reported")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if ProcessStopped(999999) {
		t.Fatal("missing process reported stopped")
	}
}

// Contract tests for show-cut-claude-turns (openspec role-sessions).

func devHook(t *testing.T, f fixture, event map[string]string) {
	t.Helper()
	t.Setenv("ORAI_ROLE", "dev")
	t.Setenv("ORAI_RUN_NONCE", "n1")
	value := map[string]string{"cwd": f.p.Root, "session_id": sid}
	for k, v := range event {
		value[k] = v
	}
	data, _ := json.Marshal(value)
	var out bytes.Buffer
	if err := Capture(f.p, bytes.NewReader(data), &out); err != nil || out.Len() != 0 {
		t.Fatalf("%v: out %q err %v", event, out.String(), err)
	}
}

// Scenario: 사람이 Esc로 끊었다 / 다음 턴이 정상으로 끝났다 / API 오류
func TestStatusShowsACutClaudeTurnUntilTheNextTurnEnds(t *testing.T) {
	f := newFixture(t)
	runningDev(t, f)
	channelState(t, f, nil)
	devHook(t, f, map[string]string{"hook_event_name": "Interrupt", "source": "user", "reason": "stop", "via": "terminal"})
	if got := devTable(t, f); !strings.Contains(got, "마지막 턴 끊김 (user, stop, terminal · ") {
		t.Fatalf("table:\n%s", got)
	}
	cut, _ := devJSON(t, f)["turn_cut"].(map[string]any)
	if cut["event"] != "Interrupt" || cut["source"] != "user" || cut["via"] != "terminal" {
		t.Fatalf("json: %v", cut)
	}
	devHook(t, f, map[string]string{"hook_event_name": "Stop"})
	if got := devTable(t, f); strings.Contains(got, "마지막 턴") || devJSON(t, f)["turn_cut"] != nil {
		t.Fatalf("the next turn ended normally:\n%s", got)
	}
	devHook(t, f, map[string]string{"hook_event_name": "StopFailure", "error": "server_error"})
	if got := devTable(t, f); !strings.Contains(got, "마지막 턴 실패 (server_error · ") {
		t.Fatalf("table:\n%s", got)
	}
}

// Scenario: Codex 역할을 Esc로 끊었다 (the input as Codex 0.180.0 sends it: no source, reason or via)
func TestStatusShowsACutCodexTurn(t *testing.T) {
	f := newFixture(t)
	f.state(t, map[string]any{"status": "running", "session_id": sid, "captured_at": 1.0})
	lock, err := state.RoleLock(f.files)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	hook := func(name, session string) {
		t.Helper()
		if out, err := f.capture(t, f.event(map[string]string{"hook_event_name": name, "session_id": session, "turn_id": "t1"}), "run-one", "lead"); err != nil || out != "" {
			t.Fatalf("%s: %q %v", name, out, err)
		}
	}
	shown := func() *TurnCut { return roleStatus(f.p, f.p.Config.Roles["lead"], false).TurnCut }
	hook("Interrupt", otherSID)
	if cut := shown(); cut != nil {
		t.Fatalf("another conversation's: %+v", cut)
	}
	hook("Interrupt", sid)
	if cut := shown(); cut == nil || cut.Event != "Interrupt" || cut.Source != "" {
		t.Fatalf("cut: %+v", cut)
	}
	hook("Stop", sid)
	if cut := shown(); cut != nil {
		t.Fatalf("the next turn ended normally: %+v", cut)
	}
}

// Scenario: 다른 세션의 기록 (and hooks of other runs, subagents and sessions change nothing)
func TestCutTurnsOfOtherSessionsAreIgnored(t *testing.T) {
	f := newFixture(t)
	runningDev(t, f)
	channelState(t, f, nil)
	devHook(t, f, map[string]string{"hook_event_name": "Interrupt", "source": "user", "session_id": otherSID})
	devHook(t, f, map[string]string{"hook_event_name": "Interrupt", "source": "user", "agent_id": "a1"})
	t.Setenv("ORAI_RUN_NONCE", "old-run")
	if err := Capture(f.p, strings.NewReader(`{"hook_event_name":"StopFailure","session_id":"`+sid+`"}`), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f.p.RoleFiles("dev").Turn()); !os.IsNotExist(err) {
		t.Fatalf("recorded: %v", err)
	}
	// A record of the session before /clear is not shown.
	devHook(t, f, map[string]string{"hook_event_name": "Interrupt", "source": "user"})
	st, _ := state.ReadJSON(f.p.RoleFiles("dev").State())
	st["session_id"] = otherSID
	if err := state.WriteJSON(f.p.RoleFiles("dev").State(), st); err != nil {
		t.Fatal(err)
	}
	if got := devTable(t, f); strings.Contains(got, "마지막 턴") {
		t.Fatalf("table:\n%s", got)
	}
}
