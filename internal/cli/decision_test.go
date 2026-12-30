package cli

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/mail"
)

// openIDs are the IDs `orai inbox --open` (with --sent, the sent ones) lists for role.
func openIDs(t *testing.T, role string, flags ...string) []string {
	t.Helper()
	t.Setenv("ORAI_ROLE", role)
	t.Setenv("AM_ME", role)
	r := run("", append([]string{"inbox", "--open", "--json"}, flags...)...)
	var open []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(r.out), &open); r.code != 0 || err != nil {
		t.Fatalf("%s %v: %+v", role, flags, r)
	}
	ids := []string{}
	for _, o := range open {
		ids = append(ids, o.ID)
	}
	return ids
}

// Contract tests for add-work-board (openspec message-commands): 결정 요청은 답할 때까지
// 열린 요청이다.
func TestDecisionRequestsStayOpenUntilAnswered(t *testing.T) {
	// lists checks the four lists a decision request could show in.
	lists := func(t *testing.T, leadReceived, devSent int) {
		t.Helper()
		got := []int{len(openIDs(t, "lead")), len(openIDs(t, "lead", "--sent")), len(openIDs(t, "dev")), len(openIDs(t, "dev", "--sent"))}
		if want := []int{leadReceived, 0, 0, devSent}; got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
			t.Fatalf("lead received/sent, dev received/sent = %v, want %v", got, want)
		}
	}
	ask := func(t *testing.T) string {
		t.Helper()
		clearEnv(t)
		p := newProject(t, t.TempDir())
		t.Chdir(p.Root)
		asRole(t, p, "dev")
		if r := run("", "send", "lead", "--kind", "decision", "--thread", "decision/db", "질문: 어느 DB?"); r.code != 0 {
			t.Fatalf("ask: %+v", r)
		}
		asRole(t, p, "lead")
		r := run("", "inbox", "--all")
		if r.code != 0 || !strings.Contains(r.out, "unanswered: 1 decision (orai inbox --open)") || !strings.Contains(r.out, "닫기: orai reply ") {
			t.Fatalf("lead's inbox: %+v", r)
		}
		lists(t, 1, 1)
		id := mail.ShortID(openIDs(t, "lead")[0])
		asRole(t, p, "lead")
		return id
	}

	t.Run("결정했다", func(t *testing.T) {
		id := ask(t)
		if r := run("", "reply", id, "2번"); r.code != 0 || !strings.Contains(r.out, "kind decision") {
			t.Fatalf("reply: %+v", r)
		}
		lists(t, 0, 0)
	})
	// Contract tests for fix-setup-and-message-guidance: 결정에는 한 번만 답한다 (#236)
	t.Run("이미 답했다", func(t *testing.T) {
		id := ask(t)
		first := run("", "reply", id, "1번 예")
		answer := mail.ShortID(regexp.MustCompile(`replied (\S+) to`).FindStringSubmatch(first.out)[1])
		for _, args := range [][]string{{"reply", id, "2번 아니오"}, {"reply", "--thread", "decision/db", "2번 아니오"}, {"reply", id, "--kind", "answer", "2번"}} {
			r := run("", args...)
			if r.code != 2 || r.out != "" || !strings.Contains(r.errOut, answer) || !strings.Contains(r.errOut, "nothing was sent") {
				t.Fatalf("%v: %+v", args, r)
			}
		}
		// Asking back, progress and a reason are not a second decision.
		for _, args := range [][]string{{"reply", id, "--kind", "question", "하나 더"}, {"reply", id, "--deviation", "이유"}} {
			if r := run("", args...); r.code != 0 {
				t.Fatalf("%v: %+v", args, r)
			}
		}
		// The command it names works as printed.
		r := run("", "reply", id, "다시")
		_, command, _ := strings.Cut(r.errOut, "send the new one: ")
		if command = strings.TrimSpace(command); command != "orai reply "+id+" --kind status '결정 변경: <새 결정>'" {
			t.Fatalf("command: %q", command)
		}
		if r := run("", "reply", id, "--kind", "status", "결정 변경: 2번"); r.code != 0 || !strings.Contains(r.out, "to dev") {
			t.Fatalf("change: %+v", r)
		}
		// The change opens nothing: only the question lead asked back waits for dev.
		if a, b, c := openIDs(t, "lead"), openIDs(t, "dev", "--sent"), openIDs(t, "dev"); len(a) != 0 || len(b) != 0 || len(c) != 1 {
			t.Fatalf("lead %v, dev sent %v, dev %v", a, b, c)
		}
	})
	t.Run("먼저 진행만 알렸다", func(t *testing.T) {
		id := ask(t)
		for _, args := range [][]string{{"reply", id, "--kind", "status", "보는 중"}, {"reply", id, "--kind", "question", "비용은?"}, {"reply", id, "2번"}} {
			if r := run("", args...); r.code != 0 {
				t.Fatalf("%v: %+v", args, r)
			}
		}
	})
	t.Run("같은 thread의 다른 요청과 관계없는 결정", func(t *testing.T) {
		id := ask(t)
		if r := run("", "reply", id, "1번"); r.code != 0 {
			t.Fatalf("first: %+v", r)
		}
		t.Setenv("ORAI_ROLE", "dev")
		t.Setenv("AM_ME", "dev")
		if r := run("", "send", "lead", "--kind", "decision", "--thread", "decision/db", "질문: 언제?"); r.code != 0 {
			t.Fatalf("ask again: %+v", r)
		}
		other := mail.ShortID(openIDs(t, "lead")[0])
		if r := run("", "reply", other, "내일"); r.code != 0 {
			t.Fatalf("another request on the thread: %+v", r)
		}
	})
	t.Run("되물었다", func(t *testing.T) {
		id := ask(t)
		if r := run("", "reply", id, "--kind", "question", "비용은?"); r.code != 0 {
			t.Fatalf("reply: %+v", r)
		}
		if open := openIDs(t, "lead"); len(open) != 1 || mail.ShortID(open[0]) != id {
			t.Fatalf("lead: %v", open)
		}
		if open := openIDs(t, "dev"); len(open) != 1 || mail.ShortID(open[0]) == id {
			t.Fatalf("dev: %v", open)
		}
	})
	t.Run("이탈 이유", func(t *testing.T) {
		id := ask(t)
		if r := run("", "reply", id, "--deviation", "내 몫이 아니다"); r.code != 0 {
			t.Fatalf("deviation: %+v", r)
		}
		lists(t, 1, 1)
	})
	t.Run("정리 표식", func(t *testing.T) {
		ask(t)
		t.Setenv("ORAI_ROLE", "dev")
		t.Setenv("AM_ME", "dev")
		if r := run("", "inbox", "--settle", "--before", "2999-01-01"); r.code != 0 || !strings.Contains(r.out, "sent 1 marker") {
			t.Fatalf("settle: %+v", r)
		}
		lists(t, 0, 0)
	})
	t.Run("닫기 표시와 종류 조건", func(t *testing.T) {
		id := ask(t)
		if r := run("", "inbox", "--open", "--kind", "decision"); r.code != 0 || !strings.Contains(r.out, id) {
			t.Fatalf("--kind: %+v", r)
		}
		if r := run("", "inbox", "--close", id); r.code != 0 {
			t.Fatalf("close: %+v", r)
		}
		lists(t, 0, 1)
	})
	t.Run("다른 thread의 decision", func(t *testing.T) {
		clearEnv(t)
		p := newProject(t, t.TempDir())
		t.Chdir(p.Root)
		asRole(t, p, "dev")
		if r := run("", "send", "lead", "--kind", "decision", "--thread", "change/add-x", "알림"); r.code != 0 {
			t.Fatalf("send: %+v", r)
		}
		lists(t, 0, 0)
		if r := run("", "inbox", "--close", "00000000"); r.code == 0 {
			t.Fatalf("close: %+v", r)
		}
	})
}
