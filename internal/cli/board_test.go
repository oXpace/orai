package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/work"
)

// Contract tests for add-work-board (openspec work-board, work-status).

type boardRequest struct {
	ID, Kind, From, To, Thread, Status string
	Late                               bool
	Reasons                            []struct{ Code, Text string }
	Next                               string
}

type boardJSON struct {
	Me   string
	Mine *struct {
		New      *int
		Requests []boardRequest
	}
	Stalled, Waiting []boardRequest
	Changes          []struct {
		Name             string
		Completed, Total int
		Complete         bool
		Roles            []string
	}
	Jobs    []struct{ ID, Task, Status string }
	Unknown []struct{ Group, What, Reason string }
}

func boardProject(t *testing.T) (*project.Project, mail.Root) {
	t.Helper()
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	return p, mail.Root(p.MailRoot())
}

func lookBoard(t *testing.T) (string, boardJSON) {
	t.Helper()
	text, raw := run("", "board"), run("", "board", "--json")
	var b boardJSON
	if err := json.Unmarshal([]byte(raw.out), &b); text.code != 0 || raw.code != 0 || err != nil {
		t.Fatalf("board: %+v\n%+v\n%v", text, raw, err)
	}
	return text.out, b
}

// group is one section of the text, its title line included ("" when absent).
func group(text, title string) string {
	var lines []string
	in := false
	for _, line := range strings.Split(text, "\n") {
		if line != "" && !strings.HasPrefix(line, " ") {
			in = line == title || strings.HasPrefix(line, title+" ")
		}
		if in {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func send(t *testing.T, root mail.Root, from, to, kind, thread, body string) mail.SendResult {
	t.Helper()
	sent, err := root.Send(from, []string{to}, body, mail.SendOptions{Kind: kind, Thread: thread})
	if err != nil {
		t.Fatal(err)
	}
	return sent
}

// running makes role look like a running session whose notifications land.
func running(t *testing.T, p *project.Project, role string, notified map[string]any) {
	t.Helper()
	files := p.RoleFiles(role)
	lock, err := state.RoleLock(files)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lock.Close() })
	provider := p.Config.Roles[role].Provider
	for path, value := range map[string]map[string]any{
		files.State():            {"provider": provider, "nonce": "n1", "status": "running", "session_id": "s1", "captured_at": 1.0},
		files.Delivery(provider): {"nonce": "n1", "ready": true, "notified": notified},
	} {
		if err := state.WriteJSON(path, value); err != nil {
			t.Fatal(err)
		}
	}
}

// backdate rewrites when the message id was created, in every copy of it.
func backdate(t *testing.T, root mail.Root, id string, ago time.Duration) {
	t.Helper()
	created := regexp.MustCompile(`"created": "[^"]*"`)
	copies, _ := filepath.Glob(root.Path("agents", "*", "*", "*", id+".md"))
	if len(copies) == 0 {
		t.Fatalf("no copy of %s", id)
	}
	for _, path := range copies {
		data, _ := os.ReadFile(path)
		stamp := time.Now().Add(-ago).UTC().Format(time.RFC3339Nano)
		os.WriteFile(path, created.ReplaceAll(data, []byte(`"created": "`+stamp+`"`)), 0o600)
	}
}

func ids(requests []boardRequest) string {
	var out []string
	for _, r := range requests {
		out = append(out, r.ID)
	}
	return strings.Join(out, " ")
}

// 시나리오: 역할 세션 밖 / 역할 세션 / user가 받은 요청
func TestBoardShowsWhoWaitsForWhom(t *testing.T) {
	p, root := boardProject(t)
	running(t, p, "dev", nil)
	running(t, p, "lead", nil)
	todo := send(t, root, "user", "dev", "todo", "todo/ops", "todo: ops\n\n조건")
	question := send(t, root, "lead", "user", "question", "q/1", "배포해도 되나?")

	text, b := lookBoard(t)
	if b.Me != "user" || b.Mine == nil || ids(b.Mine.Requests) != question.ID || *b.Mine.New != 1 || ids(b.Waiting) != todo.ID || len(b.Stalled) != 0 {
		t.Fatalf("outside: %+v\n%s", b, text)
	}
	if mine := group(text, "내 차례"); !strings.Contains(mine, "lead → user") || !strings.Contains(mine, "orai inbox --as user") || !strings.Contains(mine, "새 메시지 1") {
		t.Fatalf("내 차례:\n%s", text)
	}
	if !strings.Contains(group(text, "기다리는 요청"), "user → dev") {
		t.Fatalf("기다리는 요청:\n%s", text)
	}

	asRole(t, p, "dev")
	text, b = lookBoard(t)
	if b.Me != "dev" || ids(b.Mine.Requests) != todo.ID || ids(b.Waiting) != question.ID || strings.Contains(text, "--as user") {
		t.Fatalf("dev: %+v\n%s", b, text)
	}
	asRole(t, p, "lead")
	if text, b = lookBoard(t); b.Mine != nil || ids(b.Waiting) != todo.ID+" "+question.ID {
		t.Fatalf("lead: %+v\n%s", b, text)
	}
}

// 시나리오: 여럿에게 보낸 요청
func TestBoardListsASharedRequestPerRecipient(t *testing.T) {
	p, root := boardProject(t)
	running(t, p, "dev", nil)
	todo, err := root.Send("user", []string{"dev", "lead"}, "todo: ops\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	if err != nil {
		t.Fatal(err)
	}
	if _, b := lookBoard(t); ids(b.Waiting) != todo.ID || b.Waiting[0].To != "dev" || ids(b.Stalled) != todo.ID || b.Stalled[0].To != "lead" {
		t.Fatalf("both hold it: %+v", b)
	}
	if _, err := work.Answer(root, "lead", todo.ID, "done", "끝"); err != nil {
		t.Fatal(err)
	}
	if _, b := lookBoard(t); ids(b.Waiting) != todo.ID || len(b.Stalled) != 0 {
		t.Fatalf("lead closed its own: %+v", b)
	}
}

// 시나리오: 볼 것이 없다
func TestBoardWithNothingToShow(t *testing.T) {
	boardProject(t)
	text, b := lookBoard(t)
	if b.Mine != nil || b.Stalled != nil || b.Waiting != nil || b.Changes != nil || b.Jobs != nil || b.Unknown != nil {
		t.Fatalf("JSON: %+v", b)
	}
	if strings.Contains(text, "내 차례") || strings.Contains(text, "job") && !strings.Contains(text, "없다") || strings.Count(strings.TrimSpace(text), "\n") > 1 {
		t.Fatalf("text:\n%s", text)
	}
}

// 시나리오: 답할 요청 / 판정 뒤 (moved from status, #170)
func TestBoardListsWhatInboxOpenLists(t *testing.T) {
	p, root := boardProject(t)
	running(t, p, "dev", nil)
	review := send(t, root, "dev", "lead", "review_request", "change/add-x", "change: add-x commit: abc1234\n\n봐 주세요")
	send(t, root, "dev", "lead", "question", "q/1", "왜?")
	send(t, root, "dev", "lead", "decision", "decision/db", "질문: 어느 DB?")
	if _, err := root.Drain("lead", 0, false); err != nil {
		t.Fatal(err)
	}
	send(t, root, "dev", "lead", "status", "q/1", "참고")
	send(t, root, "lead", "dev", "question", "q/2", "lead가 보낸 질문")

	asRole(t, p, "lead")
	text, b := lookBoard(t)
	if *b.Mine.New != 1 || ids(b.Mine.Requests) != strings.Join(openIDs(t, "lead"), " ") || len(b.Mine.Requests) != 3 {
		t.Fatalf("mine: %+v", b.Mine)
	}
	for _, want := range []string{"새 메시지 1", "검토", "질문", "결정", "decision/db", mail.ShortID(review.ID)} {
		if !strings.Contains(group(text, "내 차례"), want) {
			t.Fatalf("내 차례 lacks %q:\n%s", want, text)
		}
	}
	if len(b.Waiting) != 1 || b.Waiting[0].From != "lead" || b.Waiting[0].To != "dev" {
		t.Fatalf("waiting: %+v", b.Waiting)
	}

	verdict, err := work.Judge(root, "lead", review.ID, "changes", "테스트를 더하세요")
	if err != nil {
		t.Fatal(err)
	}
	if _, b = lookBoard(t); strings.Contains(ids(b.Mine.Requests), review.ID) {
		t.Fatalf("after the verdict: %+v", b.Mine)
	}
	again, _ := root.Send("dev", []string{"lead"}, "change: add-x commit: def4567\n\n다시",
		mail.SendOptions{Kind: "review_request", Thread: "change/add-x", Refs: []string{verdict.ID}})
	if _, b = lookBoard(t); !strings.Contains(ids(b.Mine.Requests), again.ID) {
		t.Fatalf("re-review: %+v", b.Mine)
	}
}

// 시나리오: 시한이 지난 요청
func TestBoardKeepsLateAfterTheNotice(t *testing.T) {
	p, root := boardProject(t)
	running(t, p, "dev", nil)
	todo := send(t, root, "lead", "dev", "todo", "todo/ops", "todo: ops\n\n조건")
	if err := work.ArmFollowUp(root, "lead", todo, "todo", -time.Minute); err != nil {
		t.Fatal(err)
	}
	late := func(when string) {
		t.Helper()
		text, b := lookBoard(t)
		if len(b.Stalled) != 1 || !b.Stalled[0].Late || b.Stalled[0].Reasons[0].Code != "late" || !strings.Contains(group(text, "멈춘 것"), "시한 지남") {
			t.Fatalf("%s: %+v\n%s", when, b, text)
		}
	}
	late("before the notice")
	if n, err := work.PromoteFollowUps(root, "lead", time.Now()); n != 1 || err != nil {
		t.Fatalf("promote: %d %v", n, err)
	}
	late("after the notice")
	asRole(t, p, "dev")
	if text, b := lookBoard(t); !b.Mine.Requests[0].Late || !strings.Contains(group(text, "내 차례"), "시한 지남") {
		t.Fatalf("dev: %+v\n%s", b, text)
	}
}

// 시나리오: 실행 중이 아닌 역할 / 막힌 todo / 수락 뒤 소식이 없다, and the session's own reasons
func TestBoardSaysWhyARequestLooksStalled(t *testing.T) {
	t.Run("실행 중 아님", func(t *testing.T) {
		_, root := boardProject(t)
		send(t, root, "user", "dev", "todo", "todo/ops", "todo: ops\n\n조건")
		text, b := lookBoard(t)
		if len(b.Stalled) != 1 || len(b.Waiting) != 0 || b.Stalled[0].Reasons[0].Code != "not_running" || b.Stalled[0].Next != "orai dev" {
			t.Fatalf("%+v", b)
		}
		if g := group(text, "멈춘 것"); !strings.Contains(g, "dev 실행 중 아님") || !strings.Contains(g, "→ orai dev") {
			t.Fatalf("text:\n%s", text)
		}
	})
	t.Run("막힘", func(t *testing.T) {
		p, root := boardProject(t)
		running(t, p, "dev", nil)
		todo := send(t, root, "lead", "dev", "todo", "todo/ops", "todo: ops\n\n조건")
		if _, err := work.Answer(root, "dev", todo.ID, "block", "비밀-막힘-본문"); err != nil {
			t.Fatal(err)
		}
		asRole(t, p, "lead")
		text, b := lookBoard(t)
		if len(b.Stalled) != 1 || b.Stalled[0].Reasons[0].Code != "blocked" || b.Stalled[0].Status != "막힘" || strings.Contains(text, "비밀-막힘-본문") {
			t.Fatalf("%+v\n%s", b, text)
		}
	})
	t.Run("수락 뒤 소식 없음", func(t *testing.T) {
		p, root := boardProject(t)
		running(t, p, "dev", nil)
		accepted := func(name string, ago time.Duration) string {
			todo := send(t, root, "lead", "dev", "todo", "todo/"+name, "todo: "+name+"\n\n조건")
			answer, err := work.Answer(root, "dev", todo.ID, "accept", "")
			if err != nil {
				t.Fatal(err)
			}
			backdate(t, root, answer.ID, ago)
			return todo.ID
		}
		old, fresh := accepted("old", 49*time.Hour), accepted("fresh", time.Hour)
		if text, b := lookBoard(t); ids(b.Stalled) != old || ids(b.Waiting) != fresh || b.Stalled[0].Reasons[0].Code != "silent" {
			t.Fatalf("%+v\n%s", b, text)
		}
	})
	t.Run("알렸지만 받지 않음", func(t *testing.T) {
		p, root := boardProject(t)
		old := send(t, root, "lead", "dev", "question", "q/1", "하나")
		fresh := send(t, root, "lead", "dev", "question", "q/2", "둘")
		now := time.Now()
		running(t, p, "dev", map[string]any{old.ID: float64(now.Add(-12 * time.Minute).Unix()), fresh.ID: float64(now.Unix())})
		if text, b := lookBoard(t); ids(b.Stalled) != old.ID || ids(b.Waiting) != fresh.ID || b.Stalled[0].Reasons[0].Code != "unreceived" ||
			!strings.Contains(text, "알렸지만 받지 않음") {
			t.Fatalf("%+v\n%s", b, text)
		}
	})
	t.Run("끊긴 턴", func(t *testing.T) {
		p, root := boardProject(t)
		running(t, p, "dev", nil)
		send(t, root, "lead", "dev", "question", "q/1", "하나")
		state.WriteJSON(p.RoleFiles("dev").Turn(), map[string]any{"event": "Interrupt", "source": "user", "session_id": "s1", "at": float64(time.Now().Unix())})
		if text, b := lookBoard(t); len(b.Stalled) != 1 || b.Stalled[0].Reasons[0].Code != "turn_cut" || !strings.Contains(text, "마지막 턴 끊김") {
			t.Fatalf("%+v\n%s", b, text)
		}
	})
}

// contents hashes every file under dir, so any write shows.
func contents(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil {
			data, _ := os.ReadFile(path)
			lines = append(lines, fmt.Sprintf("%s %x", path, sha256.Sum256(data)))
		}
		return nil
	})
	return strings.Join(lines, "\n")
}

