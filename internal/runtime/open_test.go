package runtime

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/work"
)

func openRow(t *testing.T, f fixture, role string) string {
	t.Helper()
	var out bytes.Buffer
	if err := StatusRole(f.p, role, &out); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "  미결    ") {
			return strings.TrimPrefix(line, "  미결    ")
		}
	}
	t.Fatalf("no 미결 row:\n%s", out.String())
	return ""
}

func openJSON(t *testing.T, f fixture, role string) RoleStatus {
	t.Helper()
	var out bytes.Buffer
	if err := StatusOf(f.p, role, &out); err != nil {
		t.Fatal(err)
	}
	var all []RoleStatus
	if err := json.Unmarshal(out.Bytes(), &all); err != nil || len(all) != 1 {
		t.Fatalf("status JSON %v: %s", err, out.String())
	}
	return all[0]
}

// 시나리오: 집계가 inbox --open과 같다 / 읽은 검수 요청은 판정까지 남는다 / 조회는 상태를 바꾸지 않는다
func TestStatusCountsOpenRequests(t *testing.T) {
	f := newFixture(t)
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	if got := openRow(t, f, "lead"); got != "-" {
		t.Fatalf("nothing owed: %q", got)
	}
	review, _ := root.Send("dev", []string{"lead"}, "change: add-x commit: abc123\n\n봐 주세요",
		mail.SendOptions{Kind: "review_request", Thread: "change/add-x"})
	root.Send("dev", []string{"lead"}, "왜?", mail.SendOptions{Kind: "question"})
	todo, _ := root.Send("dev", []string{"lead"}, "todo: ops\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	root.Send("dev", []string{"lead"}, "todo: two\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/two"})
	root.Send("dev", []string{"lead"}, "참고", mail.SendOptions{Kind: "status"})
	root.Send("lead", []string{"dev"}, "lead가 보낸 질문", mail.SendOptions{Kind: "question"}) // sent: not counted
	root.Drain("lead", 0, false)                                                          // read, not judged

	if got := openRow(t, f, "lead"); got != "검수 1 · 질문 1 · 작업 2" {
		t.Fatalf("row: %q", got)
	}
	open, err := work.Open(root, "lead", false, work.Marks{})
	if err != nil || len(open) != 4 {
		t.Fatalf("inbox --open: %v %v", open, err)
	}
	item := openJSON(t, f, "lead")
	if item.OpenRequests == nil || *item.OpenRequests != (OpenRequests{ReviewRequest: 1, Question: 1, Todo: 2}) || item.OpenRequestsError != "" {
		t.Fatalf("JSON: %+v %q", item.OpenRequests, item.OpenRequestsError)
	}

	// A late one is counted apart.
	if err := work.ArmFollowUp(root, "dev", todo, "todo", 10*time.Minute); err != nil {
		t.Fatal(err)
	}
	saved := Now
	Now = func() time.Time { return time.Now().Add(25 * time.Minute) }
	if got := openRow(t, f, "lead"); got != "검수 1 · 질문 1 · 작업 2 (시한 지남 1)" {
		t.Fatalf("late row: %q", got)
	}
	if item := openJSON(t, f, "lead"); item.OpenRequests.Late != 1 {
		t.Fatalf("late JSON: %+v", item.OpenRequests)
	}
	Now = saved

	// A verdict closes the review; a re-review is counted again.
	verdict, err := work.Judge(root, "lead", review.ID, "changes", "테스트를 더하세요")
	if err != nil {
		t.Fatal(err)
	}
	if got := openRow(t, f, "lead"); got != "질문 1 · 작업 2" {
		t.Fatalf("after verdict: %q", got)
	}
	root.Send("dev", []string{"lead"}, "change: add-x commit: def456\n\n다시", mail.SendOptions{Kind: "review_request",
		Thread: "change/add-x", Refs: []string{verdict.ID}})
	if got := openRow(t, f, "lead"); got != "검수 1 · 질문 1 · 작업 2" {
		t.Fatalf("re-review: %q", got)
	}

	// Looking receives nothing and judges nothing; dev's count holds only dev's requests.
	pending, _ := root.Pending("lead")
	before, _ := work.Open(root, "lead", false, work.Marks{})
	openRow(t, f, "lead")
	openJSON(t, f, "lead")
	if after, _ := root.Pending("lead"); len(after) != len(pending) || len(pending) != 1 {
		t.Fatalf("pending changed: %v → %v", pending, after)
	}
	if after, _ := work.Open(root, "lead", false, work.Marks{}); len(after) != len(before) {
		t.Fatalf("open changed: %d → %d", len(before), len(after))
	}
	if got := openRow(t, f, "dev"); got != "질문 1" {
		t.Fatalf("dev row: %q", got)
	}
	var out bytes.Buffer
	StatusRoles(f.p, &out)
	if strings.Contains(out.String(), "봐 주세요") || strings.Contains(out.String(), "lead가 보낸 질문") {
		t.Fatalf("a body shows:\n%s", out.String())
	}
}

// 시나리오: 집계 실패는 0과 구별된다
func TestStatusOpenRequestsFailureIsNotZero(t *testing.T) {
	f := newFixture(t)
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	marks := filepath.Join(f.p.StateDir(), "open-requests", "lead.json")
	os.MkdirAll(filepath.Dir(marks), 0o755)
	os.WriteFile(marks, []byte("{broken"), 0o644)
	if got := openRow(t, f, "lead"); !strings.HasPrefix(got, "확인 못 함 (") {
		t.Fatalf("row: %q", got)
	}
	item := openJSON(t, f, "lead")
	if item.OpenRequests != nil || item.OpenRequestsError == "" {
		t.Fatalf("JSON: %+v %q", item.OpenRequests, item.OpenRequestsError)
	}
	var out bytes.Buffer
	StatusOf(f.p, "lead", &out)
	if !strings.Contains(out.String(), `"open_requests_error"`) || strings.Contains(out.String(), `"open_requests":`) {
		t.Fatalf("JSON text: %s", out.String())
	}
}
