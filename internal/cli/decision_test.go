package cli

import (
	"encoding/json"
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
