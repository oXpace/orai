package providers

import (
	"sync"
	"testing"
	"time"
)

// The delivery tests feed pending lists step by step; settling would read ahead.
func init() { Settle = 0 }

// 시나리오: 거의 동시에 온 세 메시지
func TestFreshWaitsForMessagesArrivingTogether(t *testing.T) {
	Settle = 300 * time.Millisecond
	defer func() { Settle = 0 }()
	var mu sync.Mutex
	ids := []string{"a"}
	go func() {
		time.Sleep(100 * time.Millisecond)
		mu.Lock()
		ids = append(ids, "b", "c")
		mu.Unlock()
	}()
	pending := func() ([]string, error) {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), ids...), nil
	}
	_, fresh, err := Fresh(pending, map[string]bool{})
	if err != nil || len(fresh) != 3 {
		t.Fatalf("one notice should carry all three: %v %v", fresh, err)
	}
	if _, fresh, _ := Fresh(pending, map[string]bool{"a": true, "b": true, "c": true}); len(fresh) != 0 {
		t.Fatalf("nothing new: %v", fresh)
	}
}

// 시나리오: 알림은 짧은 ID를 싣는다
func TestNoticeCarriesShortIDs(t *testing.T) {
	got := Notice([]string{"2026-12-01T01-09-57.577Z_pid21786_ff12ab34", "2026-12-01T01-09-58.000Z_pid2_0a000000"})
	if got != NoticePrefix+"ff12ab34, 0a000000" { // arrival order, not the short IDs sorted
		t.Fatalf("notice %q", got)
	}
}
