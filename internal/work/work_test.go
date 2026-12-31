package work

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
)

func newRoot(t *testing.T) mail.Root {
	t.Helper()
	root := mail.Root(filepath.Join(t.TempDir(), "mail", "s"))
	if err := mail.Init(root, []string{"manager", "engineer", "user"}); err != nil {
		t.Fatal(err)
	}
	return root
}

func received(t *testing.T, root mail.Root, me, id string) mail.Message {
	t.Helper()
	msg, err := root.Original(me, id)
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func isUsage(err error) bool {
	var usage *UsageError
	return errors.As(err, &usage)
}

func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "openspec", "changes", "add-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "openspec", "changes", "add-x", "tasks.md"), []byte("- [ ] 1.2 x\n"), 0o644)
	for _, args := range [][]string{{"init", "-q", "-b", "trunk"}, {"add", "-A"}, {"commit", "-qm", "plan"}} {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return dir
}

func TestAssignWritesKindThreadAndFirstLine(t *testing.T) {
	root := newRoot(t)
	ref, err := ParseRef("add-x:1.2")
	if err != nil {
		t.Fatal(err)
	}
	sent, err := Assign(root, "manager", []string{"engineer"}, ref, "시나리오: 병합 전 진행")
	if err != nil {
		t.Fatal(err)
	}
	msg := received(t, root, "engineer", sent.ID)
	if msg.Header.Kind != "todo" || msg.Header.Thread != "change/add-x" ||
		!strings.HasPrefix(msg.Body, "change: add-x task: 1.2\n\n시나리오") {
		t.Fatalf("got %+v %q", msg.Header, msg.Body)
	}
	name, _ := NameRef("fix-ci")
	if _, err := Assign(root, "manager", []string{"engineer"}, name, " "); !isUsage(err) {
		t.Fatalf("a todo without a change needs its conditions: %v", err)
	}
	sent, err = Assign(root, "manager", []string{"engineer"}, name, "CI가 통과한다")
	if err != nil {
		t.Fatal(err)
	}
	if msg := received(t, root, "engineer", sent.ID); msg.Header.Thread != "todo/fix-ci" || !strings.HasPrefix(msg.Body, "todo: fix-ci\n") {
		t.Fatalf("got %+v %q", msg.Header, msg.Body)
	}
	for _, bad := range []string{"Add_X", "add-x:one", "archive", ":1"} {
		if _, err := ParseRef(bad); !isUsage(err) {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestCheckChangeNeedsTheChangeInTheWorktree(t *testing.T) {
	dir := repo(t)
	if err := CheckChange(dir, "add-x"); err != nil {
		t.Fatal(err)
	}
	if err := CheckChange(dir, "add-y"); !isUsage(err) {
		t.Fatalf("missing change: %v", err)
	}
}

func TestAnswersCarryTheFirstLineAndState(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x:1.2")
	todo, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	if _, err := Answer(root, "engineer", todo.ID, "reject", ""); !isUsage(err) {
		t.Fatalf("reject without a reason: %v", err)
	}
	if _, err := Answer(root, "engineer", todo.ID, "done", " \n"); !isUsage(err) {
		t.Fatalf("done without a report: %v", err)
	}
	reply, err := Answer(root, "engineer", todo.ID, "done", "보고: 통과")
	if err != nil {
		t.Fatal(err)
	}
	msg := received(t, root, "manager", reply.ID)
	if msg.Header.Kind != "status" || msg.Header.Thread != "change/add-x" || msg.Header.Refs[0] != todo.ID ||
		!strings.HasPrefix(msg.Body, "change: add-x task: 1.2\n상태: 완료\n\n보고: 통과") {
		t.Fatalf("got %+v %q", msg.Header, msg.Body)
	}
	// Only received todos can be answered.
	if _, err := Answer(root, "manager", todo.ID, "accept", ""); !isUsage(err) {
		t.Fatalf("answered a todo it sent: %v", err)
	}
	question, _ := root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	if _, err := Answer(root, "engineer", question.ID, "done", "x"); !isUsage(err) || !strings.Contains(err.Error(), "not a todo") {
		t.Fatalf("answered a question as a todo: %v", err)
	}
	// Answering does not receive the todo: it stays pending in the inbox.
	if pending, _ := root.Pending("engineer"); len(pending) != 2 {
		t.Fatalf("pending: %v", pending)
	}
}

func TestListReadsOnlyTheOwnMailbox(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x")
	todo, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	items, err := List(root, "manager", true, Marks{})
	if err != nil || len(items) != 1 || items[0].Direction != "sent" || items[0].State != Pending {
		t.Fatalf("got %+v %v", items, err)
	}
	Answer(root, "engineer", todo.ID, "accept", "")
	Answer(root, "engineer", todo.ID, "block", "환경 변수 이름이 필요하다")
	items, _ = List(root, "manager", true, Marks{})
	if items[0].State != "막힘" || items[0].With != "engineer" || items[0].Line != "change: add-x" {
		t.Fatalf("latest answer wins: %+v", items)
	}
	mine, _ := List(root, "engineer", true, Marks{})
	if len(mine) != 1 || mine[0].Direction != "received" || mine[0].State != "막힘" {
		t.Fatalf("engineer: %+v", mine)
	}
	if others, _ := List(root, "user", true, Marks{}); len(others) != 0 {
		t.Fatalf("another handle saw them: %+v", others)
	}
	// Listing receives nothing.
	if pending, _ := root.Pending("manager"); len(pending) != 2 {
		t.Fatalf("pending: %v", pending)
	}
}

func TestReviewPinsTheCommitAndNeedsACleanWorktree(t *testing.T) {
	root := newRoot(t)
	dir := repo(t)
	head, _ := git(dir, "rev-parse", "HEAD")
	req, err := RequestReview(root, "engineer", "manager", dir, Subject{Change: "add-x"}, "", "설계와 실패하는 테스트")
	if err != nil {
		t.Fatal(err)
	}
	msg := received(t, root, "manager", req.ID)
	if msg.Header.Kind != "review_request" || msg.Header.Thread != "change/add-x" ||
		!strings.HasPrefix(msg.Body, "change: add-x commit: "+head+"\n") {
		t.Fatalf("got %+v %q", msg.Header, msg.Body)
	}
	os.WriteFile(filepath.Join(dir, "draft.go"), []byte("package x"), 0o644)
	if _, err := RequestReview(root, "engineer", "manager", dir, Subject{Change: "add-x"}, "", ""); !isUsage(err) {
		t.Fatalf("uncommitted change: %v", err)
	}
	os.Remove(filepath.Join(dir, "draft.go"))

	if _, err := Judge(root, "manager", req.ID, "changes", ""); !isUsage(err) {
		t.Fatalf("changes without a reason: %v", err)
	}
	verdict, err := Judge(root, "manager", req.ID, "changes", "시나리오 2의 테스트가 없다")
	if err != nil {
		t.Fatal(err)
	}
	v := received(t, root, "engineer", verdict.ID)
	if v.Header.Kind != "review_response" || !strings.HasPrefix(v.Body, "change: add-x commit: "+head+"\n판정: 수정 요청\n") {
		t.Fatalf("got %+v %q", v.Header, v.Body)
	}
	again, err := RequestReview(root, "engineer", "manager", dir, Subject{Change: "add-x"}, verdict.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if r := received(t, root, "manager", again.ID); len(r.Header.Refs) != 1 || r.Header.Refs[0] != verdict.ID {
		t.Fatalf("re-review refs: %+v", r.Header)
	}
	if _, err := RequestReview(root, "engineer", "manager", dir, Subject{Change: "add-x"}, req.ID, ""); !isUsage(err) {
		t.Fatalf("--again must name a received verdict: %v", err)
	}
	if _, err := Judge(root, "engineer", verdict.ID, "approve", ""); !isUsage(err) {
		t.Fatalf("judged a verdict: %v", err)
	}
}

// 시나리오: 자기에게 남긴 todo
func TestTodoToOneselfIsFiledAsReceived(t *testing.T) {
	root := newRoot(t)
	ref, _ := NameRef("wait-device")
	if _, err := Assign(root, "engineer", []string{"engineer"}, ref, "기기가 비면 시작"); err != nil {
		t.Fatal(err)
	}
	if pending, _ := root.Pending("engineer"); len(pending) != 0 {
		t.Fatalf("a note to oneself is pending: %v", pending)
	}
	items, err := List(root, "engineer", true, Marks{})
	if err != nil || len(items) != 1 || items[0].Direction != "received" || items[0].State != Pending {
		t.Fatalf("listed: %+v %v", items, err)
	}
}

// 시나리오: 제목 없는 todo에 답한다 (todo는 첫 줄을 제목으로 보낸다)
func TestAnswersCarryAReadableSubject(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x:1.2")
	todo, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	if todo.Subject != "change: add-x task: 1.2" {
		t.Fatalf("todo subject %q", todo.Subject)
	}
	reply, _ := Answer(root, "engineer", todo.ID, "accept", "", "job: x test passed (code: same as now)")
	msg := received(t, root, "manager", reply.ID)
	if msg.Header.Subject != "Re: change: add-x task: 1.2" || !strings.Contains(msg.Body, "상태: 수락\njob: x test passed") {
		t.Fatalf("got %+v %q", msg.Header, msg.Body)
	}
}

// Contract tests for list-open-requests (openspec message-commands).

func openIDs(t *testing.T, root mail.Root, me string, sent bool, closed map[string]bool) map[string]string {
	t.Helper()
	open, err := Open(root, me, sent, Marks{Closed: closed})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, r := range open {
		out[r.ID] = r.Status
	}
	return out
}

// 시나리오: 답하지 않은 요청 / 자유 형식 질문 — counted by kind, whatever the format.
func TestUnansweredCountsOpenRequestsByKind(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x")
	todo, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	Assign(root, "manager", []string{"engineer"}, ref, "")
	root.Send("manager", []string{"engineer"}, "change: add-x commit: abc1234", mail.SendOptions{Kind: "review_request"})
	root.Send("manager", []string{"engineer"}, "자유 형식 todo", mail.SendOptions{Kind: "todo"})
	root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	root.Send("manager", []string{"engineer"}, "참고", mail.SendOptions{Kind: "status"})
	counts, err := Unanswered(root, "engineer", nil)
	if err != nil || counts["todo"] != 3 || counts["review_request"] != 1 || counts["question"] != 1 || len(counts) != 3 {
		t.Fatalf("counts %v %v", counts, err)
	}
	Answer(root, "engineer", todo.ID, "done", "보고")
	if counts, _ := Unanswered(root, "engineer", nil); counts["todo"] != 2 {
		t.Fatalf("after one done: %v", counts)
	}
}

// 시나리오: 질문에 답했다 / 처리 표시
func TestAQuestionClosesWithAnAnswerOrAMark(t *testing.T) {
	root := newRoot(t)
	answered, _ := root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	handled, _ := root.Send("manager", []string{"engineer"}, "언제?", mail.SendOptions{Kind: "question"})
	root.Reply("engineer", answered.ID, "이래서", "")
	got := openIDs(t, root, "engineer", false, map[string]bool{handled.ID: true})
	if len(got) != 0 {
		t.Fatalf("open %v", got)
	}
	if got := openIDs(t, root, "engineer", false, nil); got[handled.ID] != NoAnswer || len(got) != 1 {
		t.Fatalf("without the mark %v", got)
	}
	// The asker sees its question open until the answer arrives.
	if got := openIDs(t, root, "manager", true, nil); len(got) != 1 || got[handled.ID] != NoAnswer {
		t.Fatalf("sent %v", got)
	}
}

// 시나리오: 자유 형식 todo를 보냈다 / 수락만 받은 todo
func TestTodosCloseOnlyWithAFinalState(t *testing.T) {
	root := newRoot(t)
	free, _ := root.Send("manager", []string{"engineer"}, "로그 정리", mail.SendOptions{Kind: "todo", Thread: "task/a"})
	root.Reply("engineer", free.ID, "했습니다", "")
	ref, _ := ParseRef("add-x")
	accepted, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	Answer(root, "engineer", accepted.ID, "accept", "")
	blocked, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	Answer(root, "engineer", blocked.ID, "block", "권한 필요")
	refused, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	Answer(root, "engineer", refused.ID, "reject", "범위 밖")
	got := openIDs(t, root, "manager", true, nil)
	if got[free.ID] != Unverified || got[accepted.ID] != "수락" || got[blocked.ID] != "막힘" || len(got) != 3 {
		t.Fatalf("sent %v", got)
	}
	// The receiving side shows the same latest state (#109).
	if got := openIDs(t, root, "engineer", false, nil); got[accepted.ID] != "수락" || got[blocked.ID] != "막힘" {
		t.Fatalf("received %v", got)
	}
}

// 시나리오: 형식 없는 todo에 상태 줄로 답했다 (#104)
func TestAFreeFormTodoClosesWithAStateLine(t *testing.T) {
	root := newRoot(t)
	done, _ := root.Send("manager", []string{"engineer"}, "로그 정리", mail.SendOptions{Kind: "todo", Thread: "task/a"})
	refused, _ := root.Send("manager", []string{"engineer"}, "배포", mail.SendOptions{Kind: "todo", Thread: "task/b"})
	if _, err := Answer(root, "engineer", done.ID, "done", "정리함"); err != nil {
		t.Fatal(err)
	}
	Answer(root, "engineer", refused.ID, "reject", "범위 밖")
	if got := openIDs(t, root, "engineer", false, nil); len(got) != 0 {
		t.Fatalf("received %v", got)
	}
	if got := openIDs(t, root, "manager", true, nil); len(got) != 0 {
		t.Fatalf("sent %v", got)
	}
}

// 시나리오: 여러 수신자에게 보낸 todo (#97)
func TestATodoToSeveralClosesWhenEveryRecipientClosesIt(t *testing.T) {
	root := newRoot(t)
	free, _ := root.Send("manager", []string{"engineer", "user"}, "운영 변경", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	formatted, _ := root.Send("manager", []string{"engineer", "user"}, "todo: ops2\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops2"})
	Answer(root, "engineer", free.ID, "done", "끝")
	Answer(root, "engineer", formatted.ID, "done", "끝")
	got := openIDs(t, root, "manager", true, nil)
	want := "2명 중 1명 닫힘 · engineer 완료 · user 답 없음"
	if got[free.ID] != want || got[formatted.ID] != want {
		t.Fatalf("after one: %v", got)
	}
	if open, _ := List(root, "manager", false, Marks{}); len(open) != 1 || open[0].ID != formatted.ID || open[0].State != want {
		t.Fatalf("todo list after one: %+v", open)
	}
	Answer(root, "user", free.ID, "block", "권한")
	if got := openIDs(t, root, "manager", true, nil); got[free.ID] != "2명 중 1명 닫힘 · engineer 완료 · user 막힘" {
		t.Fatalf("blocked: %v", got)
	}
	Answer(root, "user", free.ID, "reject", "안 함")
	Answer(root, "user", formatted.ID, "done", "끝")
	if got := openIDs(t, root, "manager", true, nil); len(got) != 0 {
		t.Fatalf("after all: %v", got)
	}
	if open, _ := List(root, "manager", false, Marks{}); len(open) != 0 {
		t.Fatalf("todo list after all: %+v", open)
	}
}

// 시나리오: 여러 수신자에게 보낸 검토 요청과 질문
func TestSeveralRecipientsForReviewsAndQuestions(t *testing.T) {
	root := newRoot(t)
	review, _ := root.Send("manager", []string{"engineer", "user"}, "change: add-x commit: abc1234", mail.SendOptions{Kind: "review_request", Thread: "change/add-x"})
	question, _ := root.Send("manager", []string{"engineer", "user"}, "언제?", mail.SendOptions{Kind: "question", Thread: "q/1"})
	Judge(root, "engineer", review.ID, "approve", "")
	root.Reply("engineer", question.ID, "내일", "")
	got := openIDs(t, root, "manager", true, nil)
	if got[review.ID] != "2명 중 1명 닫힘 · engineer 승인 · user 답 없음" || len(got) != 1 {
		t.Fatalf("sent %v", got)
	}
}

// 시나리오: 보낸 요청 처리 표시
func TestSentRequestsHonorTheirMarks(t *testing.T) {
	root := newRoot(t)
	q, _ := root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	if got := openIDs(t, root, "manager", true, map[string]bool{q.ID: true}); len(got) != 0 {
		t.Fatalf("sent %v", got)
	}
}

func TestMarkClosedAllWritesOnceAndCountsNewMarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "open-requests", "engineer.json")
	MarkClosed(path, "id-1", time.Now())
	n, err := MarkClosedAll(path, []string{"id-1", "id-2", "id-3"}, time.Now())
	if err != nil || n != 2 {
		t.Fatalf("added %d %v", n, err)
	}
	if closed, _ := LoadClosed(path); len(closed) != 3 {
		t.Fatalf("closed %v", closed)
	}
}

func TestMarkClosedKeepsOneRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "open-requests", "engineer.json")
	for range 2 {
		if err := MarkClosed(path, "id-1", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	closed, err := LoadClosed(path)
	if err != nil || len(closed) != 1 || !closed["id-1"] {
		t.Fatalf("closed %v %v", closed, err)
	}
}

func TestListHidesClosedTodosUnlessAll(t *testing.T) {
	root := newRoot(t)
	ref, _ := ParseRef("add-x")
	done, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	Assign(root, "manager", []string{"engineer"}, ref, "")
	Answer(root, "engineer", done.ID, "done", "보고")
	if open, _ := List(root, "manager", false, Marks{}); len(open) != 1 {
		t.Fatalf("open: %+v", open)
	}
	if all, _ := List(root, "manager", true, Marks{}); len(all) != 2 {
		t.Fatalf("all: %+v", all)
	}
}

// Scenario: 수락과 완료 (wake-only-when-needed)
func TestOnlyAnAcceptanceIsPassive(t *testing.T) {
	root := newRoot(t)
	for action, want := range map[string]string{"accept": "passive", "reject": "", "block": "", "done": ""} {
		ref, _ := ParseRef("add-x:1.1")
		todo, err := Assign(root, "manager", []string{"engineer"}, ref, action)
		if err != nil {
			t.Fatal(err)
		}
		reply, err := Answer(root, "engineer", todo.ID, action, "이유")
		if err != nil {
			t.Fatal(err)
		}
		if got := received(t, root, "manager", reply.ID).Header.Notify; got != want {
			t.Errorf("%s: notify %q, want %q", action, got, want)
		}
	}
}

// 시나리오: 수신자별 JSON
func TestSentRequestsCarryEachRecipient(t *testing.T) {
	root := newRoot(t)
	todo, _ := root.Send("manager", []string{"engineer", "user"}, "todo: ops\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	single, _ := root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	Answer(root, "engineer", todo.ID, "done", "끝")
	open, err := Open(root, "manager", true, Marks{})
	if err != nil || len(open) != 2 {
		t.Fatalf("open %+v %v", open, err)
	}
	byID := map[string]Request{}
	for _, r := range open {
		byID[r.ID] = r
	}
	rs := byID[todo.ID].Recipients
	if len(rs) != 2 || rs[0].Name != "engineer" || rs[0].Status != "완료" || !rs[0].Closed || rs[0].AnsweredAt == "" ||
		rs[1].Name != "user" || rs[1].Status != NoAnswer || rs[1].Closed || rs[1].AnsweredAt != "" {
		t.Fatalf("recipients %+v", rs)
	}
	if rs := byID[single.ID].Recipients; len(rs) != 1 || rs[0].Name != "engineer" || rs[0].Status != NoAnswer {
		t.Fatalf("single %+v", rs)
	}
	// Received requests name no recipients.
	if got, _ := Open(root, "engineer", false, Marks{}); len(got) != 1 || got[0].Recipients != nil {
		t.Fatalf("received %+v", got)
	}
}

// 시나리오: AMQ done label로 닫았다
func TestAMQClosingLabelsCloseARequest(t *testing.T) {
	root := newRoot(t)
	labelled := func(from, id, kind string, labels ...string) {
		msg := received(t, root, from, id)
		if _, err := root.Send(from, []string{msg.Header.From}, "ok", mail.SendOptions{Kind: kind, Thread: msg.Header.Thread,
			Refs: []string{id}, Labels: labels}); err != nil {
			t.Fatal(err)
		}
	}
	ref, _ := ParseRef("add-x")
	done, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	wontfix, _ := root.Send("manager", []string{"engineer"}, "로그", mail.SendOptions{Kind: "todo", Thread: "task/a"})
	merged, _ := root.Send("manager", []string{"engineer"}, "change: add-x commit: abc1234", mail.SendOptions{Kind: "review_request", Thread: "change/add-x"})
	question, _ := root.Send("manager", []string{"engineer"}, "왜?", mail.SendOptions{Kind: "question"})
	progress, _ := Assign(root, "manager", []string{"engineer"}, ref, "")
	labelled("engineer", done.ID, "status", "done")
	labelled("engineer", wontfix.ID, "status", "wontfix")
	labelled("engineer", merged.ID, "status", "merged")
	labelled("engineer", question.ID, "status", "closed")
	labelled("engineer", progress.ID, "status", "wip")
	if got := openIDs(t, root, "manager", true, nil); len(got) != 1 || got[progress.ID] != Unverified {
		t.Fatalf("sent %v", got)
	}
	if got := openIDs(t, root, "engineer", false, nil); len(got) != 1 || got[progress.ID] != Unverified {
		t.Fatalf("received %v", got)
	}
}

// 시나리오: 배달되지 않은 수신자
func TestUndeliveredRecipientsDoNotKeepARequestOpen(t *testing.T) {
	root := newRoot(t)
	todo, _ := root.Send("manager", []string{"engineer", "user"}, "todo: ops\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	undelivered := map[string][]string{todo.ID: {"user"}}
	open, _ := Open(root, "manager", true, Marks{Undelivered: undelivered})
	if len(open) != 1 || open[0].Status != "1명 중 0명 닫힘 · engineer 답 없음 · user 배달 안 됨" {
		t.Fatalf("before: %+v", open)
	}
	Answer(root, "engineer", todo.ID, "done", "끝")
	if open, _ := Open(root, "manager", true, Marks{Undelivered: undelivered}); len(open) != 0 {
		t.Fatalf("after: %+v", open)
	}
	if items, _ := List(root, "manager", false, Marks{Undelivered: undelivered}); len(items) != 0 {
		t.Fatalf("todo list: %+v", items)
	}
	// A batch run again counts only the recipients that got it.
	index, err := SentTodos(root, "manager", undelivered)
	if err != nil || index[TodoKey("engineer", "todo/ops", "todo: ops")] != todo.ID || len(index) != 1 {
		t.Fatalf("index %v %v", index, err)
	}
}

// Issue #192: a review of another commit or of something outside the worktree does not
// depend on what the worktree holds now, and never falls back to HEAD.
func TestReviewOfAnotherCommitOrTarget(t *testing.T) {
	root := newRoot(t)
	dir := repo(t)
	head, _ := git(dir, "rev-parse", "HEAD")
	// Moved on: the change is gone from this branch and the worktree is dirty.
	for _, args := range [][]string{{"rm", "-rq", "openspec"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "next"}} {
		if out, err := git(dir, args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	os.WriteFile(filepath.Join(dir, "draft.go"), []byte("package x"), 0o644)
	ask := func(of Subject, again string) (mail.Message, error) {
		t.Helper()
		sent, err := RequestReview(root, "engineer", "manager", dir, of, again, "봐 주세요")
		if err != nil {
			return mail.Message{}, err
		}
		return received(t, root, "manager", sent.ID), nil
	}
	url := "https://example.com/issues/7?a=b#c"
	for _, c := range []struct {
		of           Subject
		first, where string
	}{
		{Subject{Change: "add-x", Commit: head[:8]}, "change: add-x commit: " + head, "change/add-x"},
		{Subject{Change: "add-x", Commit: "HEAD~1"}, "change: add-x commit: " + head, "change/add-x"},
		{Subject{Change: "add-x", Target: url}, "change: add-x target: " + url, "change/add-x"},
		{Subject{Name: "plan", Target: url, Revision: "v2"}, "review: plan target: " + url + " rev: v2", "review/plan"},
	} {
		msg, err := ask(c.of, "")
		if err != nil {
			t.Fatalf("%+v: %v", c.of, err)
		}
		if firstLine(msg.Body) != c.first || msg.Header.Thread != c.where || msg.Header.Subject != c.first {
			t.Errorf("%+v: %q in %s", c.of, firstLine(msg.Body), msg.Header.Thread)
		}
	}
	for _, of := range []Subject{
		{Change: "add-x", Commit: "HEAD"},    // the change is not in that commit
		{Change: "add-x", Commit: "nowhere"}, // no such commit
		{Change: "add-x", Commit: "--all"},   // not an option for git
		{Change: "add-x", Commit: head, Target: url},
		{Change: "add-x", Revision: "v2"},
		{Name: "plan"},
		{Name: "plan", Commit: head},
		{Change: "add-x", Target: "a b"},
		{Change: "add-x", Target: url, Revision: "v\n2"},
	} {
		if _, err := ask(of, ""); !isUsage(err) {
			t.Errorf("%+v was not refused: %v", of, err)
		}
	}

	// A round on a target is open until its verdict, and the next one names a new revision.
	first, _ := ask(Subject{Name: "build", Target: "dist/app.zip", Revision: "1"}, "")
	id := first.Header.ID
	isOpen := func(id string) bool {
		open, err := Open(root, "engineer", true, Marks{})
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(open, func(r Request) bool { return r.ID == id })
	}
	if _, err := root.Reply("manager", id, "보는 중", "review_response"); err != nil {
		t.Fatal(err)
	}
	if !isOpen(id) {
		t.Fatal("closed without a verdict line")
	}
	verdict, err := Judge(root, "manager", id, "changes", "고칠 것")
	if err != nil {
		t.Fatal(err)
	}
	if isOpen(id) {
		t.Fatal("open after its verdict")
	}
	next, err := ask(Subject{Name: "build", Target: "dist/app.zip", Revision: "2"}, verdict.ID)
	if err != nil {
		t.Fatal(err)
	}
	if firstLine(next.Body) != "review: build target: dist/app.zip rev: 2" || !slices.Equal(next.Header.Refs, []string{verdict.ID}) || !isOpen(next.Header.ID) {
		t.Fatalf("next round: %+v %q", next.Header, next.Body)
	}
}

// 시나리오: 진행 상황만 보냈다 / 되물었다 / 이탈 이유 / 다른 사람의 답 — a reply that does not
// close a request says so on both sides, in the same words.
func TestARepliedRequestSaysWhatItStillWaitsFor(t *testing.T) {
	root := newRoot(t)
	send := func(kind, thread, body string) string {
		t.Helper()
		sent, err := root.Send("manager", []string{"engineer"}, body, mail.SendOptions{Kind: kind, Thread: thread})
		if err != nil {
			t.Fatal(err)
		}
		return sent.ID
	}
	reply := func(id string, opt mail.SendOptions) {
		t.Helper()
		if _, err := root.ReplyWith("engineer", id, "진행 중", opt); err != nil {
			t.Fatal(err)
		}
	}
	status, question := mail.SendOptions{Kind: "status"}, mail.SendOptions{Kind: "question"}
	deviation := mail.SendOptions{Kind: "status", Labels: []string{DeviationLabel}}
	want := map[string]string{}
	for _, opt := range []mail.SendOptions{status, question, deviation} {
		for _, r := range []struct{ kind, thread, body, status string }{
			{"question", "q/1", "왜?", "답함, 최종 답 대기"},
			{"decision", "decision/db", "어느 쪽?", "답함, 결정 대기"},
			{"review_request", "change/x", "change: x commit: abc1234", "답함, 판정 대기"},
			{"review_request", "", "봐 주세요", "답함, 판정 대기"},
			{"todo", "todo/a", "todo: a", Unverified},
		} {
			id := send(r.kind, r.thread, r.body)
			reply(id, opt)
			want[id] = r.status
		}
	}
	untouched := send("question", "q/2", "읽기만 했다")
	want[untouched] = NoAnswer
	// A message of someone who was not asked does not answer for the one who was.
	if _, err := root.Send("user", []string{"manager"}, "참고", mail.SendOptions{Kind: "status", Refs: []string{untouched}}); err != nil {
		t.Fatal(err)
	}
	for who, sent := range map[string]bool{"engineer": false, "manager": true} {
		got := openIDs(t, root, who, sent, nil)
		for id, status := range want {
			if got[id] != status {
				t.Errorf("%s (sent %v): %s is %q, want %q", who, sent, mail.ShortID(id), got[id], status)
			}
		}
	}

	// Several recipients: each one's own state.
	both, err := root.Send("manager", []string{"engineer", "user"}, "change: y commit: abc1234", mail.SendOptions{Kind: "review_request", Thread: "change/y"})
	if err != nil {
		t.Fatal(err)
	}
	reply(both.ID, status)
	if got := openIDs(t, root, "manager", true, nil)[both.ID]; got != "2명 중 0명 닫힘 · engineer 답함, 판정 대기 · user 답 없음" {
		t.Errorf("several: %q", got)
	}
}
