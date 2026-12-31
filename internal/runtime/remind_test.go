package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/work"
)

type reminding struct {
	fixture
	root mail.Root
}

func newReminding(t *testing.T) reminding {
	t.Helper()
	f := newFixture(t)
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	f.state(t, map[string]any{"status": "running", "captured_at": 1.0})
	saved := remindLimit
	remindLimit = 10 * time.Second // a busy test machine is not what is tested
	t.Cleanup(func() { remindLimit = saved })
	return reminding{f, root}
}

func (r reminding) send(t *testing.T, kind, thread, body string, labels ...string) string {
	t.Helper()
	sent, err := r.root.Send("dev", []string{"lead"}, body, mail.SendOptions{Kind: kind, Thread: thread, Labels: labels})
	if err != nil {
		t.Fatal(err)
	}
	return sent.ID
}

func (r reminding) open(t *testing.T) {
	t.Helper()
	if _, err := r.root.Drain("lead", 0, false); err != nil {
		t.Fatal(err)
	}
}

// stop runs the Stop hook and returns the reason it keeps the turn going, "" for none.
func (r reminding) stop(t *testing.T, changes map[string]any) string {
	t.Helper()
	event := map[string]any{"hook_event_name": "Stop", "cwd": r.p.Root, "session_id": sid, "stop_hook_active": false}
	for k, v := range changes {
		event[k] = v
	}
	data, _ := json.Marshal(event)
	out, err := r.capture(t, string(data), "run-one", "lead")
	if err != nil {
		t.Fatal(err)
	}
	if out == "" {
		return ""
	}
	var answer struct{ Decision, Reason string }
	if err := json.Unmarshal([]byte(out), &answer); err != nil || answer.Decision != "block" || answer.Reason == "" {
		t.Fatalf("%v: %q", err, out)
	}
	return answer.Reason
}

