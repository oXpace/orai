package providers

import (
	"errors"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

func TestUserNoticeShowsEachMessageOnceAcrossNotifiers(t *testing.T) {
	files := state.RoleFiles{Dir: t.TempDir(), Role: "user"}
	pending := []string{"m1", "m2"}
	senders := map[string]string{"m1": "lead", "m2": "dev", "m3": "lead\x1b]0;x", "p1": "dev"}
	var shown []string
	fail := false
	show := func(title, body string) error {
		if fail {
			return errors.New("osascript did not finish within 2s")
		}
		shown = append(shown, title+"|"+body)
		return nil
	}
	notice := func(provider string) *UserNotice {
		return &UserNotice{Files: files, Provider: provider, Nonce: "run-" + provider,
			Pending: func() ([]string, error) { return pending, nil },
			Passive: func(id string) bool { return strings.HasPrefix(id, "p") },
			Header:  func(id string) mail.Header { return mail.Header{From: senders[id]} }, Show: show}
	}
	claude, codex := notice("claude"), notice("codex")

	// 시나리오: user에게 새 메시지 — one notice, count and senders only.
	claude.Step()
	codex.Step()
	if len(shown) != 1 || shown[0] != "오라이|user에게 새 메시지 2건 (dev, lead)" {
		t.Fatalf("shown %v", shown)
	}
	// The ledger tells trace which notifier showed it.
	if records, _, _ := ReadLedger(files, "m1"); len(records) != 1 || records[0].Provider != "claude/desktop" {
		t.Fatalf("ledger %+v", records)
	}

	// 시나리오: 깨우지 않는 메시지 — a passive one alone shows nothing.
	pending = []string{"m1", "m2", "p1"}
	codex.Step()
	if len(shown) != 1 {
		t.Fatalf("passive shown %v", shown)
	}

	// A failed notice is not recorded, so the next pass tries again; a bad sender is "?".
	pending = []string{"m1", "m2", "p1", "m3"}
	fail = true
	codex.Step()
	fail = false
	claude.Step() // within the retry wait: nothing, from any notifier
	if len(shown) != 1 {
		t.Fatalf("retried at once %v", shown)
	}
	// The wait is over (as if a minute passed): the next pass shows it.
	seen, _ := state.ReadJSON(files.Dir + "/user.notice.json")
	if seen["last_error"] == nil {
		t.Fatalf("failure not kept: %v", seen)
	}
	seen["retry_after"] = 0.0
	state.WriteJSON(files.Dir+"/user.notice.json", seen)
	codex.Step()
	if len(shown) != 2 || shown[1] != "오라이|user에게 새 메시지 1건 (?)" {
		t.Fatalf("retry %v", shown)
	}

	// Received messages leave the record; nothing is shown again.
	pending = nil
	claude.Step()
	seen, _ = state.ReadJSON(files.Dir + "/user.notice.json")
	if announced, _ := seen["announced"].(map[string]any); len(announced) != 0 || len(shown) != 2 {
		t.Fatalf("after receiving: %v %v", seen, shown)
	}

	// Without a notifier (tests, unsupported platform) nothing runs.
	(&UserNotice{Files: files, Pending: func() ([]string, error) { t.Fatal("read mail"); return nil, nil }}).Step()
	var none *UserNotice
	none.Step()
}

// Contract test for fix-setup-and-message-guidance: user 알림은 답할 요청을 종류별로 센다 (#237)
func TestUserNoticeCountsRequestsByKind(t *testing.T) {
	headers := map[string]mail.Header{
		"decision": {From: "lead", Kind: "decision", Thread: "decision/db", Subject: "비밀 제목"},
		"answered": {From: "dev", Kind: "decision", Thread: "decision/db", Refs: []string{"x"}}, // an answer
		"notice":   {From: "dev", Kind: "decision", Thread: "change/add-x"},                     // asks nothing
		"question": {From: "dev", Kind: "question"},
		"todo":     {From: "dev", Kind: "todo"},
		"review":   {From: "dev", Kind: "review_request"},
		"report":   {From: "dev", Kind: "status"},
	}
	header := func(id string) mail.Header { return headers[id] }
	for want, ids := range map[string][]string{
		"user에게 새 메시지 2건 (결정 1) (dev, lead)":                     {"decision", "report"},
		"user에게 새 메시지 5건 (질문 1, 결정 1, todo 1, 검토 1) (dev, lead)": {"review", "todo", "decision", "question", "report"},
		"user에게 새 메시지 3건 (dev)":                                  {"report", "answered", "notice"},
		"user에게 새 메시지 2건 (결정 1) (?, lead)":                       {"decision", "unreadable"},
	} {
		if got := UserNoticeText(ids, header); got != want {
			t.Errorf("%v: %q, want %q", ids, got, want)
		}
	}
}
