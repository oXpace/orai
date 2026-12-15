package channel

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/state"
)

// Contract tests for keep-one-notifier-per-role (openspec notifications).

// sharedMail is one role's inbox as several channels of that role see it.
type sharedMail struct {
	mu    sync.Mutex
	ids   []string
	wakes []func()
}

func (m *sharedMail) set(ids ...string) {
	m.mu.Lock()
	m.ids = ids
	wakes := append([]func(){}, m.wakes...)
	m.mu.Unlock()
	for _, wake := range wakes {
		wake()
	}
}

type peer struct {
	*session
	stop func()
}

// startPeer runs a channel of role "design" with nonce in dir, on mail.
func startPeer(t *testing.T, dir, nonce string, mail *sharedMail) *peer {
	t.Helper()
	c := &Channel{Role: "design", Nonce: nonce, Version: "test", StateDir: dir,
		Pending: func() ([]string, error) {
			mail.mu.Lock()
			defer mail.mu.Unlock()
			return append([]string(nil), mail.ids...), nil
		},
		Watch: func(ctx context.Context, wake func()) error {
			mail.mu.Lock()
			mail.wakes = append(mail.wakes, wake)
			mail.mu.Unlock()
			<-ctx.Done()
			return nil
		}}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	s := &session{t: t, in: inW, lines: make(chan map[string]any, 64), done: make(chan error, 1),
		finished: make(chan struct{}), state: filepath.Join(dir, "design.channel.json")}
	go func() { s.done <- c.Run(inR, outW); outW.Close(); close(s.finished) }()
	go func() {
		scanner := bufio.NewScanner(outR)
		for scanner.Scan() {
			var value map[string]any
			_ = json.Unmarshal(scanner.Bytes(), &value)
			s.lines <- value
		}
	}()
	var once sync.Once
	p := &peer{session: s}
	p.stop = func() {
		once.Do(func() {
			s.in.Close()
			select {
			case <-s.finished:
			case <-time.After(5 * time.Second):
				t.Error("channel did not stop")
			}
		})
	}
	t.Cleanup(p.stop)
	return p
}

// ready runs the handshake and returns channel_ready's text.
func (p *peer) ready() string {
	p.initialize()
	reply := p.rpc("tools/call", map[string]any{"name": "channel_ready", "arguments": map[string]any{}}, 3)
	content := reply["result"].(map[string]any)["content"].([]any)
	return content[0].(map[string]any)["text"].(string)
}

func (p *peer) notification(timeout time.Duration) string {
	for {
		line := p.next(timeout)
		if line == nil {
			return ""
		}
		if line["method"] == "notifications/claude/channel" {
			return line["params"].(map[string]any)["content"].(string)
		}
	}
}

func roleState(t *testing.T, dir, nonce string) {
	t.Helper()
	if err := state.WriteJSON(filepath.Join(dir, "design.json"), map[string]any{"nonce": nonce, "captured_at": 1.0}); err != nil {
		t.Fatal(err)
	}
}

func fastRetry(t *testing.T) {
	old := Fallback
	Fallback = 50 * time.Millisecond
	t.Cleanup(func() { Fallback = old })
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("never: %s", what)
}

// Scenario: 같은 역할에 두 번째 채널이 뜬다 / 대기 채널은 상태 파일을 덮지 않는다
func TestASecondChannelOfTheRoleStandsBy(t *testing.T) {
	fastRetry(t)
	dir, mail := t.TempDir(), &sharedMail{}
	roleState(t, dir, "n1")
	a := startPeer(t, dir, "n1", mail)
	if text := a.ready(); text != "Orai channel ready." {
		t.Fatalf("owner: %q", text)
	}
	a.waitState("ready", true)
	b := startPeer(t, dir, "n1", mail)
	text := b.ready()
	if !strings.Contains(text, "다른 채널") || !strings.Contains(text, strconv.Itoa(os.Getpid())) {
		t.Fatalf("standby channel_ready: %q", text)
	}
	mail.set("m1")
	if got := a.notification(3 * time.Second); got != "새 메시지 1건 (기타 1)\n기타 IDs: m1" {
		t.Fatalf("owner notification %q", got)
	}
	if got := b.notification(300 * time.Millisecond); got != "" {
		t.Fatalf("standby notified %q", got)
	}
	standby, _ := state.ReadJSON(filepath.Join(dir, "design.channel.standby.json"))
	if len(standby) != 1 {
		t.Fatalf("standby file %v", standby)
	}
	b.stop()
	after, _ := state.ReadJSON(a.state)
	if after["ready"] != true || after["nonce"] != "n1" {
		t.Fatalf("the standby channel rewrote the state: %v", after)
	}
	if standby, _ := state.ReadJSON(filepath.Join(dir, "design.channel.standby.json")); len(standby) != 0 {
		t.Fatalf("standby entry left behind: %v", standby)
	}
}

