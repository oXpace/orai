package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/state"
)

func TestTraceFollowsOneMessage(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	const secret = "본문은 다른 역할의 것이다"

	sent, err := root.Send("lead", []string{"dev"}, "질문: "+secret, mail.SendOptions{Kind: "question", Thread: "t/1"})
	if err != nil {
		t.Fatal(err)
	}
	id := sent.ID
	asRole(t, p, "lead")

	// 시나리오: 알리기 전 — stored and delivered, but nothing announced or received yet.
	r := run("", "trace", id)
	if r.code != 0 || !strings.Contains(r.out, "적재    evidence") || !strings.Contains(r.out, "dev: 아직 받지 않음 (inbox/new)") ||
		!strings.Contains(r.out, "알림    no_evidence") || !strings.Contains(r.out, "dev: 알림 기록 파일 없음") ||
		!strings.Contains(r.out, "알림을 보냈다고 추정하지 않는다") || !strings.Contains(r.out, "수신    no_evidence") {
		t.Fatalf("before notice: %+v", r)
	}

	// 시나리오: 알렸고 받았고 회신했다.
	state.PrivateDirs(p.RolesDir())
	providers.Ledger(p.RoleFiles("dev"), "claude", "run-dev", []string{id}, time.Now())
	if _, err := root.Drain("dev", 0, false); err != nil {
		t.Fatal(err)
	}
	reply, err := root.Reply("dev", id, "답: "+secret, "answer")
	if err != nil {
		t.Fatal(err)
	}
	r = run("", "trace", mail.ShortID(id))
	if r.code != 0 || !strings.Contains(r.out, "메시지 "+id+" · 찾음") || !strings.Contains(r.out, "dev: 받음 (inbox/cur)") ||
		!strings.Contains(r.out, "claude pid") || !strings.Contains(r.out, "실행 run-dev") ||
		!strings.Contains(r.out, "수신    evidence") || !strings.Contains(r.out, reply.ID+" dev → lead · answer") {
		t.Fatalf("after reply: %+v", r)
	}
	r = run("", "trace", id, "--json")
	var report traceReport
	if r.code != 0 || json.Unmarshal([]byte(r.out), &report) != nil {
		t.Fatalf("json: %+v", r)
	}
	if report.Schema != "orai/trace/v1" || report.Status != "found" || report.Legs["notification"].Status != "evidence" ||
		report.Legs["reply"].Status != "evidence" || report.Legs["delivery"].Evidence == nil {
		t.Fatalf("report %+v", report)
	}
	// Only headers: no body, of the request or the reply, in either form.
	for _, out := range []string{run("", "trace", id).out, r.out} {
		if strings.Contains(out, secret) {
			t.Fatalf("a body leaked:\n%s", out)
		}
	}

	// 시나리오: 깨우지 않는 메시지
	passive, _ := root.Send("lead", []string{"dev"}, "참고", mail.SendOptions{Kind: "status", Notify: mail.NotifyPassive})
	if r := run("", "trace", passive.ID); !strings.Contains(r.out, "passive 메시지라 혼자서는 알리지 않는다") ||
		!strings.Contains(r.out, "알림 기록 파일은 있지만 이 ID는 없음") {
		t.Fatalf("passive: %+v", r)
	}
	answer, _ := root.Send("lead", []string{"dev"}, "답", mail.SendOptions{Kind: "answer"})
	if r := run("", "trace", answer.ID); !strings.Contains(r.out, "상태·답 메시지라 요청이 함께 오지 않으면") {
		t.Fatalf("reply: %+v", r)
	}

	// 시나리오: 없는 메시지 — the whole result, then exit 3.
	r = run("", "trace", "2026-01-01T00-00-00.000Z_pid1_deadbeef")
	if r.code != 3 || !strings.Contains(r.out, "찾지 못함") || !strings.Contains(r.out, "→ ID를 확인한다") ||
		!strings.Contains(r.out, "찾아본 곳  "+filepath.Join(p.MailRoot(), "agents")) ||
		!strings.Contains(r.out, "메일함: dev, lead, user") || !strings.Contains(r.out, "outbox/sent, inbox/new, inbox/cur, dlq/new, dlq/cur, receipts") {
		t.Fatalf("not found: %+v", r)
	}
	r = run("", "trace", "2026-01-01T00-00-00.000Z_pid1_deadbeef", "--json")
	report = traceReport{}
	if r.code != 3 || json.Unmarshal([]byte(r.out), &report) != nil || report.Searched == nil ||
		strings.Join(report.Searched.Mailboxes, ",") != "dev,lead,user" || len(report.Searched.Folders) != 6 {
		t.Fatalf("not found json: %+v %+v", r, report.Searched)
	}
	if found := run("", "trace", id, "--json"); strings.Contains(found.out, `"searched"`) {
		t.Fatalf("a found message lists where it looked: %s", found.out)
	}
	if r := run("", "trace"); r.code != 2 {
		t.Fatalf("usage: %+v", r)
	}
}

// A copy whose header cannot be read is still where it is: an error, not an absence.
func TestTraceShowsUnreadableCopies(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	root := mail.Root(p.MailRoot())
	sent, err := root.Send("lead", []string{"dev"}, "x", mail.SendOptions{Kind: "question"})
	if err != nil {
		t.Fatal(err)
	}
	inbox := root.Path("agents", "dev", "inbox", "new", sent.ID+".md")
	os.WriteFile(inbox, []byte("not a message"), 0o600)
	r := run("", "trace", sent.ID)
	if r.code != 0 || !strings.Contains(r.out, "dev: 아직 받지 않음 (inbox/new) · 헤더를 읽지 못함") ||
		!strings.Contains(r.out, "헤더를 읽지 못한 사본: dev inbox/new") || strings.Contains(r.out, "사본이 없는 수신자") {
		t.Fatalf("unreadable in inbox: %+v", r)
	}
	// Dead-lettered and the sender's copy gone: recipients come from where the files are.
	dlq := root.Path("agents", "dev", "dlq", "new", sent.ID+".md")
	os.Rename(inbox, dlq)
	os.Remove(root.Path("agents", "lead", "outbox", "sent", sent.ID+".md"))
	r = run("", "trace", sent.ID, "--json")
	var report traceReport
	json.Unmarshal([]byte(r.out), &report)
	if r.code != 0 || report.Legs["message"].Status != "error" || report.Legs["delivery"].Status != "evidence" ||
		report.Status != "partial" {
		t.Fatalf("dead-lettered: %+v\n%s", report, r.out)
	}
	if r := run("", "trace", sent.ID); !strings.Contains(r.out, "dev: 읽을 수 없어 dlq로 옮김") {
		t.Fatalf("dlq text: %+v", r)
	}
}