// 시나리오: 열어 보고 답하지 않았다 / 같은 요청은 한 번 / 이어진 턴
func TestATurnThatLeavesARequestUnansweredGoesOnOnce(t *testing.T) {
	r := newReminding(t)
	id := r.send(t, "question", "q/1", "비밀스러운 질문")
	if got := r.stop(t, nil); got != "" {
		t.Fatalf("an unread message is the notice's: %q", got)
	}
	r.open(t)
	if got := r.stop(t, map[string]any{"stop_hook_active": true}); got != "" {
		t.Fatalf("a turn already kept going: %q", got)
	}
	got := r.stop(t, nil)
	for _, want := range []string{"요청 1건", "사용자의 승인이 아니다", "질문 " + mail.ShortID(id) + " (dev, 1분 전)",
		"`orai reply " + mail.ShortID(id) + " '<답>'`", "--kind status`"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if strings.Contains(got, "비밀스러운") {
		t.Errorf("the body is in the reminder: %q", got)
	}
	// Once ever: also for a new run and conversation of the role.
	r.state(t, map[string]any{"status": "running", "captured_at": 1.0, "session_id": otherSID})
	if got := r.stop(t, map[string]any{"session_id": otherSID}); got != "" {
		t.Fatalf("named twice: %q", got)
	}
	// Answered: it leaves the record.
	if _, err := r.root.Reply("lead", id, "답", "answer"); err != nil {
		t.Fatal(err)
	}
	r.stop(t, map[string]any{"session_id": otherSID})
	if _, err := os.Stat(r.files.Reminded()); !os.IsNotExist(err) {
		t.Fatalf("the record of a closed request stays: %v", err)
	}
}

// 시나리오: 여러 건 — three by name, all of them recorded.
func TestTheReminderNamesThreeAndCountsTheRest(t *testing.T) {
	r := newReminding(t)
	r.send(t, "todo", "todo/a", "todo: a\n\n조건")
	r.send(t, "review_request", "change/x", "change: x commit: abc1234")
	r.send(t, "decision", "decision/db", "어느 쪽?")
	r.send(t, "question", "q/1", "왜?")
	r.send(t, "question", "q/2", "왜?")
	r.open(t)
	got := r.stop(t, nil)
	if strings.Count(got, "\n- ") != 4 || !strings.Contains(got, "외 2건: `orai inbox --open`") ||
		!strings.Contains(got, "orai todo accept ") || !strings.Contains(got, "orai review approve ") || !strings.Contains(got, "'<결정>'") {
		t.Fatalf("%s", got)
	}
	if got := r.stop(t, nil); got != "" {
		t.Fatalf("the rest came later: %q", got)
	}
}

// 시나리오: 대상이 아닌 요청
func TestRequestsThatAreNotReminded(t *testing.T) {
	r := newReminding(t)
	reply := func(thread, kind string) {
		id := r.send(t, "question", thread, "왜?")
		if _, err := r.root.Reply("lead", id, "본다", kind); err != nil {
			t.Fatal(err)
		}
	}
	reply("q/progress", "status")
	reply("q/back", "question")
	for _, action := range []string{"accept", "block"} {
		id := r.send(t, "todo", "todo/"+action, "todo: "+action)
		r.open(t)
		if _, err := work.Answer(r.root, "lead", id, action, "이유"); err != nil {
			t.Fatal(err)
		}
	}
	for _, label := range []string{"pinned", "standing-order", work.HandoffLabel} {
		r.send(t, "todo", "todo/"+label, "todo: "+label, label)
	}
	r.send(t, "status", "s/1", "참고")
	if _, err := r.root.Send("lead", []string{"lead"}, "todo: mine", mail.SendOptions{Kind: "todo", Thread: "todo/mine"}); err != nil {
		t.Fatal(err)
	}
	closed := r.send(t, "question", "q/closed", "왜?")
	if err := work.MarkClosed(strings.TrimSuffix(r.p.StateDir(), "/")+"/open-requests/lead.json", closed, time.Now()); err != nil {
		t.Fatal(err)
	}
	r.open(t)
	if got := r.stop(t, nil); got != "" {
		t.Fatalf("%s", got)
	}
	r.send(t, "question", "q/old", "왜?")
	r.open(t)
	saved := Now
	t.Cleanup(func() { Now = saved })
	Now = func() time.Time { return time.Now().Add(15 * 24 * time.Hour) }
	if got := r.stop(t, nil); got != "" {
		t.Fatalf("older than 14 days: %s", got)
	}
}

// 시나리오: 끝낼 수 없게 하지 않는다 — another conversation, a subagent, an unreadable or
// unwritable record, a slow mailbox.
func TestTheTurnEndsWhenTheReminderCannotBeSure(t *testing.T) {
	r := newReminding(t)
	r.send(t, "question", "q/1", "왜?")
	r.open(t)
	if got := r.stop(t, map[string]any{"session_id": otherSID}); got != "" {
		t.Fatalf("another conversation: %q", got)
	}
	if got := r.stop(t, map[string]any{"agent_id": "a1"}); got != "" {
		t.Fatalf("a subagent: %q", got)
	}
	read := openedRequests
	release := make(chan struct{})
	t.Cleanup(func() { openedRequests = read })
	openedRequests = func(p *project.Project, role string) ([]work.Request, error) { <-release; return nil, nil }
	remindLimit = 50 * time.Millisecond
	if got := r.stop(t, nil); got != "" {
		t.Fatalf("a slow mailbox: %q", got)
	}
	close(release)
	openedRequests, remindLimit = read, 10*time.Second
	if err := os.WriteFile(r.files.Reminded(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := r.stop(t, nil); got != "" {
		t.Fatalf("an unreadable record: %q", got)
	}
	if err := os.Remove(r.files.Reminded()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(r.files.Dir, 0o500); err != nil {
		t.Fatal(err)
	}
	got := r.stop(t, nil)
	if err := os.Chmod(r.files.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("an unwritable record: %q", got)
	}
	if got := r.stop(t, nil); got == "" {
		t.Fatal("nothing was in the way, and nothing was said")
	}
	if value, err := state.ReadJSON(r.files.Reminded()); err != nil || len(value) != 1 {
		t.Fatal(fmt.Sprint(value, err))
	}
}