// 시나리오: 실행 전후의 파일 / 본문이 보이지 않는다
func TestBoardChangesNothingAndShowsNoText(t *testing.T) {
	p, root := boardProject(t)
	running(t, p, "dev", nil)
	const secret = "SECRET"
	for i, kind := range []string{"question", "review_request", "decision", "todo"} {
		for _, to := range []string{"dev", "user", "lead"} {
			from := map[string]string{"dev": "lead", "user": "lead", "lead": "dev"}[to]
			sent, err := root.Send(from, []string{to}, secret+" 본문\n둘째 "+secret, mail.SendOptions{Kind: kind,
				Thread: fmt.Sprintf("decision/%d", i), Subject: secret + " 제목", Labels: []string{"label-" + secret}})
			if err != nil {
				t.Fatal(err)
			}
			if kind == "todo" {
				if _, err := root.Reply(to, sent.ID, "todo: x\n상태: "+secret+" 자유 글\n", "status"); err != nil {
					t.Fatal(err)
				}
				if err := work.ArmFollowUp(root, from, sent, "todo", -time.Minute); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	before := contents(t, p.Root)
	for _, args := range [][]string{{"board"}, {"board", "--json"}, {"board", "--changes"}, {"board", "--changes", "--json"}} {
		r := run("", args...)
		if r.code != 0 || strings.Contains(r.out+r.errOut, secret) {
			t.Fatalf("%v: %+v", args, r)
		}
		if after := contents(t, p.Root); after != before {
			t.Fatalf("%v changed files:\n%s\n---\n%s", args, before, after)
		}
	}
	text, b := lookBoard(t)
	if len(b.Mine.Requests) != 4 || !strings.Contains(text, work.Unverified) {
		t.Fatalf("%+v\n%s", b.Mine, text)
	}
}

// fakeOpenSpec puts an `openspec` first on PATH that prints listing, or fails.
func fakeOpenSpec(t *testing.T, p *project.Project, listing string) (*project.Project, string) {
	t.Helper()
	toml := filepath.Join(p.Root, "orai.toml")
	os.WriteFile(toml, []byte(twoRoles+"\n[integrations.openspec]\n"), 0o644)
	os.MkdirAll(filepath.Join(p.Root, "openspec", "changes"), 0o755)
	bin := t.TempDir()
	body := "cat <<'JSON'\n" + listing + "\nJSON\n"
	if listing == "" {
		body = "echo 'config is broken' >&2\nexit 1\n"
	}
	if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte("#!/bin/sh\necho run >> '"+bin+"/runs'\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	loaded, err := project.Load(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	return loaded, filepath.Join(bin, "runs")
}

// 시나리오: 셀 과제가 없는 change
func TestBoardDoesNotCountAChangeWithoutTasks(t *testing.T) {
	p, _ := boardProject(t)
	fakeOpenSpec(t, p, `{"changes":[{"name":"add-x","completedTasks":2,"totalTasks":5,"status":"in-progress"},
{"name":"own-steps","completedTasks":0,"totalTasks":0,"status":"no-tasks"}]}`)
	text, b := lookBoard(t)
	changes := group(text, "변경")
	if !regexp.MustCompile(`(?m)^  own-steps +과제 없음 `).MatchString(changes) || strings.Contains(changes, "0/0") ||
		strings.Contains(changes, "보관 전") || !strings.Contains(changes, "남은 과제 3") {
		t.Fatalf("변경:\n%s", text)
	}
	if len(b.Changes) != 2 || b.Changes[1].Complete || b.Changes[1].Total != 0 {
		t.Fatalf("JSON: %+v", b.Changes)
	}
}

// 시나리오: 병합 전 진행 / 같은 폴더를 쓰는 역할 / 전체 목록 / OpenSpec 실패
func TestBoardShowsChangesUntilArchived(t *testing.T) {
	p, _ := boardProject(t)
	_, runs := fakeOpenSpec(t, p, `{"changes":[{"name":"add-x","completedTasks":2,"totalTasks":5,"status":"in-progress"},
{"name":"fix-y","completedTasks":3,"totalTasks":3,"status":"complete"}]}`)
	r := run("", "board")
	changes := group(r.out, "변경")
	if !regexp.MustCompile(`(?m)^  add-x +2/5 .*dev, lead`).MatchString(changes) || !regexp.MustCompile(`(?m)^  fix-y +3/3 .*보관 전.*dev, lead`).MatchString(changes) ||
		!strings.Contains(changes, "남은 과제 3") || !strings.Contains(changes, "보관 전 1") {
		t.Fatalf("변경:\n%s", r.out)
	}
	if data, _ := os.ReadFile(runs); strings.Count(string(data), "run") != 1 {
		t.Fatalf("openspec ran %q", data)
	}
	if _, b := lookBoard(t); len(b.Changes) != 2 || len(b.Changes[0].Roles) != 2 {
		t.Fatalf("JSON: %+v", b.Changes)
	}

	var many []string
	for i := range 12 {
		many = append(many, fmt.Sprintf(`{"name":"c%02d","completedTasks":0,"totalTasks":%d,"status":"in-progress"}`, i, i))
	}
	fakeOpenSpec(t, p, `{"changes":[`+strings.Join(many, ",")+`]}`)
	r = run("", "board")
	if n := strings.Count(r.out, "\n  c"); n != 10 || !strings.Contains(r.out, "외 2건 → orai board --changes") {
		t.Fatalf("%d changes:\n%s", n, r.out)
	}
	r = run("", "board", "--changes")
	if n := strings.Count(r.out, "\n  c"); n != 12 || strings.Contains(r.out, "외 ") {
		t.Fatalf("--changes: %d\n%s", n, r.out)
	}

	fakeOpenSpec(t, p, "")
	text, b := lookBoard(t)
	if !strings.Contains(group(text, "변경"), "확인 못 함 (config is broken)") || b.Changes != nil || len(b.Unknown) != 1 || b.Unknown[0].Group != "changes" {
		t.Fatalf("failure: %+v\n%s", b, text)
	}
}

// record writes a job record; live holds its alive lock for the test.
func record(t *testing.T, p *project.Project, r job.Record, live bool) string {
	t.Helper()
	at, _ := time.Parse(time.RFC3339, r.CreatedAt)
	r.Schema, r.ID, r.Worktree, r.Cwd = 1, mail.IDAt(at), p.Root, p.Root
	dir := filepath.Join(job.Dir(p), r.ID)
	if err := state.WriteJSON(filepath.Join(dir, "job.json"), r); err != nil {
		t.Fatal(err)
	}
	os.Chtimes(filepath.Join(dir, "job.json"), at, at)
	f, err := os.OpenFile(filepath.Join(dir, "alive.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	if live {
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			t.Fatal(err)
		}
	}
	return r.ID
}

// 시나리오: 실행·대기·실패
func TestBoardShowsLiveJobsAndRecentFailures(t *testing.T) {
	p, _ := boardProject(t)
	ago := func(d time.Duration) string { return time.Now().Add(-d).UTC().Format(time.RFC3339) }
	ended := func(task, status string, d time.Duration) string {
		return record(t, p, job.Record{Task: task, Status: status, CreatedAt: ago(d), StartedAt: ago(d), EndedAt: ago(d)}, false)
	}
	// Waiting for longer than the failures are looked back for.
	waiting := record(t, p, job.Record{Task: "e2e", Status: job.Waiting, CreatedAt: ago(30 * time.Hour), WaitingReason: job.WaitLane,
		WaitingOn: &job.WaitingOn{Lane: "device", Job: "j1"}}, true)
	live := record(t, p, job.Record{Task: "check", Role: "dev", Status: job.Running, CreatedAt: ago(time.Minute), StartedAt: ago(time.Minute)}, true)
	ended("old", job.Failed, 48*time.Hour)
	ended("fail1", job.Failed, 4*time.Hour)
	third := ended("fail2", job.Timeout, 3*time.Hour)
	second := record(t, p, job.Record{Task: "gone", Status: job.Running, CreatedAt: ago(2 * time.Hour), StartedAt: ago(2 * time.Hour)}, false)
	first := ended("fail4", job.Changed, time.Hour)
	ended("good", job.Passed, time.Minute)
	ended("stopped", job.Cancelled, time.Minute)

	text, b := lookBoard(t)
	var got []string
	for _, j := range b.Jobs {
		got = append(got, j.ID+" "+j.Status)
	}
	want := []string{live + " running", waiting + " waiting", first + " changed", second + " interrupted", third + " timeout"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("jobs:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if g := group(text, "job"); !strings.Contains(g, "lane device") || !strings.Contains(g, "실행 중") || !strings.Contains(g, live) || strings.Contains(g, "good") {
		t.Fatalf("text:\n%s", text)
	}

	damaged := filepath.Join(job.Dir(p), live, "job.json")
	os.WriteFile(damaged, []byte("{broken"), 0o600)
	if text, b = lookBoard(t); len(b.Jobs) != 4 || len(b.Unknown) != 1 || b.Unknown[0].Group != "jobs" || !strings.Contains(group(text, "job"), "확인 못 함") {
		t.Fatalf("damaged: %+v\n%s", b, text)
	}
}

// 시나리오: 요청이 많다 / 한 역할의 닫기 표시가 깨졌다 / 읽을 수 없는 메시지
func TestBoardCutsLongGroupsAndNamesWhatItCouldNotRead(t *testing.T) {
	p, root := boardProject(t)
	running(t, p, "dev", nil)
	var sent []string
	for i := range 12 {
		sent = append(sent, send(t, root, "dev", "lead", "question", fmt.Sprintf("q/%d", i), "?").ID)
		send(t, root, "lead", "dev", "question", fmt.Sprintf("r/%d", i), "?")
	}
	asRole(t, p, "lead")
	text, b := lookBoard(t)
	mine := group(text, "내 차례")
	if len(b.Mine.Requests) != 12 || !strings.Contains(mine, mail.ShortID(sent[9])) || strings.Contains(mine, mail.ShortID(sent[10])) ||
		!strings.Contains(mine, "외 2건 → orai inbox --open") {
		t.Fatalf("%d:\n%s", len(b.Mine.Requests), text)
	}
	if g := group(text, "기다리는 요청"); len(b.Waiting) != 12 || !strings.Contains(g, "기다리는 요청 12") || !strings.Contains(g, "외 2건 → orai board --json") {
		t.Fatalf("waiting:\n%s", text)
	}

	question := send(t, root, "dev", "user", "question", "q/user", "?")
	marks := filepath.Join(p.StateDir(), "open-requests", "dev.json")
	os.MkdirAll(filepath.Dir(marks), 0o755)
	os.WriteFile(marks, []byte("{broken"), 0o644)
	text, b = lookBoard(t)
	if ids(b.Waiting) != question.ID || len(b.Unknown) != 1 || !strings.HasPrefix(b.Unknown[0].What, "dev") || b.Unknown[0].Reason == "" {
		t.Fatalf("broken marks: %+v", b)
	}
	if g := group(text, "기다리는 요청"); !strings.Contains(g, "dev") || !strings.Contains(g, "확인 못 함 (") {
		t.Fatalf("broken marks:\n%s", text)
	}
	os.Remove(marks)

	os.WriteFile(root.Path("agents", "dev", "inbox", "cur", "bad.md"), []byte("not a message"), 0o600)
	text, b = lookBoard(t)
	if len(b.Waiting) != 13 || len(b.Unknown) != 1 || !strings.Contains(b.Unknown[0].What, "메시지 1개") || !strings.Contains(text, "확인 못 함 (") {
		t.Fatalf("damaged message: %+v\n%s", b.Unknown, text)
	}
}

// 시나리오: 미결과 작업이 없다 / 옮긴 옵션
func TestStatusLeavesTheWorkToTheBoard(t *testing.T) {
	p, root := boardProject(t)
	fakeOpenSpec(t, p, `{"changes":[{"name":"add-x","completedTasks":2,"totalTasks":5,"status":"in-progress"}]}`)
	send(t, root, "lead", "dev", "question", "q/1", "?")
	for _, args := range [][]string{{"status"}, {"status", "dev"}} {
		if r := run("", args...); r.code != 0 || strings.Contains(r.out, "미결") || strings.Contains(r.out, "작업") || !strings.Contains(r.out, "새 메시지 1") {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	if r := run("", "status", "--json"); r.code != 0 || strings.Contains(r.out, "open_requests") || strings.Contains(r.out, "changes") || !strings.Contains(r.out, `"pending": 1`) {
		t.Fatalf("json: %+v", r)
	}
	if r := run("", "status", "--changes"); r.code != 2 || !strings.Contains(r.errOut, "orai board --changes") {
		t.Fatalf("--changes: %+v", r)
	}
	for _, args := range [][]string{{"board", "x"}, {"board", "--as", "user"}} {
		if r := run("", args...); r.code != 2 {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}
