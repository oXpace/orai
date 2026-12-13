package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/work"
)

// 시나리오: 인계 남기기와 갱신 / 인계 끝내기
func TestHandoffWritesReplacesAndEnds(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "dev")
	root := mail.Root(p.MailRoot())

	if r := run("", "handoff", "--work", "save", "목표: 저장 확인\n다음 행동: 복원 시나리오"); r.code != 0 || !strings.Contains(r.out, "no one is notified") {
		t.Fatalf("write: %+v", r)
	}
	if r := run("", "handoff", "--work", "save", "목표: 저장 확인\n완료: 저장\n다음 행동: 재시작 뒤 복원"); r.code != 0 {
		t.Fatalf("update: %+v", r)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 0 {
		t.Fatalf("a handoff left pending mail: %v", pending)
	}
	received, _, _ := root.Mailbox("dev")
	if len(received) != 2 || received[1].Header.Kind != "status" || received[1].Header.Thread != "handoff/dev/save" ||
		strings.Join(received[1].Header.Refs, ",") != received[0].Header.ID || !contains(received[1].Header.Labels, work.HandoffLabel) {
		t.Fatalf("notes %+v", received)
	}
	r := run("", "handoff", "--show")
	if r.code != 0 || !strings.Contains(r.out, "재시작 뒤 복원") || strings.Contains(r.out, "복원 시나리오") {
		t.Fatalf("show: %+v", r)
	}
	run("", "handoff", "기본 작업 메모")
	if r := run("", "handoff", "--show"); !strings.Contains(r.out, "read one: orai handoff --show --work") {
		t.Fatalf("several works list: %+v", r)
	}
	if r := run("", "handoff", "--close", "--work", "save", "끝냄"); r.code != 0 {
		t.Fatalf("close: %+v", r)
	}
	if r := run("", "handoff", "--show", "--work", "save"); !strings.Contains(r.out, "was ended") {
		t.Fatalf("show ended: %+v", r)
	}
	r = run("", "handoff", "--list", "--json")
	var all []work.Handoff
	if r.code != 0 || json.Unmarshal([]byte(r.out), &all) != nil || len(all) != 2 {
		t.Fatalf("list: %+v", r)
	}
	if r := run("", "handoff", "--close", "--work", "save"); r.code != 2 {
		t.Fatalf("closing twice: %+v", r)
	}
	for _, bad := range [][]string{{"handoff", "--work", "Bad Name", "x"}, {"handoff", "--show", "--close"}, {"handoff", "--work", "a", strings.Repeat("x", work.MaxHandoff+1)}} {
		if r := run("", bad...); r.code != 2 {
			t.Fatalf("%v: %+v", bad[:2], r)
		}
	}
	if r := run("", "inbox", "--open"); !strings.Contains(r.out, "no received request is open") {
		t.Fatalf("a handoff became a request: %+v", r)
	}
}
