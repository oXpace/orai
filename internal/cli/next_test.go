package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/state"
)

// Contract tests for fix-setup-and-message-guidance: 안내한 명령은 그대로 붙여 넣어도 같은 대상에
// 실행된다 (#235).

// paste runs a printed command as a shell would split it.
func paste(t *testing.T, command string) result {
	t.Helper()
	out, err := exec.Command("sh", "-c", "set -- "+command+`; printf '%s\0' "$@"`).Output()
	words := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if err != nil || words[0] != "orai" {
		t.Fatalf("%q: %v %q", command, err, words)
	}
	return run("", words[1:]...)
}

// after is what text has between start and the next end.
func after(t *testing.T, text, start, end string) string {
	t.Helper()
	_, rest, ok := strings.Cut(text, start)
	if !ok {
		t.Fatalf("no %q in:\n%s", start, text)
	}
	found, _, _ := strings.Cut(rest, end)
	return found
}

// farProject is project A, in a folder whose name a shell must have quoted, with mail for
// the user, seen from the folder of project B.
func farProject(t *testing.T) (*project.Project, mail.Root) {
	t.Helper()
	clearEnv(t)
	dir := filepath.Join(t.TempDir(), "it's a")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a, b := newProject(t, dir), newProject(t, t.TempDir())
	t.Chdir(b.Root)
	return a, mail.Root(a.MailRoot())
}

func TestPrintedCommandsReachTheProjectNamed(t *testing.T) {
	a, root := farProject(t)
	send(t, root, "dev", "user", "question", "", "언제?")
	send(t, root, "user", "dev", "question", "", "왜?")
	at := []string{"--project", a.Root}

	// board: the user's mail, and what is stalled (dev does not run), as text and JSON.
	board := run("", append([]string{"board"}, at...)...)
	if r := paste(t, after(t, board.out, "새 메시지 1 → ", "\n")); r.code != 0 || !strings.Contains(r.out, "1 new message(s)") {
		t.Fatalf("board → inbox: %+v\n%s", r, board.out)
	}
	var b boardJSON
	if err := json.Unmarshal([]byte(run("", append([]string{"board", "--json"}, at...)...).out), &b); err != nil || len(b.Stalled) != 1 {
		t.Fatalf("board --json: %v %+v", err, b)
	}
	if want := "orai --project " + project.ShellQuote(a.Root) + " dev"; b.Stalled[0].Next != want || !strings.Contains(board.out, "→ "+want+"\n") {
		t.Fatalf("next %q, want %q\n%s", b.Stalled[0].Next, want, board.out)
	}

	// inbox: the list, one message and what is left.
	list := run("", append([]string{"inbox", "--as", "user"}, at...)...)
	ids, _ := root.Pending("user")
	open := strings.Replace(after(t, list.out, "with `", "`"), "<ID>", mail.ShortID(ids[0]), 1)
	one := paste(t, open)
	if one.code != 0 || !strings.Contains(one.out, "언제?") {
		t.Fatalf("inbox → open: %+v\n%s", one, list.out)
	}
	if again := paste(t, open); again.code != 0 || !strings.Contains(paste(t, strings.TrimSpace(after(t, again.out, "on purpose: ", "\n"))).out, "언제?") {
		t.Fatalf("already received: %+v", again)
	}
	left := run("", append([]string{"inbox", "--as", "user"}, at...)...)
	if r := paste(t, after(t, left.out, "1 question (", ")\n")); r.code != 0 || !strings.Contains(r.out, mail.ShortID(ids[0])) {
		t.Fatalf("unanswered: %+v\n%s", r, left.out)
	}

	// search: the message it found opens with the command it names.
	found := run("", append([]string{"search", "언제", "--in", "mail", "--as", "user"}, at...)...)
	if r := paste(t, strings.TrimSpace(after(t, found.out, "open: ", " · "))); r.code != 0 || !strings.Contains(r.out, "언제?") {
		t.Fatalf("search → read: %+v\n%s", r, found.out)
	}

	// trace: the recipient's state.
	sent, _, _ := root.Mailbox("dev")
	trace := run("", append([]string{"trace", sent[0].Header.ID}, at...)...)
	if r := paste(t, after(t, trace.out, "지금 상태: ", "\n")); r.code != 0 || !strings.Contains(r.out, "› dev") {
		t.Fatalf("trace → status: %+v\n%s", r, trace.out)
	}

	// Closing it reaches A too.
	if r := paste(t, strings.TrimSpace(after(t, one.out, "닫기: ", "\n"))); r.code != 0 || !strings.Contains(r.out, "to dev") {
		t.Fatalf("닫기: %+v", r)
	}

	// status names how to start a role; doctor what to do next.
	if r := run("", append([]string{"status", "dev"}, at...)...); !strings.Contains(r.out, "시작: orai --project "+project.ShellQuote(a.Root)+" dev") {
		t.Fatalf("status: %+v", r)
	}
	doctor := run("", append([]string{"doctor"}, at...)...)
	if bare := regexp.MustCompile("(?m)^  (\\d+\\.|-) .*`orai [^-j].*$").FindString(doctor.out); bare != "" {
		t.Fatalf("doctor names a command without the project: %s", bare)
	}
	if !strings.Contains(doctor.out, "`orai --project "+project.ShellQuote(a.Root)+" doctor --json`") {
		t.Fatalf("doctor: %s", doctor.out)
	}
	if raw := run("", append([]string{"doctor", "--json"}, at...)...); regexp.MustCompile("\"next_action\": .*`orai [^-j]").MatchString(raw.out) {
		t.Fatalf("doctor --json: %s", raw.out)
	}
}

