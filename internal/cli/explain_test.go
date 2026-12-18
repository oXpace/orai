package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/work"
)

// 시나리오: 직접 회신과 참고 후속 / 읽기 전용 / 이탈 이유
func TestOpenWhyShowsDirectEvidenceOnly(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	first, _ := root.Send("lead", []string{"dev"}, "todo: a\n\n첫째", mail.SendOptions{Kind: "todo", Thread: "task/x"})
	second, _ := root.Send("lead", []string{"dev"}, "todo: b\n\n둘째", mail.SendOptions{Kind: "todo", Thread: "task/x"})
	root.Drain("dev", 0, false)
	asRole(t, p, "dev")
	if r := run("", "todo", "accept", mail.ShortID(first.ID)); r.code != 0 {
		t.Fatalf("accept: %+v", r)
	}
	_, outgoing, _ := root.Mailbox("dev")
	if len(outgoing) != 1 {
		t.Fatalf("dev sent %d", len(outgoing))
	}
	accepted := outgoing[0].Header
	before := tree(t, p.MailRoot())

	r := run("", "inbox", "--open", "--why", "--json")
	var got []work.Explained
	if r.code != 0 || json.Unmarshal([]byte(r.out), &got) != nil || len(got) != 2 {
		t.Fatalf("--why --json: %+v", r)
	}
	byID := map[string]work.Explained{got[0].ID: got[0], got[1].ID: got[1]}
	if e := byID[first.ID]; len(e.Evidence) != 1 || e.Evidence[0].ID != accepted.ID || e.Evidence[0].State != "수락" {
		t.Fatalf("first: %+v", e)
	}
	if e := byID[second.ID]; len(e.Evidence) != 0 || len(e.Related) != 1 || e.Related[0].ID != accepted.ID {
		t.Fatalf("a reply on the same thread became the second request's evidence: %+v", e)
	}
	r = run("", "inbox", "--open", "--why")
	if r.code != 0 || !strings.Contains(r.out, "근거  "+mail.ShortID(accepted.ID)) || !strings.Contains(r.out, "근거  없음") ||
		!strings.Contains(r.out, "참고  "+mail.ShortID(accepted.ID)) || strings.Contains(r.out, "첫째") {
		t.Fatalf("--why: %+v", r)
	}
	if r := run("", "inbox", "--close", "--thread", "task/x", "--dry-run", "--why"); r.code != 0 || !strings.Contains(r.out, "근거  ") ||
		!strings.Contains(r.out, "would close 2 request(s)") {
		t.Fatalf("--close --dry-run --why: %+v", r)
	}
	if after := tree(t, p.MailRoot()); after != before {
		t.Fatalf("--why changed the mailboxes:\n%s\n%s", before, after)
	}
	if r := run("", "inbox", "--why"); r.code != 2 {
		t.Fatalf("--why without --open: %+v", r)
	}

	// 이탈 이유: a status reply labelled deviation; the request stays open.
	r = run("", "reply", mail.ShortID(second.ID), "--deviation", "기존 API 유지")
	if r.code != 0 || !strings.Contains(r.out, "deviation") {
		t.Fatalf("--deviation: %+v", r)
	}
	r = run("", "inbox", "--open", "--why")
	if !strings.Contains(r.out, "label deviation") || !strings.Contains(r.out, "이유: 기존 API 유지") || !strings.Contains(r.out, "todo  task/x") {
		t.Fatalf("after deviation: %+v", r)
	}
	asRole(t, p, "lead")
	if r := run("", "inbox", "--open", "--sent"); strings.Count(r.out, "to dev") != 2 {
		t.Fatalf("a deviation closed the request: %+v", r)
	}
}