// Scenario: 맡던 채널이 끝난다
func TestAStandbyChannelTakesOverWhenTheOwnerEnds(t *testing.T) {
	fastRetry(t)
	dir, mail := t.TempDir(), &sharedMail{}
	roleState(t, dir, "n1")
	a := startPeer(t, dir, "n1", mail)
	a.ready()
	a.waitState("ready", true)
	b := startPeer(t, dir, "n1", mail)
	b.ready()
	a.stop()
	mail.set("m1")
	if got := b.notification(3 * time.Second); got != "새 메시지 1건 (기타 1)\n기타 IDs: m1" {
		t.Fatalf("after take-over: %q", got)
	}
	b.waitState("ready", true)
}

// Scenario: 이전 실행의 채널 / 등록된 실행이 대기 중이다
func TestOnlyTheRegisteredRunNotifies(t *testing.T) {
	fastRetry(t)
	dir, mail := t.TempDir(), &sharedMail{}
	roleState(t, dir, "n1")
	old := startPeer(t, dir, "n1", mail)
	old.ready()
	old.waitState("ready", true)
	current := startPeer(t, dir, "n2", mail)
	current.ready()
	roleState(t, dir, "n2") // a second `orai design` registered n2
	mail.set("m1")
	if got := old.notification(500 * time.Millisecond); got != "" {
		t.Fatalf("the old run notified %q", got)
	}
	if got := current.notification(3 * time.Second); got != "새 메시지 1건 (기타 1)\n기타 IDs: m1" {
		t.Fatalf("registered run: %q", got)
	}
	eventually(t, "the old run's standby reason", func() bool {
		standby, _ := state.ReadJSON(filepath.Join(dir, "design.channel.standby.json"))
		for _, entry := range standby {
			if e, _ := entry.(map[string]any); e["nonce"] == "n1" && e["reason"] == "not the current run" {
				return true
			}
		}
		return false
	})
	if st, _ := state.ReadJSON(current.state); st["nonce"] != "n2" || st["ready"] != true {
		t.Fatalf("state %v", st)
	}
}

// Scenario: 이전 실행의 채널 (대기 채널이 없을 때도 알리지 않는다)
func TestAChannelOfAnOldRunNeverNotifies(t *testing.T) {
	fastRetry(t)
	dir, mail := t.TempDir(), &sharedMail{}
	roleState(t, dir, "n2")
	old := startPeer(t, dir, "n1", mail)
	old.ready()
	mail.set("m1")
	if got := old.notification(500 * time.Millisecond); got != "" {
		t.Fatalf("notified %q", got)
	}
}

// Scenario: 알린 뒤 받지 않았다 / 받은 뒤
func TestTheChannelRecordsWhatItNotified(t *testing.T) {
	fastRetry(t)
	dir, mail := t.TempDir(), &sharedMail{}
	roleState(t, dir, "n1")
	a := startPeer(t, dir, "n1", mail)
	a.ready()
	a.waitState("ready", true)
	before := float64(time.Now().Unix())
	mail.set("m1", "m2")
	a.notification(3 * time.Second)
	eventually(t, "notified m1 and m2", func() bool {
		st, _ := state.ReadJSON(a.state)
		notified, _ := st["notified"].(map[string]any)
		at, _ := notified["m1"].(float64)
		last, _ := st["last_notified_at"].(float64)
		return len(notified) == 2 && at >= before && last >= before
	})
	mail.set("m2") // m1 was received
	eventually(t, "m1 dropped from the record", func() bool {
		st, _ := state.ReadJSON(a.state)
		notified, _ := st["notified"].(map[string]any)
		_, hasM1 := notified["m1"]
		return len(notified) == 1 && !hasM1
	})
}