// Every way a command finds its project takes --project in front, as the hints put it.
func TestTheProjectGoesBeforeAnyCommand(t *testing.T) {
	a, _ := farProject(t)
	if r := run("", "setup", "--no-tools", "--no-interactive", "--project", a.Root); !strings.Contains(r.out, "orai --project "+project.ShellQuote(a.Root)+" setup --restore ") {
		t.Fatalf("setup: %+v", r)
	}
	next := project.Next{Project: a.Root}
	for command, want := range map[string]string{
		"orai setup --backups":   "change(s): orai.toml",
		"orai doctor --json":     a.Root,
		"orai job list":          "no jobs yet; `orai --project ",
		"orai status":            "› dev",
		"orai board --json":      `"me": "user"`,
		"orai code check":        "",
		"orai shelf check":       "",
		"orai handoff --list":    "",
		"orai dev --dry-run":     a.Root,
		"orai run dev --dry-run": a.Root,
	} {
		r := paste(t, next.Command(command))
		if strings.Contains(r.errOut, "usage:") || strings.Contains(r.errOut, "unknown") || !strings.Contains(r.out+r.errOut, want) {
			t.Errorf("%s: %+v", command, r)
		}
	}
	// Undoing that run works from here too.
	backups := run("", "setup", "--backups", "--project", a.Root)
	stamp := regexp.MustCompile(`\d{8}T\d{6}\S*`).FindString(backups.out)
	if r := paste(t, next.Command("orai setup --restore "+stamp+" --dry-run")); stamp == "" || r.code != 0 {
		t.Fatalf("restore %q: %+v\n%s", stamp, r, backups.out)
	}
}

func TestADecisionIsChangedWithThePrintedCommand(t *testing.T) {
	a, root := farProject(t)
	send(t, root, "dev", "user", "decision", "decision/db", "어느 DB?")
	ids, _ := root.Pending("user")
	at := []string{"--project", a.Root, "--as", "user"}
	if r := run("", append([]string{"reply", ids[0], "1번"}, at...)...); r.code != 0 {
		t.Fatalf("first: %+v", r)
	}
	second := run("", append([]string{"reply", ids[0], "2번"}, at...)...)
	if second.code != 2 {
		t.Fatalf("second: %+v", second)
	}
	if r := paste(t, strings.TrimSpace(after(t, second.errOut, "send the new one: ", "\n"))); r.code != 0 || !strings.Contains(r.out, "to dev") {
		t.Fatalf("change: %+v\n%s", r, second.errOut)
	}
}