// 시나리오: 요청 대체 / 함께 닫힐 요청이 있다
func TestSettleSupersededBy(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	early, _ := root.Send("lead", []string{"dev"}, "todo: z\n\n먼저", mail.SendOptions{Kind: "todo", Thread: "task/old"})
	old, _ := root.Send("lead", []string{"dev"}, "todo: a\n\n옛 범위", mail.SendOptions{Kind: "todo", Thread: "task/old"})
	next, _ := root.Send("lead", []string{"dev"}, "todo: b\n\n새 범위", mail.SendOptions{Kind: "todo", Thread: "task/new"})
	asRole(t, p, "lead")

	before := tree(t, p.MailRoot())
	r := run("", "inbox", "--settle", mail.ShortID(old.ID), "--superseded-by", mail.ShortID(next.ID), "--reason", "범위 변경")
	if r.code != 2 || !strings.Contains(r.errOut, mail.ShortID(early.ID)) {
		t.Fatalf("an earlier open request on the thread must refuse: %+v", r)
	}
	if after := tree(t, p.MailRoot()); after != before {
		t.Fatal("a refused supersede sent something")
	}
	// This computer's mark does not close it for dev, and the marker would: still refused.
	run("", "inbox", "--close", "--sent", mail.ShortID(early.ID))
	if r := run("", "inbox", "--settle", mail.ShortID(old.ID), "--superseded-by", mail.ShortID(next.ID), "--reason", "범위 변경"); r.code != 2 {
		t.Fatalf("a locally closed earlier request must still refuse: %+v", r)
	}
	if r := run("", "inbox", "--settle", "--before", "2999-01-01", "--to", "dev"); r.code != 0 {
		t.Fatalf("settle: %+v", r)
	}
	old, _ = root.Send("lead", []string{"dev"}, "todo: a\n\n옛 범위 다시", mail.SendOptions{Kind: "todo", Thread: "task/old"})
	next, _ = root.Send("lead", []string{"dev"}, "todo: b\n\n새 범위", mail.SendOptions{Kind: "todo", Thread: "task/new"})
	for _, bad := range [][]string{
		{"inbox", "--settle", mail.ShortID(old.ID), "--superseded-by", mail.ShortID(next.ID)},
		{"inbox", "--settle", mail.ShortID(next.ID), "--superseded-by", mail.ShortID(old.ID), "--reason", "x"},
		{"inbox", "--open", "--superseded-by", mail.ShortID(next.ID)},
	} {
		if r := run("", bad...); r.code != 2 {
			t.Fatalf("%v: %+v", bad, r)
		}
	}
	if r := run("", "inbox", "--settle", mail.ShortID(old.ID), "--superseded-by", mail.ShortID(next.ID), "--reason", "범위 변경", "--dry-run"); r.code != 0 ||
		!strings.Contains(r.out, "would settle") {
		t.Fatalf("dry run: %+v", r)
	}
	r = run("", "inbox", "--settle", mail.ShortID(old.ID), "--superseded-by", mail.ShortID(next.ID), "--reason", "범위 변경")
	if r.code != 0 || !strings.Contains(r.out, "superseded by "+mail.ShortID(next.ID)) {
		t.Fatalf("supersede: %+v", r)
	}
	if r := run("", "inbox", "--open", "--sent"); strings.Contains(r.out, "task/old  ") && strings.Contains(r.out, mail.ShortID(old.ID)) || !strings.Contains(r.out, mail.ShortID(next.ID)) {
		t.Fatalf("sender after supersede: %+v", r)
	}
	if r := run("", "trace", old.ID); !strings.Contains(r.out, mail.ShortID(next.ID)+"로 대체") || !strings.Contains(r.out, "이유: 범위 변경") {
		t.Fatalf("trace: %+v", r)
	}
	asRole(t, p, "dev")
	r = run("", "inbox", "--open")
	if strings.Contains(r.out, mail.ShortID(old.ID)) || !strings.Contains(r.out, mail.ShortID(next.ID)) {
		t.Fatalf("recipient after supersede: %+v", r)
	}
}

// 시나리오: 받은 요청마다 닫는 명령 (Q2)
func TestInboxNamesTheClosingCommand(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	q, _ := root.Send("lead", []string{"dev"}, "왜?", mail.SendOptions{Kind: "question"})
	todo, _ := root.Send("lead", []string{"dev"}, "todo: a\n\n할 일", mail.SendOptions{Kind: "todo", Thread: "todo/a"})
	root.Send("lead", []string{"dev"}, "참고", mail.SendOptions{Kind: "status"})
	asRole(t, p, "dev")
	r := run("", "inbox", "--all")
	if r.code != 0 || !strings.Contains(r.out, "닫기: orai reply "+mail.ShortID(q.ID)) ||
		!strings.Contains(r.out, "닫기: orai todo done "+mail.ShortID(todo.ID)) || strings.Count(r.out, "닫기:") != 2 {
		t.Fatalf("inbox: %+v", r)
	}
	if r := run("", "inbox", mail.ShortID(q.ID), "--again"); !strings.Contains(r.out, "닫기: orai reply ") {
		t.Fatalf("inbox ID: %+v", r)
	}
}