// Scenario: 수락 회신만 왔다 / 뒤이어 깨우는 메시지가 왔다 (Claude)
func TestTheChannelHoldsPassiveMessagesForTheNextNotification(t *testing.T) {
	fastRetry(t)
	s := startWith(t, func(c *Channel) {
		c.Header = func(id string) mail.Head {
			if id == "p" {
				return mail.Head{Kind: "status", Notify: mail.NotifyPassive}
			}
			return mail.Head{Kind: "question"}
		}
	})
	s.initialize()
	s.rpc("tools/call", map[string]any{"name": "channel_ready", "arguments": map[string]any{}}, 3)
	s.waitState("ready", true)
	s.mail.set([]string{"p"}, nil)
	if extra := s.next(400 * time.Millisecond); extra != nil {
		t.Fatalf("a passive message alone notified: %v", extra)
	}
	s.mail.set([]string{"p", "w"}, nil)
	note := s.next(3 * time.Second)
	if note == nil || note["params"].(map[string]any)["content"] != "새 메시지 2건 (요청 1, 상태·답 1)\n요청 IDs: w\n상태·답 IDs: p" {
		t.Fatalf("notification %v", note)
	}
	eventually(t, "both IDs recorded as notified", func() bool {
		st, _ := state.ReadJSON(s.state)
		notified, _ := st["notified"].(map[string]any)
		return len(notified) == 2
	})
}

// A role state that cannot be read does not retire the channel.
func TestAnUnreadableRoleStateDoesNotRetireTheChannel(t *testing.T) {
	fastRetry(t)
	dir, mail := t.TempDir(), &sharedMail{}
	a := startPeer(t, dir, "n1", mail) // no role state written
	a.ready()
	a.waitState("ready", true)
	mail.set("m1")
	if got := a.notification(3 * time.Second); got != "새 메시지 1건 (기타 1)\n기타 IDs: m1" {
		t.Fatalf("notification %q", got)
	}
}

// Scenario: 받지 않은 알림 (Claude)
func TestTheChannelRingsAnUnreceivedNoticeOnceMore(t *testing.T) {
	fastRetry(t)
	saved := providers.ReRingAfter
	t.Cleanup(func() { providers.ReRingAfter = saved })
	providers.ReRingAfter = 300 * time.Millisecond
	s := startWith(t, nil)
	s.initialize()
	s.rpc("tools/call", map[string]any{"name": "channel_ready", "arguments": map[string]any{}}, 3)
	s.waitState("ready", true)
	s.mail.set([]string{"m1"}, nil)
	if first := s.next(3 * time.Second); first == nil {
		t.Fatal("no first notification")
	}
	again := s.next(3 * time.Second)
	if again == nil || again["params"].(map[string]any)["content"] != "새 메시지 1건 (기타 1)\n기타 IDs: m1" {
		t.Fatalf("second notification %v", again)
	}
	if third := s.next(time.Second); third != nil {
		t.Fatalf("rang a third time: %v", third)
	}
}

// Scenario: 상태만 온다 / 기다리는 중에 요청이 온다 (Claude)
func TestTheChannelHoldsStatusOnlyNoticesUntilARequest(t *testing.T) {
	fastRetry(t)
	saved, savedSettle := providers.SettleReplies, providers.Settle
	t.Cleanup(func() { providers.SettleReplies, providers.Settle = saved, savedSettle })
	providers.SettleReplies, providers.Settle = 400*time.Millisecond, 0 // the hold, not the 1s settle, must keep s1 back
	s := startWith(t, func(c *Channel) {
		c.Header = func(id string) mail.Head {
			if id == "t" {
				return mail.Head{Kind: "todo"}
			}
			return mail.Head{Kind: "status"}
		}
	})
	s.initialize()
	s.rpc("tools/call", map[string]any{"name": "channel_ready", "arguments": map[string]any{}}, 3)
	s.waitState("ready", true)
	s.mail.set([]string{"s1"}, nil)
	if early := s.next(300 * time.Millisecond); early != nil {
		t.Fatalf("a status alone went out at once: %v", early)
	}
	note := s.next(3 * time.Second) // the next check after the wait sends it
	if note == nil || note["params"].(map[string]any)["content"] != "새 메시지 1건 (상태·답 1)\n상태·답 IDs: s1" {
		t.Fatalf("notification %v", note)
	}
	providers.SettleReplies = time.Hour
	s.mail.set([]string{"s1", "s3"}, nil)
	if early := s.next(300 * time.Millisecond); early != nil {
		t.Fatalf("s3 alone went out at once: %v", early)
	}
	s.mail.set([]string{"s1", "s3", "t"}, nil)
	note = s.next(3 * time.Second)
	if note == nil || note["params"].(map[string]any)["content"] != "새 메시지 2건 (요청 1, 상태·답 1)\n요청 IDs: t\n상태·답 IDs: s3" {
		t.Fatalf("notification %v", note)
	}
}