// 시나리오: 프로젝트 안에서 실행한다 — the commands stay short, --project or not.
func TestPrintedCommandsStayShortInTheProject(t *testing.T) {
	p, root := boardProject(t)
	send(t, root, "dev", "user", "question", "", "언제?")
	ids, _ := root.Pending("user")
	short := run("", "board")
	if !strings.Contains(short.out, "→ orai inbox --as user\n") {
		t.Fatalf("board: %s", short.out)
	}
	if named := run("", "board", "--project", p.Root); named.out != short.out {
		t.Fatalf("--project of this project:\n%s\nwant\n%s", named.out, short.out)
	}
	if r := run("", "inbox", ids[0], "--as", "user"); !strings.Contains(r.out, "닫기: orai reply "+mail.ShortID(ids[0])+" '<답>' --as user\n") {
		t.Fatalf("inbox: %+v", r)
	}
	if r := run("", "status", "dev"); strings.Contains(r.out, "--project") {
		t.Fatalf("status: %+v", r)
	}
}

// 시나리오: 안내한 명령을 그대로 실행한다 — every command the Stop hook's reminder names
// answers the request it is about, so nothing is left without an answer.
func TestTheRemindersCommandsAnswerTheRequest(t *testing.T) {
	saved := runtime.RemindLimit
	runtime.RemindLimit = 10 * time.Second // a busy test machine is not what is tested
	t.Cleanup(func() { runtime.RemindLimit = saved })
	quoted := regexp.MustCompile("`(orai [^`]+)`")
	for _, request := range []struct{ kind, thread, body string }{
		{"question", "q/1", "왜?"},
		{"decision", "decision/db", "어느 쪽?"},
		{"todo", "todo/a", "todo: a"},
		{"review_request", "change/x", "change: x commit: abc1234"},
	} {
		for i := 0; ; i++ {
			p, root := boardProject(t)
			sent := send(t, root, "dev", "lead", request.kind, request.thread, request.body)
			const sid = "ed936671-e8a5-4d6d-a38f-c5bcc152ab10"
			if err := state.WriteJSON(p.RoleFiles("lead").State(), map[string]any{"provider": "codex", "nonce": "n1",
				"status": "running", "session_id": sid}); err != nil {
				t.Fatal(err)
			}
			asRole(t, p, "lead")
			t.Setenv("ORAI_RUN_NONCE", "n1")
			if r := run("", "inbox", "--all"); r.code != 0 {
				t.Fatalf("inbox: %+v", r)
			}
			r := run(`{"hook_event_name":"Stop","session_id":"`+sid+`","stop_hook_active":false}`, "_capture")
			var answer struct{ Reason string }
			if err := json.Unmarshal([]byte(r.out), &answer); r.code != 0 || err != nil {
				t.Fatalf("Stop: %+v %v", r, err)
			}
			commands := quoted.FindAllStringSubmatch(after(t, answer.Reason, mail.ShortID(sent.ID), "\n"), -1)
			if i == len(commands) {
				if i < 2 {
					t.Fatalf("%s: %q", request.kind, answer.Reason)
				}
				break
			}
			if r := paste(t, commands[i][1]); r.code != 0 {
				t.Errorf("%s: %s: %+v", request.kind, commands[i][1], r)
			}
			if r := run("", "inbox", "--open"); r.code != 0 || strings.Contains(r.out, "답 없음") {
				t.Errorf("%s: after %s: %+v", request.kind, commands[i][1], r)
			}
		}
	}
}
