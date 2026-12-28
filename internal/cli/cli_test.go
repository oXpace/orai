package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/work"
)

const twoRoles = `schema = 2
session = "orai"

[roles.lead]
provider = "codex"

[roles.dev]
provider = "claude"
`

func clearEnv(t *testing.T) {
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "ORAI_") || strings.HasPrefix(key, "AM_") {
			t.Setenv(key, "")
			os.Unsetenv(key)
		}
	}
}

func newProject(t *testing.T, dir string) *project.Project {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "orai.toml"), []byte(twoRoles), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := mail.Init(mail.Root(p.MailRoot()), p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	return p
}

func asRole(t *testing.T, p *project.Project, role string) {
	t.Setenv("ORAI_ROLE", role)
	t.Setenv("ORAI_PROJECT", p.Root)
	t.Setenv("ORAI_SESSION", p.Config.Session)
	t.Setenv("AM_ME", role)
}

type result struct {
	code        int
	out, errOut string
}

func run(stdin string, argv ...string) result {
	var out, errOut bytes.Buffer
	code := Main(argv, strings.NewReader(stdin), &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func TestRoleIdentityIsRequiredAndCannotBeOverridden(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	if r := run("", "msg", "inbox", "--json"); r.code != 1 || !strings.Contains(r.errOut, "--as user") {
		t.Fatalf("outside a role without --as: %+v", r)
	}
	asRole(t, p, "lead")
	if r := run("", "msg", "inbox", "--as", "user", "--json"); r.code != 1 || !strings.Contains(r.errOut, "cannot override") {
		t.Fatalf("override: %+v", r)
	}
	t.Setenv("AM_ME", "dev")
	if r := run("", "msg", "inbox", "--json"); r.code != 1 || !strings.Contains(r.errOut, "incomplete") {
		t.Fatalf("mismatched identity: %+v", r)
	}
	t.Setenv("AM_ME", "lead")
	t.Setenv("ORAI_ROLE", "Bad Role")
	if r := run("", "msg", "inbox", "--json"); r.code != 1 {
		t.Fatalf("invalid role: %+v", r)
	}
}

func TestSendPeekReceiveReplyFlow(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	asRole(t, p, "lead")
	body := "@literal $(do-not-run) `literal`\n두 번째 줄"
	if r := run("", "msg", "send", "dev", "--kind", "question", "--body", body, "--json"); r.code != 0 {
		t.Fatalf("send %+v", r)
	}
	asRole(t, p, "dev")
	peek := run("", "msg", "inbox", "--peek", "--json")
	var listed []map[string]any
	if err := json.Unmarshal([]byte(peek.out), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("peek %+v", peek)
	}
	id := listed[0]["id"].(string)
	received := run("", "msg", "inbox", "--all", "--json")
	var drained struct {
		Drained []struct{ ID, Body, Thread string }
		Count   int
	}
	_ = json.Unmarshal([]byte(received.out), &drained)
	if drained.Count != 1 || strings.TrimRight(drained.Drained[0].Body, "\n") != body || drained.Drained[0].ID != id {
		t.Fatalf("drain %+v", received)
	}
	if r := run("answer\n근거", "msg", "reply", id, "--json"); r.code != 0 {
		t.Fatalf("reply via stdin %+v", r)
	}
	asRole(t, p, "lead")
	reply := run("", "msg", "inbox", "--all", "--json")
	if !strings.Contains(reply.out, `"kind": "answer"`) || !strings.Contains(reply.out, drained.Drained[0].Thread) {
		t.Fatalf("reply %s", reply.out)
	}
	if r := run("", "msg", "send", "dev", "--body", " ", "--json"); r.code != 1 {
		t.Fatalf("empty body %+v", r)
	}
	asRole(t, p, "dev")
	if r := run("", "msg", "reply", "missing", "--body", "x", "--json"); r.code == 0 {
		t.Fatal("reply to a missing id succeeded")
	}
	file := filepath.Join(t.TempDir(), "body.md")
	_ = os.WriteFile(file, []byte("파일 본문"), 0o600)
	asRole(t, p, "lead")
	run("", "msg", "send", "dev", "--file", file, "--json")
	run("", "msg", "send", "dev", "--body", "second", "--json")
	asRole(t, p, "dev")
	var pending []map[string]any
	_ = json.Unmarshal([]byte(run("", "msg", "inbox", "--peek", "--json").out), &pending)
	target := pending[0]["id"].(string)
	for _, extra := range [][]string{{"--peek"}, {"--limit", "1"}} {
		if r := run("", append([]string{"msg", "inbox", target, "--json"}, extra...)...); r.code != 1 {
			t.Fatalf("id with %v: %+v", extra, r)
		}
	}
	direct := run("", "msg", "inbox", target, "--json")
	if direct.code != 0 || !strings.Contains(direct.out, "파일 본문") {
		t.Fatalf("direct %+v", direct)
	}
	// A notification that arrives after the message was received must not hand the body
	// over again: the repeat read shows the header and a flag, and --again shows it all.
	repeat := run("", "msg", "inbox", target, "--json")
	var flagged struct {
		AlreadyReceived bool   `json:"already_received"`
		ReceivedAt      string `json:"received_at"`
		Notice          string
		Header          struct{ ID string }
	}
	if err := json.Unmarshal([]byte(repeat.out), &flagged); err != nil || repeat.code != 0 || !flagged.AlreadyReceived ||
		flagged.ReceivedAt == "" || flagged.Header.ID != target || strings.Contains(repeat.out, "파일 본문") ||
		!strings.Contains(flagged.Notice, "--again") {
		t.Fatalf("repeat read %+v", repeat)
	}
	if again := run("", "msg", "inbox", target, "--again", "--json"); again.code != 0 || !strings.Contains(again.out, "파일 본문") ||
		!strings.Contains(again.out, `"already_received": true`) {
		t.Fatalf("--again %+v", again)
	}
	if r := run("", "msg", "inbox", "--again", "--json"); r.code != 2 {
		t.Fatalf("--again without an ID: %+v", r)
	}
	var remaining []map[string]any
	_ = json.Unmarshal([]byte(run("", "msg", "inbox", "--peek", "--json").out), &remaining)
	if len(remaining) != 1 || remaining[0]["id"] == target {
		t.Fatalf("remaining %v", remaining)
	}
}

// blockingReader fails the test if the CLI tries to read an interactive terminal.
type blockingReader struct{ t *testing.T }

func (b blockingReader) Read([]byte) (int, error) {
	b.t.Fatal("interactive stdin must not be read")
	return 0, nil
}

func TestInteractiveStdinWithoutBodyIsRejectedBeforeReading(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	asRole(t, p, "lead")
	saved := isTerminal
	defer func() { isTerminal = saved }()
	isTerminal = func(io.Reader) bool { return true }
	for _, argv := range [][]string{{"msg", "send", "dev"}, {"msg", "reply", "message-id"}} {
		var out, errOut bytes.Buffer
		if code := Main(argv, blockingReader{t}, &out, &errOut); code != 1 ||
			!strings.Contains(errOut.String(), "--body, --file, or piped stdin") {
			t.Fatalf("%v: code %d %s", argv, code, errOut.String())
		}
	}
	if pending, _ := mail.Root(p.MailRoot()).Pending("dev"); len(pending) != 0 {
		t.Fatal("a message was sent")
	}
}

func TestUsageErrorsExitTwo(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	other := newProject(t, t.TempDir())
	asRole(t, p, "lead")
	for _, tc := range []struct {
		argv []string
		want string
	}{
		{[]string{"msg", "send", "senior", "--body", "x"}, "dev, lead, user"},
		{[]string{"msg", "inbox", "--project", other.Root}, "another project"},
		{[]string{"msg", "inbox", "--limit", "-1"}, "non-negative"},
		{[]string{"msg", "inbox", "--limit", "1"}, "--limit goes with --all"},
		{[]string{"msg", "inbox", "--all", "--headers"}, "--all takes only"},
		{[]string{"msg", "inbox", "--all", "--open"}, "--all takes only"},
		{[]string{"msg", "send", "dev", "--kind", "chat", "--body", "x"}, "--kind"},
	} {
		if r := run("", tc.argv...); r.code != 2 || !strings.Contains(r.errOut, tc.want) {
			t.Fatalf("%v: %+v", tc.argv, r)
		}
	}
}

func TestDesktopFromRoleWorktreeUsesMainCheckout(t *testing.T) {
	clearEnv(t)
	main := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", main, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q", "-b", "trunk")
	p := newProject(t, main)
	git("add", "orai.toml")
	git("commit", "-qm", "init")
	worktree := filepath.Join(main, ".worktrees", "dev")
	git("worktree", "add", "-q", "-b", "dev", worktree)
	t.Chdir(worktree)
	if r := run("", "msg", "send", "lead", "--as", "user", "--body", "from desktop", "--json"); r.code != 0 {
		t.Fatalf("send %+v", r)
	}
	pending, _ := mail.Root(p.MailRoot()).Pending("lead")
	if len(pending) != 1 {
		t.Fatalf("message did not reach the main checkout's mailbox: %v", pending)
	}
}

func TestRoleAliasAndVersion(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	if r := run("", "--project", p.Root, "senior"); r.code != 2 || !strings.Contains(r.errOut, `unknown role "senior"`) {
		t.Fatalf("alias %+v", r)
	}
	if r := run("", "--version"); r.code != 0 || !strings.HasPrefix(r.out, "orai ") {
		t.Fatalf("version %+v", r)
	}
	if r := run("", "status", "--project", p.Root, "--json"); r.code != 0 || !strings.Contains(r.out, `"role": "dev"`) {
		t.Fatalf("status %+v", r)
	}
}

func TestJobUsageErrorsExitTwo(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	for _, tc := range []struct {
		argv []string
		want string
	}{
		{[]string{"job", "run", "--project", p.Root}, "exactly one task"},
		{[]string{"job", "run", "a", "b", "--project", p.Root}, "exactly one task"},
		{[]string{"job", "run", "a", "b", "--project", p.Root}, "go after --"},
		{[]string{"job", "run", "--project", p.Root, "--", "a"}, "exactly one task"},
		{[]string{"job", "run", "a", "--timeout", "soon", "--project", p.Root}, "--timeout"},
		{[]string{"job", "show", "../../orai.toml", "--project", p.Root}, "not a job ID"},
		{[]string{"job", "list", "--wait-timeout", "1m", "--project", p.Root}, "orai job run"},
		{[]string{"job", "wait", "--project", p.Root}, "job wait <ID>"},
		{[]string{"job", "wait", "x", "--project", p.Root}, "not a job ID"},
		{[]string{"job", "wait", "x", "--timeout", "0s", "--project", p.Root}, "--timeout"},
		{[]string{"job", "wait", "x", "--wait-timeout", "1m", "--project", p.Root}, "orai job run"},
		{[]string{"job", "show", "x", "--timeout", "1m", "--project", p.Root}, "orai job wait"},
		{[]string{"job", "stop", "--project", p.Root}, "run|list|show"},
	} {
		if r := run("", tc.argv...); r.code != 2 || !strings.Contains(r.errOut, tc.want) {
			t.Fatalf("%v: %+v", tc.argv, r)
		}
	}
	if r := run("", "job", "list", "--project", p.Root); r.code != 0 || !strings.Contains(r.out, "no jobs yet") {
		t.Fatalf("empty list: %+v", r)
	}
}

func TestJobWaitExitsAsTheJobEnded(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	id := "2026-12-28T00-00-00.000Z_pid1_0123abcd"
	dir := filepath.Join(job.Dir(p), id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	record := func(status string) {
		data := `{"schema":1,"id":"` + id + `","task":"check","status":"` + status + `","cwd":"` + p.Root + `","worktree":"` + p.Root + `"}`
		if err := os.WriteFile(filepath.Join(dir, "job.json"), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, status := range []string{job.Passed, job.Failed, job.Changed, job.Timeout, job.WaitTimeout, job.Interrupted, job.Cancelled, job.SourceMismatch, job.Error} {
		record(status)
		code := 1
		if status == job.Passed {
			code = 0
		}
		if r := run("", "job", "wait", id, "--project", p.Root); r.code != code || !strings.HasPrefix(r.out, "job "+id+": "+status) {
			t.Fatalf("%s: %+v", status, r)
		}
	}
	// Nothing holds its lock: the Orai of this job is gone.
	record(job.Running)
	if r := run("", "job", "wait", id, "--project", p.Root); r.code != 1 || !strings.Contains(r.out, job.Interrupted) {
		t.Fatalf("a job without its Orai: %+v", r)
	}
	if r := run("", "job", "wait", strings.Replace(id, "0123", "9999", 1), "--project", p.Root); r.code != 1 || !strings.Contains(r.errOut, "no job") {
		t.Fatalf("an unknown job: %+v", r)
	}
	// Its Orai lives: the limit ends the wait, not the job.
	record(job.Running)
	alive, err := os.Create(filepath.Join(dir, "alive.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer alive.Close()
	if err := syscall.Flock(int(alive.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if r := run("", "job", "wait", id, "--timeout", "10ms", "--project", p.Root); r.code != 124 || !strings.Contains(r.out, "still running") {
		t.Fatalf("the limit: %+v", r)
	}
	if r := run("", "job", "wait", id, "--timeout", "10ms", "--json", "--project", p.Root); r.code != 124 || !strings.Contains(r.out, `"status": "running"`) {
		t.Fatalf("the limit as JSON: %+v", r)
	}
}

func TestTodoCommandsWriteTheFormat(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes", "add-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	asRole(t, p, "lead")
	if r := run("", "todo", "dev", "add-y"); r.code != 2 || !strings.Contains(r.errOut, "no change add-y") {
		t.Fatalf("missing change: %+v", r)
	}
	if r := run("", "todo", "nobody", "add-x"); r.code != 2 {
		t.Fatalf("unknown recipient: %+v", r)
	}
	r := run("", "todo", "dev", "add-x:1.2", "시나리오 1", "--json")
	if r.code != 0 {
		t.Fatalf("assign: %+v", r)
	}
	var sent mail.SendResult
	if err := json.Unmarshal([]byte(r.out), &sent); err != nil || sent.Thread != "change/add-x" || sent.Kind != "todo" {
		t.Fatalf("assign: %v %+v", err, sent)
	}
	asRole(t, p, "dev")
	if r := run("", "todo", "reject", sent.ID); r.code != 2 || !strings.Contains(r.errOut, "why") {
		t.Fatalf("reject without reason: %+v", r)
	}
	if r := run("", "todo", "accept", sent.ID); r.code != 0 || !strings.Contains(r.out, "replied") {
		t.Fatalf("accept: %+v", r)
	}
	if r := run("", "todo", "list"); r.code != 0 || !strings.Contains(r.out, "수락") || !strings.Contains(r.out, "from lead") {
		t.Fatalf("list: %+v", r)
	}
	asRole(t, p, "lead")
	if r := run("", "todo", "list"); !strings.Contains(r.out, "to dev") || !strings.Contains(r.out, "수락") {
		t.Fatalf("lead list: %+v", r)
	}
}

// 시나리오: 받지 않고 머리말 보기 / 같은 thread에 다시 답하기
func TestHeadersListingAndReplyByThread(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	if r := run("", "todo", "dev", "--name", "add-x", "자세한 완료 조건"); r.code != 0 {
		t.Fatalf("todo: %+v", r)
	}
	asRole(t, p, "dev")
	for _, flag := range []string{"--headers", "--peek"} {
		r := run("", "inbox", flag)
		if r.code != 0 || !strings.Contains(r.out, "todo: add-x") || strings.Contains(r.out, "자세한 완료 조건") ||
			!strings.Contains(r.out, "unanswered: 1 todo") || !strings.Contains(r.out, "one at a time") {
			t.Fatalf("%s: %+v", flag, r)
		}
	}
	if pending, _ := mail.Root(p.MailRoot()).Pending("dev"); len(pending) != 1 {
		t.Fatal("listing headers received the message")
	}
	if r := run("", "reply", "--thread", "todo/add-x", "확인했다"); r.code != 0 || !strings.Contains(r.out, "replied") {
		t.Fatalf("reply --thread: %+v", r)
	}
	if r := run("", "reply", "--thread", "change/none", "x"); r.code == 0 {
		t.Fatalf("reply to an empty thread: %+v", r)
	}
	if r := run("", "todo", "list", "--job", "x"); r.code != 2 {
		t.Fatalf("--job on list: %+v", r)
	}
	if r := run("", "reply", "--thread", "todo/add-x", "x", "y"); r.code != 2 {
		t.Fatalf("an ID with --thread: %+v", r)
	}
}

// 시나리오: 바뀐 이름에게서 받은 메시지에 답하기
// 시나리오: 지운 이름으로 보내기
func TestSendingToARetiredNameSaysWhatBecameOfIt(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	p := newProject(t, dir)
	root := mail.Root(p.MailRoot())
	sent, err := root.Send("dev", []string{"lead"}, "change: add-x commit: abc", mail.SendOptions{Kind: "review_request", Thread: "change/add-x"})
	if err != nil {
		t.Fatal(err)
	}
	// The person renames dev to engineer in orai.toml, then carries what dev left.
	renamed := strings.Replace(twoRoles, "[roles.dev]", "[roles.engineer]", 1)
	if err := os.WriteFile(filepath.Join(dir, "orai.toml"), []byte(renamed), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if r := run("", "role", "rename", "dev", "engineer"); r.code != 0 {
		t.Fatalf("rename: %+v", r)
	}
	p, _ = project.Load(dir)
	asRole(t, p, "lead")
	r := run("", "reply", sent.ID, "판정: 승인")
	if r.code == 0 || !strings.Contains(r.errOut, "renamed to engineer") {
		t.Fatalf("reply to the old name: %+v", r)
	}
	if pending, _ := root.Pending("engineer"); len(pending) != 0 {
		t.Fatalf("the reply was delivered anyway: %v", pending)
	}

	// Removing records the archive instead.
	removed := strings.Replace(renamed, "[roles.engineer]", "[roles.qa]", 1)
	os.WriteFile(filepath.Join(dir, "orai.toml"), []byte(removed), 0o644)
	clearEnv(t)
	if r := run("", "role", "remove", "engineer"); r.code != 0 {
		t.Fatalf("remove: %+v", r)
	}
	asRole(t, p, "lead")
	r = run("", "send", "engineer", "안녕")
	if r.code != 2 || !strings.Contains(r.errOut, "engineer was removed") || !strings.Contains(r.errOut, ".orai/archive/engineer-") {
		t.Fatalf("send to a removed name: %+v", r)
	}
}

// 시나리오: 두 역할에게 보내기
// 시나리오: thread 없이 여럿
func TestSendToSeveralRecipients(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	p := newProject(t, dir)
	t.Chdir(dir)
	root := mail.Root(p.MailRoot())
	if r := run("", "send", "lead,dev", "--as", "user", "결과"); r.code != 2 || !strings.Contains(r.errOut, "--thread") {
		t.Fatalf("without a thread: %+v", r)
	}
	if r := run("", "send", "lead, dev,ghost", "--as", "user", "--thread", "change/add-x", "결과"); r.code != 2 {
		t.Fatalf("an unknown recipient: %+v", r)
	}
	for _, h := range []string{"lead", "dev"} {
		if pending, _ := root.Pending(h); len(pending) != 0 {
			t.Fatalf("%s got a refused message: %v", h, pending)
		}
	}
	r := run("", "send", "lead,dev,lead", "--as", "user", "--thread", "change/add-x", "결과")
	if r.code != 0 || !strings.Contains(r.out, "to lead, dev") {
		t.Fatalf("send: %+v", r)
	}
	lead, _ := root.Pending("lead")
	dev, _ := root.Pending("dev")
	if len(lead) != 1 || len(dev) != 1 || lead[0] != dev[0] {
		t.Fatalf("lead %v dev %v", lead, dev)
	}
}

// 시나리오: 알림 하나의 세 ID
func TestInboxTakesSeveralIDs(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	root := mail.Root(p.MailRoot())
	a, _ := root.Send("lead", []string{"dev"}, "첫째", mail.SendOptions{Kind: "status"})
	b, _ := root.Send("lead", []string{"dev"}, "둘째", mail.SendOptions{Kind: "status"})
	asRole(t, p, "dev")
	if r := run("", "inbox", b.ID); r.code != 0 {
		t.Fatalf("receive B: %+v", r)
	}
	r := run("", "inbox", a.ID, b.ID, "deadbeef")
	if r.code != 1 || !strings.Contains(r.out, "첫째") || !strings.Contains(r.out, "already received") ||
		strings.Contains(r.out, "둘째") || !strings.Contains(r.out, "deadbeef") {
		t.Fatalf("three IDs: %+v", r)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 0 {
		t.Fatalf("A was not received: %v", pending)
	}
	r = run("", "inbox", a.ID, "deadbeef", "--json")
	var records []map[string]any
	if err := json.Unmarshal([]byte(r.out), &records); err != nil || len(records) != 2 || records[0]["already_received"] != true || records[1]["error"] == nil {
		t.Fatalf("json: %v %+v", err, r)
	}
}

// 시나리오: 읽은 질문 뒤에 참고 메시지가 왔다 / 처리 표시 (list-open-requests)
func TestInboxOpenFindsARequestReadButNotAnswered(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	if r := run("", "send", "dev", "--kind", "question", "--thread", "q/1", "배포해도 되나?"); r.code != 0 {
		t.Fatalf("question: %+v", r)
	}
	if r := run("", "send", "dev", "--kind", "status", "--thread", "q/1", "참고: CI 통과"); r.code != 0 {
		t.Fatalf("note: %+v", r)
	}
	asRole(t, p, "dev")
	if r := run("", "inbox", "--all"); r.code != 0 || !strings.Contains(r.out, "unanswered: 1 question (orai inbox --open)") {
		t.Fatalf("inbox: %+v", r)
	}
	if r := run("", "inbox", "--all"); r.code != 0 || strings.Contains(r.out, "배포해도") {
		t.Fatalf("second inbox: %+v", r)
	}
	r := run("", "inbox", "--open")
	if r.code != 0 || !strings.Contains(r.out, "from lead  question  q/1") || !strings.Contains(r.out, "[답 없음 · ") ||
		strings.Contains(r.out, "배포해도") || strings.Contains(r.out, "참고") {
		t.Fatalf("open: %+v", r)
	}
	var open []map[string]any
	if r := run("", "inbox", "--open", "--json"); json.Unmarshal([]byte(r.out), &open) != nil || len(open) != 1 {
		t.Fatalf("open json: %+v", r)
	}
	id, _ := open[0]["id"].(string)
	before := tree(t, p.MailRoot())
	if r := run("", "inbox", "--close", mail.ShortID(id)); r.code != 0 || !strings.Contains(r.out, "no message was sent") {
		t.Fatalf("close: %+v", r)
	}
	if after := tree(t, p.MailRoot()); after != before {
		t.Fatalf("closing touched the mailboxes:\n%s\n%s", before, after)
	}
	if r := run("", "inbox", "--open"); r.code != 0 || !strings.Contains(r.out, "no received request is open") {
		t.Fatalf("after close: %+v", r)
	}
	asRole(t, p, "lead")
	if r := run("", "inbox", "--open", "--sent"); r.code != 0 || !strings.Contains(r.out, "to dev  question") {
		t.Fatalf("sent: %+v", r)
	}
	for _, args := range [][]string{{"inbox", "--sent"}, {"inbox", "--open", "--close", "x"}, {"inbox", "--open", "--headers"}, {"inbox", "--open", id}} {
		if r := run("", args...); r.code != 2 {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	if r := run("", "inbox", "--close", id); r.code != 1 {
		t.Fatalf("closing a request one sent: %+v", r)
	}
}

// 시나리오: 지난 요청을 한 번에 닫는다 (#98, #106)
func TestInboxClosesManyRequestsByIDOrCondition(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	var ids []string
	for i, thread := range []string{"q/1", "q/2", "q/3", "old/1", "old/2"} {
		r := run("", "send", "dev", "--kind", "question", "--thread", thread, "--json", fmt.Sprintf("질문 %d", i))
		var sent map[string]any
		if r.code != 0 || json.Unmarshal([]byte(r.out), &sent) != nil {
			t.Fatalf("send: %+v", r)
		}
		ids = append(ids, sent["id"].(string))
	}
	run("", "send", "dev", "--kind", "todo", "--thread", "task/a", "정리")
	asRole(t, p, "dev")
	before := tree(t, p.MailRoot())
	if r := run("", "inbox", "--close", mail.ShortID(ids[0]), mail.ShortID(ids[1])); r.code != 0 || !strings.Contains(r.out, "closed 2 request(s)") {
		t.Fatalf("close two: %+v", r)
	}
	if r := run("", "inbox", "--close="+mail.ShortID(ids[2])); r.code != 0 || !strings.Contains(r.out, "closed "+mail.ShortID(ids[2])) {
		t.Fatalf("close with =: %+v", r)
	}
	if r := run("", "inbox", "--open", "--kind", "todo"); r.code != 0 || !strings.Contains(r.out, "task/a") || strings.Contains(r.out, "question") {
		t.Fatalf("open --kind: %+v", r)
	}
	if r := run("", "inbox", "--open", "--limit", "1"); r.code != 0 || strings.Count(r.out, "from lead") != 1 {
		t.Fatalf("open --limit: %+v", r)
	}
	r := run("", "inbox", "--close", "--kind", "question", "--before", "2999-01-01", "--dry-run")
	if r.code != 0 || !strings.Contains(r.out, "would close 2 request(s)") || !strings.Contains(r.out, "old/1") {
		t.Fatalf("dry run: %+v", r)
	}
	if r := run("", "inbox", "--open", "--json"); !strings.Contains(r.out, "old/2") {
		t.Fatalf("dry run changed something: %+v", r)
	}
	if r := run("", "inbox", "--close", "--kind", "question", "--before", "2999-01-01"); r.code != 0 || !strings.Contains(r.out, "closed 2 request(s)") {
		t.Fatalf("close by condition: %+v", r)
	}
	if r := run("", "inbox", "--close", "--since", "1d", "--thread", "task/a"); r.code != 0 || !strings.Contains(r.out, "closed") {
		t.Fatalf("close since: %+v", r)
	}
	if r := run("", "inbox", "--open"); !strings.Contains(r.out, "no received request is open") {
		t.Fatalf("after closing: %+v", r)
	}
	if after := tree(t, p.MailRoot()); after != before {
		t.Fatalf("closing touched the mailboxes:\n%s\n%s", before, after)
	}
	for _, args := range [][]string{{"inbox", "--close"}, {"inbox", "--close", "x", "--kind", "todo"}, {"inbox", "--close", "--before", "yesterday"},
		{"inbox", "--open", "--kind", "status"}, {"inbox", "--open", "--dry-run"}, {"inbox", "--kind", "todo"}} {
		if r := run("", args...); r.code != 2 {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	asRole(t, p, "lead")
	if r := run("", "inbox", "--close", "--sent", "--before", "2999-01-01"); r.code != 0 || !strings.Contains(r.out, "closed 6 request(s)") {
		t.Fatalf("close sent: %+v", r)
	}
	if r := run("", "inbox", "--open", "--sent"); !strings.Contains(r.out, "no request you sent is open") {
		t.Fatalf("sent after closing: %+v", r)
	}
}

// 시나리오: 열린 요청이 많으면 일괄 정리를 안내한다
func TestUnansweredSuggestsABulkCloseWhenMany(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	for i := range 10 {
		run("", "send", "dev", "--kind", "question", "--thread", fmt.Sprintf("q/%d", i), "왜?")
	}
	asRole(t, p, "dev")
	if r := run("", "inbox"); r.code != 0 || !strings.Contains(r.out, "unanswered: 10 question") || !strings.Contains(r.out, "orai inbox --close --before 14d --dry-run") {
		t.Fatalf("inbox: %+v", r)
	}
}

// tree lists the files under dir with their sizes, to show nothing changed.
func tree(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			info, _ := d.Info()
			lines = append(lines, fmt.Sprintf("%s %d", path, info.Size()))
		}
		return nil
	})
	return strings.Join(lines, "\n")
}

// Contract tests for send-todo-batch (openspec work-actions).
func TestTodoBatchHandsOverSeveralTodos(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes", "add-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	asRole(t, p, "lead")
	root := mail.Root(p.MailRoot())

	// 시나리오: 잘못된 항목이 하나 있다
	bad := `[{"to":"dev","change":"add-x","task":"1.1"},{"to":"nobody","name":"x","body":"b"},{"to":"user","change":"add-y"}]`
	r := run(bad, "todo", "--batch", "-")
	if r.code != 2 || !strings.Contains(r.errOut, "item 2:") || !strings.Contains(r.errOut, "item 3:") || strings.Contains(r.errOut, "item 1:") {
		t.Fatalf("bad batch: %+v", r)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 0 {
		t.Fatalf("a bad batch sent %v", pending)
	}
	for _, input := range []string{`{}`, `[]`, `[{"to":"dev","change":"add-x","extra":1}]`, `[{"to":"dev","name":"a","task":"1"}]`} {
		if r := run(input, "todo", "--batch", "-"); r.code != 2 {
			t.Fatalf("%s: %+v", input, r)
		}
	}

	// 시나리오: 두 역할에 서로 다른 과제 / 다시 실행한다
	first := `[{"to":"dev","change":"add-x","task":"1.1"}]`
	r = run(first, "todo", "--batch", "-", "--json")
	var once []work.BatchResult
	if r.code != 0 || json.Unmarshal([]byte(r.out), &once) != nil || len(once) != 1 || once[0].Result != "sent" {
		t.Fatalf("first: %+v", r)
	}
	list := filepath.Join(p.Root, "list.json")
	both := `[{"to":"dev","change":"add-x","task":"1.1"},{"to":"user","name":"check-a","body":"확인할 것"}]`
	if err := os.WriteFile(list, []byte(both), 0o644); err != nil {
		t.Fatal(err)
	}
	r = run("", "todo", "--batch", list)
	if r.code != 0 || !strings.Contains(r.out, "skipped  dev  change/add-x  "+mail.ShortID(once[0].ID)) ||
		!strings.Contains(r.out, "sent     user  todo/check-a  ") {
		t.Fatalf("again: %+v", r)
	}
	devMail, _ := root.Pending("dev")
	if len(devMail) != 1 {
		t.Fatalf("dev got %v", devMail)
	}
	msg, err := root.Original("dev", devMail[0])
	if err != nil || msg.Header.Kind != "todo" || msg.Header.Thread != "change/add-x" || !strings.HasPrefix(msg.Body, "change: add-x task: 1.1\n") {
		t.Fatalf("dev's todo: %+v %v", msg, err)
	}
	userMail, _ := root.Pending("user")
	if msg, _ := root.Original("user", userMail[0]); msg.Header.Thread != "todo/check-a" || !strings.Contains(msg.Body, "확인할 것") {
		t.Fatalf("user's todo: %+v", msg)
	}
	if r := run("", "todo", "--batch", list, "dev"); r.code != 2 {
		t.Fatalf("batch with a recipient: %+v", r)
	}
}

// Contract tests for track-requests-per-recipient (openspec work-actions, message-commands).
func TestTodoToSeveralAndPartialDelivery(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes", "add-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	asRole(t, p, "lead")
	root := mail.Root(p.MailRoot())

	// 시나리오: 두 역할에 같은 todo
	r := run("", "todo", "dev,user", "add-x:1.2", "--json")
	var sent mail.SendResult
	if r.code != 0 || json.Unmarshal([]byte(r.out), &sent) != nil || strings.Join(sent.To, ",") != "dev,user" {
		t.Fatalf("todo to two: %+v", r)
	}
	for _, who := range []string{"dev", "user"} {
		msg, err := root.Original(who, sent.ID)
		if err != nil || msg.Header.Thread != "change/add-x" || !strings.HasPrefix(msg.Body, "change: add-x task: 1.2\n") {
			t.Fatalf("%s: %+v %v", who, msg, err)
		}
	}
	if r := run("", "todo", "dev,nobody", "add-x"); r.code != 2 {
		t.Fatalf("unknown recipient: %+v", r)
	}

	// 시나리오: 일부만 배달됐다 — user's inbox cannot be written.
	tmp := filepath.Join(p.MailRoot(), "agents", "user", "inbox", "tmp")
	if os.Getuid() == 0 {
		t.Skip("permissions do not stop root")
	}
	if err := os.Chmod(tmp, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(tmp, 0o700) })
	r = run("", "send", "dev,user", "--thread", "t", "--kind", "todo", "hi", "--json")
	var partial mail.SendResult
	if r.code != 1 || json.Unmarshal([]byte(r.out), &partial) != nil || partial.Delivery == nil ||
		strings.Join(partial.Delivery.Delivered, ",") != "dev" || partial.Delivery.Failed != "user" {
		t.Fatalf("partial send: %+v", r)
	}
	undelivered, err := work.LoadUndelivered(undeliveredPath(p, "lead"))
	if err != nil || strings.Join(undelivered[partial.ID], ",") != "user" {
		t.Fatalf("undelivered %v %v", undelivered, err)
	}
	if r := run("", "send", "dev,user", "--thread", "t", "hi"); r.code != 1 || !strings.Contains(r.out, "delivered to dev") ||
		!strings.Contains(r.out, "not to user") {
		t.Fatalf("partial send text: %+v", r)
	}

	// 시나리오: 여러 수신자 항목이 일부만 배달됐다
	list := `[{"to":"dev,user","name":"check-b","body":"확인"}]`
	r = run(list, "todo", "--batch", "-", "--json")
	var first []work.BatchResult
	if r.code != 1 || json.Unmarshal([]byte(r.out), &first) != nil || first[0].Result != "partial" || first[0].Delivery == nil {
		t.Fatalf("partial batch: %+v", r)
	}
	os.Chmod(tmp, 0o700)
	devBefore, _ := root.Pending("dev")
	r = run(list, "todo", "--batch", "-", "--json")
	var again []work.BatchResult
	if r.code != 0 || json.Unmarshal([]byte(r.out), &again) != nil || again[0].Result != "sent" || again[0].To != "user" {
		t.Fatalf("batch again: %+v", r)
	}
	if devAfter, _ := root.Pending("dev"); len(devAfter) != len(devBefore) {
		t.Fatalf("dev got the todo twice: %v → %v", devBefore, devAfter)
	}
	if r := run(list, "todo", "--batch", "-"); r.code != 0 || !strings.HasPrefix(r.out, "skipped") {
		t.Fatalf("batch third: %+v", r)
	}
}

// Contract tests for follow-up-open-requests (openspec message-commands, work-actions).
func TestStaleSettleAndFollowUp(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes", "add-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	asRole(t, p, "lead")
	root := mail.Root(p.MailRoot())

	// 시나리오: 오래 머문 요청만 — a request sent now has not waited three days.
	if r := run("", "todo", "dev", "add-x", "--follow-up", "1h", "--json"); r.code != 0 {
		t.Fatalf("todo with follow-up: %+v", r)
	}
	if r := run("", "inbox", "--open", "--sent", "--stale", "3d"); r.code != 0 || !strings.Contains(r.out, "no request you sent is open that matches") {
		t.Fatalf("stale: %+v", r)
	}
	if r := run("", "inbox", "--open", "--sent"); r.code != 0 || !strings.Contains(r.out, "[답 없음 · 1분]") {
		t.Fatalf("age in the line: %+v", r)
	}
	if r := run("", "inbox", "--open", "--stale", "soon"); r.code != 2 {
		t.Fatalf("bad stale: %+v", r)
	}

	// 시나리오: 여러 받는 사람
	if r := run("", "todo", "dev,user", "add-x", "--follow-up", "1h"); r.code != 2 {
		t.Fatalf("follow-up to two: %+v", r)
	}

	// 시나리오: 시한까지 닫히지 않았다 — make the timer due, then receive.
	timers, _ := filepath.Glob(root.Path("agents", "lead", "follow-ups", "*.json"))
	if len(timers) != 1 {
		t.Fatalf("timers %v", timers)
	}
	data, _ := os.ReadFile(timers[0])
	var timer map[string]any
	json.Unmarshal(data, &timer)
	timer["due"] = "2000-01-01T00:00:00Z"
	data, _ = json.Marshal(timer)
	os.WriteFile(timers[0], data, 0o600)
	r := run("", "inbox")
	if r.code != 0 || !strings.Contains(r.out, "Still open with dev") {
		t.Fatalf("notice on inbox: %+v", r)
	}

	// 시나리오: 오래된 보낸 요청 정리 / 받는 사람으로 좁힌다
	if r := run("", "send", "user", "--kind", "question", "--thread", "q/1", "왜?"); r.code != 0 {
		t.Fatalf("question: %+v", r)
	}
	if r := run("", "inbox", "--settle"); r.code != 2 {
		t.Fatalf("settle without --before: %+v", r)
	}
	r = run("", "inbox", "--settle", "--before", "2999-01-01", "--to", "dev", "--dry-run")
	if r.code != 0 || !strings.Contains(r.out, "dev  change/add-x") || strings.Contains(r.out, "user") || !strings.Contains(r.out, "would send 1 marker") {
		t.Fatalf("settle dry run: %+v", r)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 1 {
		t.Fatalf("a dry run sent something: %v", pending)
	}
	if r := run("", "inbox", "--settle", "--before", "2999-01-01", "--to", "dev"); r.code != 0 || !strings.Contains(r.out, "sent 1 marker") {
		t.Fatalf("settle: %+v", r)
	}
	r = run("", "inbox", "--open", "--sent", "--json")
	var open []work.Request
	if r.code != 0 || json.Unmarshal([]byte(r.out), &open) != nil || len(open) != 1 || open[0].With != "user" || open[0].Since == "" {
		t.Fatalf("after settling dev: %+v", r)
	}
	asRole(t, p, "dev")
	if r := run("", "inbox", "--open"); r.code != 0 || !strings.Contains(r.out, "no received request is open") {
		t.Fatalf("dev after settling: %+v", r)
	}
}

// 시나리오: 오래된 요청 일괄 정리 / ID로 직접 닫기 (고정 지시)
func TestBulkCloseLeavesStandingOrders(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	order, _ := root.Send("lead", []string{"dev"}, "늘 지킬 것", mail.SendOptions{Kind: "todo", Thread: "rules", Labels: []string{"standing-order"}})
	root.Send("lead", []string{"dev"}, "이번 일", mail.SendOptions{Kind: "todo", Thread: "task/a"})
	asRole(t, p, "dev")
	r := run("", "inbox", "--close", "--before", "2999-01-01", "--dry-run")
	if r.code != 0 || !strings.Contains(r.out, "would close 1 request(s)") || !strings.Contains(r.out, "left 1 pinned, standing-order or handoff") {
		t.Fatalf("dry run: %+v", r)
	}
	if r := run("", "inbox", "--close", "--before", "2999-01-01"); r.code != 0 || !strings.Contains(r.out, mail.ShortID(order.ID)) {
		t.Fatalf("close: %+v", r)
	}
	if r := run("", "inbox", "--open"); !strings.Contains(r.out, "rules") || strings.Contains(r.out, "task/a") {
		t.Fatalf("the standing order must stay open: %+v", r)
	}
	if r := run("", "inbox", "--close", mail.ShortID(order.ID)); r.code != 0 {
		t.Fatalf("close by ID: %+v", r)
	}
	if r := run("", "inbox", "--open"); !strings.Contains(r.out, "no received request is open") {
		t.Fatalf("after closing by ID: %+v", r)
	}
}

// setup --apply runs alone and refuses what it cannot take (#100).
func TestSetupApplyUsage(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	for _, args := range [][]string{
		{"setup", "--apply", "nope", "--project", p.Root},
		{"setup", "--user-scope", "--project", p.Root},
		{"setup", "--apply", "x", "--role", "a=codex", "--project", p.Root},
	} {
		if r := run("", args...); r.code != 2 {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	asRole(t, p, "dev") // a role session may apply what it names
	if r := run("", "setup", "--apply", "nope", "--project", p.Root); r.code != 2 || !strings.Contains(r.errOut, "nothing to apply") {
		t.Fatalf("role session: %+v", r)
	}
}

// A Stop hook that exits 2 keeps Claude from ending the turn, so the turn hooks never
// fail, not even on a broken orai.toml; SessionStart still reports the problem.
func TestTurnHooksNeverFail(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "orai.toml"), []byte("schema = ["), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORAI_PROJECT", dir)
	t.Setenv("ORAI_ROLE", "dev")
	t.Setenv("ORAI_RUN_NONCE", "n1")
	for _, name := range []string{"Stop", "Interrupt", "StopFailure"} {
		if r := run(`{"hook_event_name":"`+name+`","session_id":"x"}`, "_capture"); r.code != 0 || r.errOut != "" {
			t.Fatalf("%s: %+v", name, r)
		}
	}
	if r := run(`{"hook_event_name":"SessionStart","session_id":"x"}`, "_capture"); r.code == 0 {
		t.Fatalf("SessionStart: %+v", r)
	}
}

// 시나리오: 긴 보고와 짧은 승인 회신 (#180) — a bare inbox lists and receives nothing;
// only the message opened by ID leaves the list.
func TestBareInboxListsWithoutReceiving(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	root := mail.Root(p.MailRoot())
	report, _ := root.Send("lead", []string{"dev"}, "진행 보고\n"+strings.Repeat("긴 줄\n", 200), mail.SendOptions{Kind: "status", Subject: "진행 보고"})
	approval, _ := root.Send("lead", []string{"dev"}, "승인한다", mail.SendOptions{Kind: "status", Subject: "승인"})
	asRole(t, p, "dev")
	before := tree(t, p.MailRoot())
	for i := 0; i < 2; i++ {
		r := run("", "inbox")
		if r.code != 0 || !strings.Contains(r.out, report.ID) ||
			!strings.Contains(r.out, "승인") || strings.Contains(r.out, "긴 줄") || strings.Contains(r.out, "승인한다") ||
			!strings.Contains(r.out, "orai inbox <ID>") {
			t.Fatalf("list %d: %+v", i, r)
		}
	}
	if after := tree(t, p.MailRoot()); after != before {
		t.Fatalf("listing touched the mailbox:\n%s\n%s", before, after)
	}
	if r := run("", "inbox", report.ID); r.code != 0 || !strings.Contains(r.out, "긴 줄") {
		t.Fatalf("open report: %+v", r)
	}
	r := run("", "inbox")
	if r.code != 0 || strings.Contains(r.out, report.ID) || !strings.Contains(r.out, approval.ID) {
		t.Fatalf("after opening the report: %+v", r)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 1 || pending[0] != approval.ID {
		t.Fatalf("pending %v", pending)
	}
	// The old drain is still there, by name.
	if r := run("", "inbox", "--all"); r.code != 0 || !strings.Contains(r.out, "승인한다") {
		t.Fatalf("--all: %+v", r)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 0 {
		t.Fatalf("--all left %v", pending)
	}
}

// mailHas reports whether some message file under the mail root has text in it.
func mailHas(t *testing.T, dir, text string) bool {
	t.Helper()
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".md") {
			if data, _ := os.ReadFile(path); strings.Contains(string(data), text) {
				found = true
			}
		}
		return nil
	})
	return found
}

// 시나리오: 본문 자리의 `-`는 stdin이다 (#179)
func TestDashBodyReadsStdin(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	root := mail.Root(p.MailRoot())
	asRole(t, p, "lead")
	for i, argv := range [][]string{
		{"send", "dev", "--kind", "question", "--thread", "q/1", "-"},
		{"todo", "dev", "--name", "dash-task", "-"},
	} {
		body := fmt.Sprintf("본문 %d\n둘째 줄", i)
		if r := run(body, argv...); r.code != 0 || !mailHas(t, p.MailRoot(), body) {
			t.Fatalf("%v: %+v", argv, r)
		}
	}
	review, _ := root.Send("lead", []string{"dev"}, "review: x\n\n검토 부탁", mail.SendOptions{Kind: "review_request", Thread: "change/x"})
	asRole(t, p, "dev")
	pending, _ := root.Pending("dev")
	var question, todo string
	for _, id := range pending {
		h := root.Head("dev", id)
		switch h.Kind {
		case "question":
			question = id
		case "todo":
			todo = id
		}
	}
	for i, argv := range [][]string{
		{"reply", question, "-"},
		{"reply", "--thread", "q/1", "-"},
		{"todo", "block", todo, "-"},
		{"todo", "done", todo, "-"},
		{"review", "approve", review.ID, "-"},
		{"handoff", "-"},
	} {
		body := fmt.Sprintf("stdin 본문 %d\n끝", i)
		if r := run(body, argv...); r.code != 0 || !mailHas(t, p.MailRoot(), body) && !strings.Contains(run("", "handoff", "--show").out, body) {
			t.Fatalf("%v: %+v", argv, r)
		}
	}
	if r := run("x", "send", "lead", "-", "--body", "y"); r.code == 0 || !strings.Contains(r.errOut, "give the body once") {
		t.Fatalf("- with --body: %+v", r)
	}
	if r := run("x", "todo", "lead", "--name", "n", "-", "--file", "nope"); r.code == 0 || !strings.Contains(r.errOut, "give the body once") {
		t.Fatalf("todo - with --file: %+v", r)
	}
	saved := isTerminal
	defer func() { isTerminal = saved }()
	isTerminal = func(io.Reader) bool { return true }
	for _, argv := range [][]string{{"send", "lead", "-"}, {"reply", question, "-"}, {"todo", "lead", "--name", "t", "-"}, {"todo", "done", todo, "-"}} {
		var out, errOut bytes.Buffer
		if code := Main(argv, blockingReader{t}, &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "terminal") {
			t.Fatalf("%v on a terminal: %d %s", argv, code, errOut.String())
		}
	}
}
