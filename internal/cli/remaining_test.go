package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/board"
	"github.com/oXpace/orai/internal/mail"
)

// Issue #193: answering one request shows the work put aside for it, though no new
// message arrives.
func TestAnswerShowsWhatRemains(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	ask := func(kind, thread, line string) string {
		t.Helper()
		sent, err := root.Send("lead", []string{"dev"}, line+"\n\n본문", mail.SendOptions{Kind: kind, Thread: thread})
		if err != nil {
			t.Fatal(err)
		}
		return sent.ID
	}
	review := func(name string) string {
		return ask("review_request", "change/"+name, "change: "+name+" commit: abc1234")
	}
	a, b, c := ask("todo", "todo/a", "todo: a"), review("b"), review("c")
	asRole(t, p, "dev")
	if r := run("", "todo", "accept", a); r.code != 0 || strings.Contains(r.out, "남은 일") {
		t.Fatalf("accept: %+v", r)
	}
	run("", "handoff", "--work", "a", "다음 행동: 복원 테스트\nTODO "+a)

	r := run("", "review", "approve", c)
	remaining := r.out[strings.Index(r.out, "남은 일"):]
	for _, want := range []string{mail.ShortID(a), "수락", mail.ShortID(b), "다음 행동: 복원 테스트",
		"orai handoff --show --work a", "orai handoff --close --work a"} {
		if !strings.Contains(remaining, want) {
			t.Errorf("after c, no %q in %q", want, remaining)
		}
	}
	if strings.Contains(remaining, mail.ShortID(c)) {
		t.Errorf("the answered request remains: %q", remaining)
	}
	if r := run("", "review", "approve", b, "--json"); r.code != 0 || strings.Contains(r.out, "남은 일") {
		t.Fatalf("--json: %+v", r)
	}
	if r := run("", "todo", "block", a, "키가 필요하다"); !strings.Contains(r.out, mail.ShortID(a)+"  from lead  todo/a  막힘") {
		t.Fatalf("block: %+v", r)
	}

	// board: the work and how to read it, never what the note says; no one else's.
	r = run("", "board")
	if !strings.Contains(r.out, "인계") || !strings.Contains(r.out, "orai handoff --show --work a") || strings.Contains(r.out, "복원 테스트") {
		t.Fatalf("board: %+v", r)
	}
	var shown board.Board
	if err := json.Unmarshal([]byte(run("", "board", "--json").out), &shown); err != nil || shown.Mine == nil ||
		len(shown.Mine.Handoffs) != 1 || shown.Mine.Handoffs[0].Work != "a" {
		t.Fatalf("board --json: %+v %v", shown.Mine, err)
	}
	asRole(t, p, "lead")
	if r := run("", "board"); strings.Contains(r.out, "인계") {
		t.Fatalf("another role's handoff: %+v", r)
	}

	// Many: three of each, then how many more.
	var ids []string
	for i := range 5 {
		ids = append(ids, ask("todo", fmt.Sprintf("todo/n%d", i), fmt.Sprintf("todo: n%d", i)))
	}
	asRole(t, p, "dev")
	if r := run("", "todo", "done", a, "보고"); !strings.Contains(r.out, "외 2건 → orai inbox --open") ||
		!strings.Contains(r.out, mail.ShortID(ids[0])) || strings.Contains(r.out, mail.ShortID(ids[4])) {
		t.Fatalf("many: %+v", r)
	}

	// Nothing left, nothing added; what cannot be read is said, and the answer still went.
	run("", "handoff", "--close", "--work", "a")
	for _, id := range ids[:4] {
		run("", "todo", "reject", id, "아니다")
	}
	if r := run("", "todo", "done", ids[4], "보고"); r.code != 0 || strings.Contains(r.out, "남은 일") {
		t.Fatalf("nothing left: %+v", r)
	}
	last := review("last")
	marks := closedPath(p, "dev")
	if err := os.MkdirAll(filepath.Dir(marks), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(marks, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := run("", "review", "approve", last); r.code != 0 || !strings.Contains(r.out, "replied") || !strings.Contains(r.out, "남은 일: 확인 못 함") {
		t.Fatalf("unreadable marks: %+v", r)
	}
}

// A reply shows what remains as todo done does (0.21.0): a request answered only with
// progress stays in it, and board uses the same words.
func TestReplyShowsWhatRemains(t *testing.T) {
	p, root := boardProject(t)
	pick := send(t, root, "dev", "lead", "decision", "decision/db", "어느 쪽?")
	ask := send(t, root, "dev", "lead", "question", "q/1", "왜?")
	asRole(t, p, "lead")
	waiting := mail.ShortID(pick.ID) + "  from dev  decision/db  답함, 결정 대기"
	for _, args := range [][]string{
		{"reply", pick.ID, "비용을 알아본다", "--kind", "status"},
		{"reply", pick.ID, "비용은?", "--kind", "question"},
		{"reply", pick.ID, "다른 안", "--deviation"},
	} {
		r := run("", args...)
		if r.code != 0 || !strings.Contains(r.out, "남은 일:\n") || !strings.Contains(r.out, waiting) || !strings.Contains(r.out, mail.ShortID(ask.ID)+"  from dev  q/1  답 없음") {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	text, b := lookBoard(t)
	if !strings.Contains(text, "답함, 결정 대기") || len(b.Mine.Requests) != 2 || b.Mine.Requests[1].Status != "답함, 결정 대기" {
		t.Fatalf("board: %+v\n%s", b.Mine, text)
	}
	if r := run("", "reply", pick.ID, "진행 중", "--kind", "status", "--json"); r.code != 0 || !json.Valid([]byte(r.out)) || strings.Contains(r.out, "남은 일") {
		t.Fatalf("--json: %+v", r)
	}
	if r := run("", "reply", "--thread", "q/1", "이래서"); r.code != 0 || strings.Contains(r.out, mail.ShortID(ask.ID)+"  from") || !strings.Contains(r.out, waiting) {
		t.Fatalf("--thread: %+v", r)
	}
	if r := run("", "reply", pick.ID, "1번"); r.code != 0 || strings.Contains(r.out, "남은 일") {
		t.Fatalf("nothing left: %+v", r)
	}

	// The user's commands reach the user's mailbox when pasted.
	clearEnv(t)
	var last mail.SendResult
	for i := range remainingRows + 2 {
		last = send(t, root, "lead", "user", "question", fmt.Sprintf("q/u%d", i), "왜?")
	}
	if r := run("", "reply", last.ID, "이래서", "--as", "user"); r.code != 0 || !strings.Contains(r.out, "외 1건 → orai inbox --open --as user") {
		t.Fatalf("user: %+v", r)
	}
}
