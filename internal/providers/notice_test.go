package providers

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
)

// Contract tests for openspec change group-notices-by-kind.

func heads(kinds map[string]string) func(string) mail.Head {
	return func(id string) mail.Head {
		kind := kinds[id]
		if kind == "passive" {
			return mail.Head{Kind: "status", Notify: mail.NotifyPassive}
		}
		return mail.Head{Kind: kind}
	}
}

// 시나리오: 메시지 하나가 도착한다 / 요청과 상태가 섞여 온다 / 머리말이 깨진 메시지
// (test IDs sort as arrival order, like real ones that start with the time)
func TestNoticeGroupsIDsByKindRequestsFirst(t *testing.T) {
	head := heads(map[string]string{"s1": "status", "t": "todo", "s2": "answer", "q": "question",
		"r": "review_response", "x": "", "p": "passive", "d": "decision", "b": "brainstorm", "v": "review_request"})
	if got := Notice([]string{"t"}, head); got != "오라이: 새 메시지 1건 (요청 1)\n요청 IDs: t" {
		t.Fatalf("one todo: %q", got)
	}
	if got := Notice([]string{"s1", "t", "s2"}, head); got != "오라이: 새 메시지 3건 (요청 1, 상태·답 2)\n요청 IDs: t\n상태·답 IDs: s1, s2" {
		t.Fatalf("mixed: %q", got)
	}
	got := Notice([]string{"p", "x", "r", "q", "d", "b", "v"}, head)
	want := "오라이: 새 메시지 7건 (요청 4, 기타 1, 상태·답 2)\n요청 IDs: b, d, q, v\n기타 IDs: x\n상태·답 IDs: p, r"
	if got != want {
		t.Fatalf("all groups:\n%s\nwant\n%s", got, want)
	}
	// No header known: every ID is 기타.
	if got := Notice([]string{"a"}, nil); got != "오라이: 새 메시지 1건 (기타 1)\n기타 IDs: a" {
		t.Fatalf("no header: %q", got)
	}
}

// 시나리오: Claude 채널의 알림
func TestChannelNoticeDropsTheServerName(t *testing.T) {
	head := heads(map[string]string{"q": "question"})
	if got := ChannelNotice([]string{"q"}, head); got != "새 메시지 1건 (요청 1)\n요청 IDs: q" {
		t.Fatalf("channel notice %q", got)
	}
}

// 시나리오: 알림은 짧은 ID를 싣는다, in arrival order within a group
func TestNoticeCarriesShortIDsInArrivalOrder(t *testing.T) {
	ids := []string{"2026-12-01T01-09-58.000Z_pid2_0a000000", "2026-12-01T01-09-57.577Z_pid21786_ff12ab34"}
	got := Notice(ids, nil)
	if !strings.HasSuffix(got, "\n기타 IDs: ff12ab34, 0a000000") {
		t.Fatalf("notice %q", got)
	}
}

func withSettleReplies(t *testing.T, d time.Duration) {
	saved := SettleReplies
	t.Cleanup(func() { SettleReplies = saved })
	SettleReplies = d
}

// 시나리오: 상태만 온다 (Codex)
func TestCodexHoldsStatusOnlyBatches(t *testing.T) {
	withSettleReplies(t, 300*time.Millisecond)
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"s1"}, {"s1", "s2"}, {"s1", "s2"}}
	n := h.notifier()
	n.Header = heads(map[string]string{"s1": "status", "s2": "answer"})
	n.Step()
	n.Step()
	if len(h.calls) != 0 {
		t.Fatalf("a status-only batch went out early: %q", h.calls)
	}
	time.Sleep(350 * time.Millisecond)
	n.Step()
	if len(h.calls) != 1 || h.calls[0] != "오라이: 새 메시지 2건 (상태·답 2)\n상태·답 IDs: s1, s2" {
		t.Fatalf("calls %q", h.calls)
	}
	if records, _, _ := ReadLedger(h.files, "s1"); len(records) != 1 {
		t.Fatalf("s1 ledger %+v", records)
	}
}

// 시나리오: 기다리는 중에 요청이 온다 (Codex)
func TestCodexRequestEndsTheStatusWait(t *testing.T) {
	withSettleReplies(t, time.Hour)
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"s"}, {"s", "t"}}
	n := h.notifier()
	n.Header = heads(map[string]string{"s": "status", "t": "todo"})
	n.Step()
	if len(h.calls) != 0 {
		t.Fatalf("status alone: %q", h.calls)
	}
	n.Step()
	if len(h.calls) != 1 || h.calls[0] != "오라이: 새 메시지 2건 (요청 1, 상태·답 1)\n요청 IDs: t\n상태·답 IDs: s" {
		t.Fatalf("calls %q", h.calls)
	}
}

// 시나리오: 머리말이 깨진 메시지 — an unreadable header wakes at once as 기타.
func TestCodexAnnouncesAnUnreadableHeaderAtOnce(t *testing.T) {
	withSettleReplies(t, time.Hour)
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"b"}}
	n := h.notifier()
	reads := map[string]int{}
	n.Header = func(id string) mail.Head { reads[id]++; return mail.Head{} }
	n.Step()
	if len(h.calls) != 1 || h.calls[0] != "오라이: 새 메시지 1건 (기타 1)\n기타 IDs: b" {
		t.Fatalf("calls %q", h.calls)
	}
	if reads["b"] != 1 {
		t.Fatalf("header read %d times", reads["b"])
	}
}

// 시나리오: 전달 실패 — a status batch whose wait has passed is retried at once.
func TestCodexRetriesAFailedStatusNoticeWithoutANewWait(t *testing.T) {
	withSettleReplies(t, 200*time.Millisecond)
	h := newHarness(t, true, "run-one")
	h.pending = [][]string{{"s"}, {"s"}, {"s"}, {"s", "s2"}, {"s", "s2"}}
	h.queue = []error{errors.New("offline")}
	n := h.notifier()
	n.Header = heads(map[string]string{"s": "status", "s2": "status"})
	n.Step()
	time.Sleep(250 * time.Millisecond)
	n.Step() // the wait has passed; delivery fails
	n.Step() // retried at once
	if len(h.calls) != 2 || h.calls[1] != "오라이: 새 메시지 1건 (상태·답 1)\n상태·답 IDs: s" {
		t.Fatalf("calls %q", h.calls)
	}
	n.Step() // a new status starts a new wait
	if len(h.calls) != 2 {
		t.Fatalf("s2 went out without its own wait: %q", h.calls)
	}
}

// SettleReplies 0 turns the wait off.
func TestReplyHoldIsOffAtZero(t *testing.T) {
	withSettleReplies(t, 0)
	var hold ReplyHold
	group := func(string) Group { return GroupReply }
	if !hold.Due([]string{"s"}, group, time.Now()) {
		t.Fatal("a zero SettleReplies held a status")
	}
}
