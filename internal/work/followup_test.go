package work

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
)

// backdate rewrites the created time of a message in every mailbox copy, as if it had
// been sent at when.
func backdate(t *testing.T, root mail.Root, id string, when time.Time) {
	t.Helper()
	matches, _ := filepath.Glob(root.Path("agents", "*", "*", "*", id+".md"))
	if len(matches) == 0 {
		t.Fatalf("no copy of %s", id)
	}
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		msg, err := mail.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		msg.Header.Created = when.UTC().Format(time.RFC3339Nano)
		out, _ := msg.Marshal()
		if err := os.WriteFile(path, out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// 시나리오: 수락 뒤 머문 todo / 오래 머문 요청만
func TestOpenRequestsCarryWhenTheyLastMoved(t *testing.T) {
	root := newRoot(t)
	now := time.Now()
	ref, _ := ParseRef("add-x")
	old, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	accept, _ := Answer(root, "engineer", old.ID, "accept", "")
	backdate(t, root, old.ID, now.Add(-5*24*time.Hour))
	backdate(t, root, accept.ID, now.Add(-3*24*time.Hour))
	fresh, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	silent, _ := root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	backdate(t, root, silent.ID, now.Add(-4*24*time.Hour))
	open, err := Open(root, "manager", true, Marks{})
	if err != nil || len(open) != 3 {
		t.Fatalf("open %+v %v", open, err)
	}
	// Longest waiting first: the silent question (4 days), the accepted todo (3 days since
	// its acceptance), then today's todo.
	if open[0].ID != silent.ID || open[1].ID != old.ID || open[2].ID != fresh.ID {
		t.Fatalf("order %s %s %s", open[0].ID, open[1].ID, open[2].ID)
	}
	if open[1].Since != received(t, root, "manager", accept.ID).Header.Created || open[0].Since != received(t, root, "engineer", silent.ID).Header.Created {
		t.Fatalf("since %+v", open)
	}
	if got := FormatAge(now.Sub(mustTime(t, open[1].Since))); got != "3일" {
		t.Fatalf("age %q", got)
	}
	for d, want := range map[time.Duration]string{30 * time.Second: "1분", 59 * time.Minute: "59분", 5 * time.Hour: "5시간", 49 * time.Hour: "2일"} {
		if got := FormatAge(d); got != want {
			t.Errorf("FormatAge(%v) = %q, want %q", d, got, want)
		}
	}
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// 시나리오: 오래된 보낸 요청 정리 / 받는 사람으로 좁힌다
func TestSettleClosesOldRequestsOnBothSides(t *testing.T) {
	root := mail.Root(filepath.Join(t.TempDir(), "mail", "s"))
	if err := mail.Init(root, []string{"manager", "engineer", "reviewer"}); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-20 * 24 * time.Hour)
	ref, _ := ParseRef("a")
	t1, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	t2, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	q, _ := root.Send("manager", []string{"reviewer"}, "왜?", mail.SendOptions{Kind: "question", Thread: "q/1"})
	for _, id := range []string{t1.ID, t2.ID, q.ID} {
		backdate(t, root, id, old)
	}
	recent, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	before := time.Now().Add(-14 * 24 * time.Hour)

	groups, err := SettlePlan(root, "manager", before, "", "", Marks{})
	if err != nil || len(groups) != 2 {
		t.Fatalf("plan %+v %v", groups, err)
	}
	only, _ := SettlePlan(root, "manager", before, "engineer", "", Marks{})
	if len(only) != 1 || only[0].To != "engineer" || only[0].Thread != "change/a" || len(only[0].IDs) != 2 || only[0].Anchor != maxID(t1.ID, t2.ID) {
		t.Fatalf("engineer plan %+v", only)
	}
	sent, err := Settle(root, "manager", only[0])
	if err != nil {
		t.Fatal(err)
	}
	marker := received(t, root, "engineer", sent.ID)
	if marker.Header.Kind != "decision" || marker.Header.Notify != mail.NotifyPassive || strings.Join(marker.Header.Labels, ",") != SettledThrough ||
		strings.Join(marker.Header.Refs, ",") != only[0].Anchor || marker.Header.Thread != "change/a" {
		t.Fatalf("marker %+v", marker.Header)
	}
	got := openIDs(t, root, "manager", true, nil)
	if len(got) != 2 || got[recent.ID] == "" || got[q.ID] == "" {
		t.Fatalf("sender after settling engineer: %v", got)
	}
	if got := openIDs(t, root, "engineer", false, nil); len(got) != 1 || got[recent.ID] == "" {
		t.Fatalf("engineer after settling: %v", got)
	}
	if got := openIDs(t, root, "reviewer", false, nil); len(got) != 1 {
		t.Fatalf("reviewer untouched: %v", got)
	}
}

func maxID(a, b string) string {
	if a > b {
		return a
	}
	return b
}

// 시나리오: 시한까지 닫히지 않았다 / 시한 전에 닫혔다
func TestFollowUpNoticesOnlyAnOpenRequestOnce(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x")
	open, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	closed, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	for _, s := range []mail.SendResult{open, closed} {
		if err := ArmFollowUp(root, "manager", s, "todo", time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(root.Path("agents", "manager", "follow-ups", open.ID+".json"))
	var timer map[string]any
	if err != nil || json.Unmarshal(data, &timer) != nil || timer["schema"] != float64(1) || timer["request_id"] != open.ID ||
		timer["to"] != "engineer" || timer["thread"] != "change/add-x" || timer["request_kind"] != "todo" || timer["notice_id"] == "" {
		t.Fatalf("timer %s %v", data, err)
	}
	Answer(root, "engineer", open.ID, "accept", "")
	Answer(root, "engineer", closed.ID, "done", "끝")
	if n, err := PromoteFollowUps(root, "manager", time.Now()); err != nil || n != 0 {
		t.Fatalf("before due: %d %v", n, err)
	}
	due := time.Now().Add(2 * time.Hour)
	before, _ := root.Pending("manager")
	for i := 0; i < 2; i++ { // a second pass finds nothing left to do
		if _, err := PromoteFollowUps(root, "manager", due); err != nil {
			t.Fatal(err)
		}
	}
	after, _ := root.Pending("manager")
	if len(after) != len(before)+1 {
		t.Fatalf("notices: %v → %v", before, after)
	}
	notice := received(t, root, "manager", after[len(after)-1])
	if notice.Header.Kind != "status" || strings.Join(notice.Header.Labels, ",") != "follow-up" ||
		strings.Join(notice.Header.Refs, ",") != open.ID || notice.Header.From != "manager" || !strings.Contains(notice.Body, "orai inbox --open --sent") {
		t.Fatalf("notice %+v %q", notice.Header, notice.Body)
	}
	if left, _ := filepath.Glob(root.Path("agents", "manager", "follow-ups", "*.json")); len(left) != 0 {
		t.Fatalf("timers left %v", left)
	}
}

// A follow-up notice is the sender's own note: it neither answers the request nor
// restarts its wait.
func TestAFollowUpNoticeIsNotAnAnswer(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x")
	todo, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	if err := ArmFollowUp(root, "manager", todo, "todo", time.Hour); err != nil {
		t.Fatal(err)
	}
	if n, err := PromoteFollowUps(root, "manager", time.Now().Add(2*time.Hour)); err != nil || n != 1 {
		t.Fatalf("promote %d %v", n, err)
	}
	open, _ := Open(root, "manager", true, Marks{})
	if len(open) != 1 || open[0].Status != NoAnswer || open[0].Since != open[0].Created {
		t.Fatalf("after the notice: %+v", open)
	}
	if items, _ := List(root, "manager", false, Marks{}); len(items) != 1 || items[0].State != Pending {
		t.Fatalf("todo list: %+v", items)
	}
}

// A batch todo to oneself is found again, not sent on every run.
func TestSentTodosIndexesATodoToOneself(t *testing.T) {
	root := newRoot(t)
	ref, _ := NameRef("later")
	self, _ := Assign(root, "manager", []string{"manager"}, ref, "조건")
	index, _ := SentTodos(root, "manager", nil)
	if index[TodoKey("manager", "todo/later", "todo: later")] != self.ID {
		t.Fatalf("index %v", index)
	}
}

// 시나리오: 보낸 쪽 정리 표식 (고정 지시)
func TestSettleLeavesStandingOrdersOpen(t *testing.T) {
	root := mail.Root(filepath.Join(t.TempDir(), "mail", "s"))
	if err := mail.Init(root, []string{"manager", "engineer"}); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-20 * 24 * time.Hour)
	pinned, _ := root.Send("manager", []string{"engineer"}, "항상 지킬 것", mail.SendOptions{Kind: "todo", Thread: "rules", Labels: []string{"pinned"}})
	plain, _ := root.Send("manager", []string{"engineer"}, "이번 일", mail.SendOptions{Kind: "todo", Thread: "rules"})
	backdate(t, root, pinned.ID, old)
	backdate(t, root, plain.ID, old.Add(time.Minute))
	before := time.Now().Add(-14 * 24 * time.Hour)

	plan, kept, err := SettlePlanKept(root, "manager", before, "", "", Marks{})
	if err != nil || len(plan) != 1 || strings.Join(plan[0].IDs, ",") != plain.ID || strings.Join(kept, ",") != pinned.ID {
		t.Fatalf("plan %+v kept %v %v", plan, kept, err)
	}
	if _, err := Settle(root, "manager", plan[0]); err != nil {
		t.Fatal(err)
	}
	for _, side := range []struct {
		me   string
		sent bool
	}{{"manager", true}, {"engineer", false}} {
		got := openIDs(t, root, side.me, side.sent, nil)
		if len(got) != 1 || got[pinned.ID] == "" {
			t.Fatalf("%s after settling: %v (the pinned todo must stay open)", side.me, got)
		}
	}
	open, _ := Open(root, "engineer", false, Marks{})
	if len(open) != 1 || strings.Join(open[0].Labels, ",") != "pinned" {
		t.Fatalf("labels not carried: %+v", open)
	}
}

// Issue #188: a todo its requester replaced or settled leaves the default list on both
// sides; --all says how it was closed.
func TestListLeavesOutWhatTheRequesterClosed(t *testing.T) {
	root := newRoot(t)
	assign := func(to []string, name string) string {
		t.Helper()
		sent, err := Assign(root, "manager", to, Ref{Name: name}, "조건")
		if err != nil {
			t.Fatal(err)
		}
		return sent.ID
	}
	state := func(me, id string, all bool, marks Marks) string {
		t.Helper()
		items, err := List(root, me, all, marks)
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			if it.ID == id {
				return strings.TrimSpace(it.State + " " + it.SupersededBy)
			}
		}
		return ""
	}
	settle := func(id, to, name, by string) {
		t.Helper()
		opt := mail.SendOptions{Kind: "decision", Thread: "todo/" + name, Refs: []string{id}, Labels: []string{SettledThrough}}
		if by != "" {
			opt.Refs = []string{by, id}
			opt.Context = map[string]any{SupersededByKey: by}
		}
		if _, err := root.Send("manager", []string{to}, "정리", opt); err != nil {
			t.Fatal(err)
		}
	}
	old, next := assign([]string{"engineer"}, "a"), assign([]string{"engineer"}, "b")
	settle(old, "engineer", "a", next)
	dropped := assign([]string{"engineer"}, "c")
	settle(dropped, "engineer", "c", "")
	done := assign([]string{"engineer"}, "d")
	if _, err := Answer(root, "engineer", done, "done", "보고"); err != nil {
		t.Fatal(err)
	}
	settle(done, "engineer", "d", "")
	for _, me := range []string{"manager", "engineer"} {
		for id, want := range map[string]string{old: Superseded + " " + next, dropped: Settled, done: States["done"]} {
			if got := state(me, id, false, Marks{}); got != "" {
				t.Errorf("%s: closed todo listed: %q", me, got)
			}
			if got := state(me, id, true, Marks{}); got != want {
				t.Errorf("%s --all: %q, want %q", me, got, want)
			}
		}
		if got := state(me, next, false, Marks{}); got != Pending {
			t.Errorf("%s: the successor is %q", me, got)
		}
		closed := Marks{Closed: map[string]bool{next: true}}
		if got := state(me, next, false, closed) + "/" + state(me, next, true, closed); got != "/"+MarkedDone {
			t.Errorf("%s: marked closed: %q", me, got)
		}
	}
	// Sent to two: open until the other one closes it too.
	both := assign([]string{"engineer", "user"}, "e")
	settle(both, "engineer", "e", "")
	if got := state("manager", both, false, Marks{}); !strings.Contains(got, "2명 중 1명") {
		t.Errorf("half settled: %q", got)
	}
	if _, err := Answer(root, "user", both, "done", "보고"); err != nil {
		t.Fatal(err)
	}
	if got := state("manager", both, false, Marks{}) + "/" + state("manager", both, true, Marks{}); got != "/"+Settled {
		t.Errorf("settled and done: %q", got)
	}
}
