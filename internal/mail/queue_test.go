package mail

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/state"
)

func newRoot(t *testing.T, handles ...string) Root {
	t.Helper()
	root := Root(filepath.Join(t.TempDir(), "mail", "orai"))
	if err := Init(root, handles); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestInitKeepsKnownHandlesAndIsPrivate(t *testing.T) {
	root := newRoot(t, "lead", "user", "senior")
	if err := Init(root, []string{"dev", "lead", "user"}); err != nil {
		t.Fatal(err)
	}
	agents, _ := root.Agents()
	if strings.Join(agents, ",") != "dev,lead,senior,user" {
		t.Fatalf("agents = %v", agents)
	}
	info, _ := os.Stat(root.box("dev", "inbox/new"))
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("mailbox mode %v", info.Mode().Perm())
	}
	if missing := root.Missing([]string{"dev", "ghost"}); len(missing) != 1 || missing[0] != "ghost" {
		t.Fatalf("missing = %v", missing)
	}
}

func TestSendListDrainReplyContract(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	body := "@literal $(do-not-run) `literal`\n두 번째 줄"
	sent, err := root.Send("lead", []string{"dev"}, body, SendOptions{Kind: "question"})
	if err != nil {
		t.Fatal(err)
	}
	if sent.Thread != "p2p/dev__lead" || sent.Session != "orai" || !sent.Outbox.Written {
		t.Fatalf("send result %+v", sent)
	}
	if _, err := os.Stat(root.box("lead", "outbox/sent/") + "/" + sent.ID + ".md"); err != nil {
		t.Fatal("no outbox copy:", err)
	}
	listed, _ := root.ListNew("dev")
	if len(listed) != 1 || listed[0].ID != sent.ID || listed[0].Kind != "question" || listed[0].Priority != "normal" {
		t.Fatalf("list %+v", listed)
	}
	// Listing never consumes.
	if again, _ := root.ListNew("dev"); len(again) != 1 {
		t.Fatal("list consumed a message")
	}
	drained, err := root.Drain("dev", 20, true)
	if err != nil || drained.Count != 1 || strings.TrimRight(*drained.Drained[0].Body, "\n") != body {
		t.Fatalf("drain %+v %v", drained, err)
	}
	if _, err := os.Stat(filepath.Join(root.box("dev", "receipts"), sent.ID+"__dev__drained.json")); err != nil {
		t.Fatal("no receipt:", err)
	}
	reply, err := root.Reply("dev", sent.ID, "answer\n근거", "")
	if err != nil {
		t.Fatal(err)
	}
	if reply.InReplyTo != sent.ID || reply.OrigBox != "cur" || !strings.HasPrefix(reply.Subject, "Re: @literal") {
		t.Fatalf("reply %+v", reply)
	}
	got, _ := root.Drain("lead", 0, true)
	if got.Count != 1 || got.Drained[0].Kind != "answer" || got.Drained[0].Thread != sent.Thread {
		t.Fatalf("reply delivery %+v", got)
	}
	empty, _ := root.Drain("dev", 20, true)
	if empty.Count != 0 || empty.Drained == nil {
		t.Fatalf("empty drain must be an empty list: %+v", empty)
	}
}

func TestReadByIDReceivesOnlyThatMessage(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	first, _ := root.Send("lead", []string{"dev"}, "first", SendOptions{})
	time.Sleep(2 * time.Millisecond)
	second, _ := root.Send("lead", []string{"dev"}, "second", SendOptions{})
	got, err := root.Read("dev", first.ID)
	if err != nil || got.Header.ID != first.ID || got.Body != "first\n" {
		t.Fatalf("read %+v %v", got, err)
	}
	pending, _ := root.Pending("dev")
	if len(pending) != 1 || pending[0] != second.ID {
		t.Fatalf("pending %v", pending)
	}
	// Reading it again still works, and says it is a repeat with the time of receipt.
	if again, err := root.Read("dev", first.ID); err != nil || !again.AlreadyReceived || again.ReceivedAt == "" ||
		again.Body != got.Body || got.AlreadyReceived {
		t.Fatalf("repeat read: %+v, %v (first read flagged: %v)", again, err, got.AlreadyReceived)
	}
	if _, err := root.Read("dev", first.ID); err != nil {
		t.Fatal("an already received message is still readable:", err)
	}
	for _, bad := range []string{"missing", "../lead/inbox/new/x", ""} {
		if _, err := root.Read("dev", bad); err == nil {
			t.Fatalf("read %q succeeded", bad)
		}
	}
	limited, _ := root.Drain("dev", 1, false)
	if limited.Count != 1 || limited.Drained[0].Body != nil {
		t.Fatalf("limit/include-body %+v", limited)
	}
}

func TestSendRejectsEmptyBodyBadKindAndUnknownHandle(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	for _, tc := range []struct {
		to, body, kind string
	}{{"dev", " ", ""}, {"dev", "x", "chat"}, {"ghost", "x", ""}} {
		if _, err := root.Send("lead", []string{tc.to}, tc.body, SendOptions{Kind: tc.kind}); err == nil {
			t.Fatalf("send %+v succeeded", tc)
		}
	}
	if _, err := root.Reply("dev", "missing", "x", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reply to missing: %v", err)
	}
}

func TestDeliveryNeverReplacesAnExistingMessage(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	if err := root.deliver("dev", "same.md", []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := root.deliver("dev", "same.md", []byte("two")); err == nil {
		t.Fatal("second delivery replaced the first")
	}
	data, _ := os.ReadFile(filepath.Join(root.box("dev", "inbox/new"), "same.md"))
	if string(data) != "one" {
		t.Fatalf("content %q", data)
	}
	if left, _ := os.ReadDir(root.box("dev", "inbox/tmp")); len(left) != 0 {
		t.Fatalf("tmp leftovers: %v", left)
	}
}

func TestWatchWakesOnDelivery(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wakes := make(chan struct{}, 16)
	go func() { _ = root.Watch(ctx, "dev", time.Hour, func() { wakes <- struct{}{} }) }()
	<-wakes // initial wake
	start := time.Now()
	if _, err := root.Send("lead", []string{"dev"}, "ping", SendOptions{}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-wakes:
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("wake after %v", elapsed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no wake on delivery")
	}
}

// amqEnv points the real AMQ CLI at an exact root with a fixed identity.
func amqEnv(root Root, me string) []string {
	env := []string{"AM_ROOT=" + string(root), "AM_BASE_ROOT=" + string(root), "AM_ME=" + me, "AMQ_NO_UPDATE_CHECK=1"}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "AM_") && !strings.HasPrefix(kv, "AMQ_") {
			env = append(env, kv)
		}
	}
	return env
}

func amq(t *testing.T, root Root, me string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("amq", args...)
	cmd.Env = amqEnv(root, me)
	out, err := cmd.Output()
	if err != nil {
		stderr := ""
		if exit, ok := err.(*exec.ExitError); ok {
			stderr = string(exit.Stderr)
		}
		t.Fatalf("amq %v: %v %s", args, err, stderr)
	}
	return out
}

// The disk format is shared with AMQ: each side reads and answers what the other wrote.
// A reply to a todo is a status on both sides (AMQ 0.124.0).
func TestInteroperatesWithRealAMQ(t *testing.T) {
	if _, err := exec.LookPath("amq"); err != nil {
		t.Skip("amq not installed")
	}
	root := newRoot(t, "dev", "lead", "user")
	sent, err := root.Send("lead", []string{"dev"}, "from orai 본문", SendOptions{Kind: "question"})
	if err != nil {
		t.Fatal(err)
	}
	var drained struct {
		Drained []struct{ ID, Body, Kind, Thread string }
		Count   int
	}
	if err := json.Unmarshal(amq(t, root, "dev", "drain", "--include-body", "--json"), &drained); err != nil {
		t.Fatal(err)
	}
	if drained.Count != 1 || drained.Drained[0].ID != sent.ID || drained.Drained[0].Body != "from orai 본문\n" {
		t.Fatalf("amq drained %+v", drained)
	}
	amq(t, root, "dev", "reply", "--id", sent.ID, "--body", "from amq", "--json")
	got, err := root.Drain("lead", 0, true)
	if err != nil || got.Count != 1 || *got.Drained[0].Body != "from amq\n" || got.Drained[0].Kind != "answer" ||
		got.Drained[0].Thread != sent.Thread {
		t.Fatalf("orai received %+v %v", got, err)
	}
	amq(t, root, "user", "send", "--to", "dev", "--kind", "todo", "--body", "desktop", "--json")
	pending, _ := root.Pending("dev")
	if len(pending) != 1 {
		t.Fatalf("pending %v", pending)
	}
	if _, err := root.Reply("dev", pending[0], "done", ""); err != nil {
		t.Fatal(err)
	}
	var listed []struct{ Kind, From string }
	if err := json.Unmarshal(amq(t, root, "user", "list", "--new", "--json"), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].From != "dev" || listed[0].Kind != "status" {
		t.Fatalf("amq listed %+v", listed)
	}
}

func TestUnreadableMessageIsDeadLetteredWithoutBlockingTheInbox(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	good, _ := root.Send("lead", []string{"dev"}, "good", SendOptions{})
	badPath := filepath.Join(root.box("dev", "inbox/new"), "bad.md")
	if err := os.WriteFile(badPath, []byte("not a message"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Notifiers see every ID; listing and draining are not stopped by the bad file.
	if pending, err := root.Pending("dev"); err != nil || strings.Join(pending, ",") != good.ID+",bad" {
		t.Fatalf("pending %v %v", pending, err)
	}
	if listed, err := root.ListNew("dev"); err != nil || len(listed) != 1 || listed[0].ID != good.ID {
		t.Fatalf("list %+v %v", listed, err)
	}
	drained, err := root.Drain("dev", 0, true)
	if err != nil || drained.Count != 1 || drained.Drained[0].ID != good.ID {
		t.Fatalf("drain %+v %v", drained, err)
	}
	if len(drained.DeadLettered) != 1 || drained.DeadLettered[0].ID != "bad" || drained.DeadLettered[0].Error != "" ||
		drained.DeadLettered[0].Reason == "" {
		t.Fatalf("dead letters %+v", drained.DeadLettered)
	}
	moved, err := os.ReadFile(filepath.Join(root.box("dev", "dlq/new"), "bad.md"))
	if err != nil || string(moved) != "not a message" {
		t.Fatalf("dlq copy %q %v", moved, err)
	}
	if left, _ := os.ReadDir(root.box("dev", "inbox/new")); len(left) != 0 {
		t.Fatalf("inbox/new keeps %v", left)
	}
	if again, _ := root.Drain("dev", 0, true); again.Count != 0 || len(again.DeadLettered) != 0 {
		t.Fatalf("second drain %+v", again)
	}
}

func TestReadingAnUnreadableMessageByIDDeadLettersIt(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	if err := os.WriteFile(filepath.Join(root.box("dev", "inbox/new"), "bad.md"), []byte("---json\n{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Read("dev", "bad"); err == nil || !strings.Contains(err.Error(), "dlq") {
		t.Fatalf("read of a bad message: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root.box("dev", "dlq/new"), "bad.md")); err != nil {
		t.Fatal("not dead-lettered:", err)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 0 {
		t.Fatalf("pending %v", pending)
	}
}

func TestAFailedReceiptStillHandsOverTheMessage(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	sent, _ := root.Send("lead", []string{"dev"}, "keep me", SendOptions{})
	// A non-empty directory where the receipt goes makes its rename fail, even as root.
	blocker := root.receiptPath("dev", sent.ID)
	if err := os.MkdirAll(filepath.Join(blocker, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	drained, err := root.Drain("dev", 0, true)
	if err != nil || drained.Count != 1 || *drained.Drained[0].Body != "keep me\n" || drained.Drained[0].ReceiptError == "" {
		t.Fatalf("drain %+v %v", drained, err)
	}
	if err := os.RemoveAll(blocker); err != nil {
		t.Fatal(err)
	}
	// The next read of the message writes the missing receipt.
	if got, err := root.Read("dev", sent.ID); err != nil || !got.AlreadyReceived {
		t.Fatalf("read %+v %v", got, err)
	}
	if root.receivedAt("dev", sent.ID) == "" {
		t.Fatal("receipt was not repaired")
	}
}

func TestReplyToTodoIsStatus(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	todo, _ := root.Send("lead", []string{"dev"}, "do it", SendOptions{Kind: "todo"})
	if _, err := root.Reply("dev", todo.ID, "done", ""); err != nil {
		t.Fatal(err)
	}
	got, _ := root.Drain("lead", 0, false)
	if got.Count != 1 || got.Drained[0].Kind != "status" || got.Drained[0].Priority != "low" {
		t.Fatalf("reply to todo %+v", got)
	}
}

func TestPendingReadsNamesOnly(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	dir := root.box("dev", "inbox/new")
	for _, name := range []string{"a.md", "notes.txt", ".hidden.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "d.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	if pending, err := root.Pending("dev"); err != nil || strings.Join(pending, ",") != "a" {
		t.Fatalf("pending %v %v", pending, err)
	}
}

// A dead-letter move interrupted between its link and its remove leaves the file in
// both folders. The next drain finishes the move instead of failing on it forever.
func TestAnInterruptedDeadLetterMoveIsFinished(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	source := filepath.Join(root.box("dev", "inbox/new"), "bad.md")
	if err := os.WriteFile(source, []byte("not a message"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(source, filepath.Join(root.box("dev", "dlq/new"), "bad.md")); err != nil {
		t.Fatal(err)
	}
	drained, err := root.Drain("dev", 0, true)
	if err != nil || len(drained.DeadLettered) != 1 || drained.DeadLettered[0].Error != "" {
		t.Fatalf("drain %+v %v", drained, err)
	}
	if left, _ := os.ReadDir(root.box("dev", "inbox/new")); len(left) != 0 {
		t.Fatalf("inbox/new keeps %v", left)
	}
	// A different file under the same name is reported and kept, never overwritten.
	if err := os.WriteFile(source, []byte("another"), 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := root.Drain("dev", 0, true)
	if err != nil || len(again.DeadLettered) != 1 || again.DeadLettered[0].Error == "" {
		t.Fatalf("second drain %+v %v", again, err)
	}
	if kept, _ := os.ReadFile(filepath.Join(root.box("dev", "dlq/new"), "bad.md")); string(kept) != "not a message" {
		t.Fatalf("dlq copy replaced: %q", kept)
	}
}

// 시나리오: 같은 thread에 다시 답하기 / 제목 없는 todo에 답한다
func TestLatestInThreadAndSubjectFromFirstLine(t *testing.T) {
	root := Root(filepath.Join(t.TempDir(), "mail", "s"))
	if err := Init(root, []string{"lead", "dev"}); err != nil {
		t.Fatal(err)
	}
	first, _ := root.Send("lead", []string{"dev"}, "change: add-x task: 1.1\n본문", SendOptions{Kind: "todo", Thread: "change/add-x"})
	time.Sleep(5 * time.Millisecond)
	second, _ := root.Send("lead", []string{"dev"}, "change: add-x task: 1.2", SendOptions{Kind: "todo", Thread: "change/add-x"})
	root.Send("dev", []string{"lead"}, "mine", SendOptions{Thread: "change/add-x"})
	id, err := root.LatestInThread("dev", "change/add-x")
	if err != nil || id != second.ID || id == first.ID {
		t.Fatalf("latest %q %v", id, err)
	}
	if _, err := root.LatestInThread("dev", "change/none"); err == nil {
		t.Fatal("an empty thread must fail")
	}
	reply, err := root.Reply("dev", first.ID, "확인", "")
	if err != nil || reply.Subject != "Re: change: add-x task: 1.1" {
		t.Fatalf("subject %q %v", reply.Subject, err)
	}
	if FirstLine("\n  "+strings.Repeat("가", 70)+"\nx", 60) != strings.Repeat("가", 60)+"…" {
		t.Fatal("first line is not cut at 60 runes")
	}
}

// 시나리오: 짧은 ID로 받기
func TestShortIDsResolveWithinTheOwnMailbox(t *testing.T) {
	root := Root(filepath.Join(t.TempDir(), "mail", "s"))
	if err := Init(root, []string{"lead", "dev"}); err != nil {
		t.Fatal(err)
	}
	sent, _ := root.Send("lead", []string{"dev"}, "hello", SendOptions{Kind: "question"})
	short := ShortID(sent.ID)
	if len(short) != 8 || !strings.HasSuffix(sent.ID, "_"+short) || ShortID("mail-1") != "mail-1" {
		t.Fatalf("short %q of %q", short, sent.ID)
	}
	got, err := root.Read("dev", short)
	if err != nil || got.Header.ID != sent.ID {
		t.Fatalf("read by short id: %+v %v", got, err)
	}
	again, err := root.Read("dev", short)
	if err != nil || !again.AlreadyReceived || again.ReceivedAt == "" {
		t.Fatalf("second read by short id: %+v %v", again, err)
	}
	if shown, err := root.Show("lead", short); err != nil || shown.Box != "sent" {
		t.Fatalf("show sent by short id: %+v %v", shown, err)
	}
	if reply, err := root.Reply("dev", short, "answer", ""); err != nil || reply.InReplyTo != sent.ID {
		t.Fatalf("reply by short id: %+v %v", reply, err)
	}
	// Two messages ending the same way: the short form is refused, the full ID works.
	twin := strings.Replace(sent.ID, "_pid", "_pid9", 1)
	data, _ := os.ReadFile(filepath.Join(root.box("dev", "inbox/cur"), sent.ID+".md"))
	os.WriteFile(filepath.Join(root.box("dev", "inbox/cur"), twin+".md"), []byte(strings.ReplaceAll(string(data), sent.ID, twin)), 0o600)
	if _, err := root.Original("dev", short); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("ambiguous short id: %v", err)
	}
	if _, err := root.Original("dev", sent.ID); err != nil {
		t.Fatal(err)
	}
}

// 시나리오: 한도를 넘는 메시지는 보내지 않는다
func TestSendRefusesAMessageOverTheLimitBeforeDelivery(t *testing.T) {
	root := newRoot(t, "lead", "dev")
	big := strings.Repeat("가", maxMessageSize/3+1)
	if _, err := root.Send("lead", []string{"dev"}, big, SendOptions{}); err == nil || !strings.Contains(err.Error(), "nothing was sent") {
		t.Fatalf("send: %v", err)
	}
	if pending, _ := root.Pending("dev"); len(pending) != 0 {
		t.Fatalf("delivered: %v", pending)
	}
	small, err := root.Send("lead", []string{"dev"}, "hi", SendOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := root.Reply("dev", small.ID, big, ""); err == nil || !strings.Contains(err.Error(), "nothing was sent") {
		t.Fatalf("reply: %v", err)
	}
}

// 시나리오: 일부만 배달됐다
func TestSendReportsAPartialDelivery(t *testing.T) {
	root := newRoot(t, "lead", "a", "b", "c")
	real := deliverTo
	t.Cleanup(func() { deliverTo = real })
	deliverTo = func(r Root, handle, name string, data []byte) error {
		if handle == "b" {
			return errors.New("disk full")
		}
		return real(r, handle, name, data)
	}
	result, err := root.Send("lead", []string{"a", "b", "c"}, "hi", SendOptions{Thread: "t"})
	var partial *PartialDeliveryError
	if !errors.As(err, &partial) || !strings.Contains(err.Error(), "already delivered to a") {
		t.Fatalf("err %v", err)
	}
	d := result.Delivery
	if result.ID == "" || d == nil || strings.Join(d.Delivered, ",") != "a" || d.Failed != "b" ||
		strings.Join(d.Pending, ",") != "c" || !strings.Contains(d.Error, "disk full") || partial.Result.ID != result.ID {
		t.Fatalf("result %+v delivery %+v", result, d)
	}
	if got, _ := root.Pending("a"); len(got) != 1 || got[0] != result.ID {
		t.Fatalf("a got %v", got)
	}
	// The sender keeps its copy: the request was delivered to someone.
	if _, err := os.Stat(filepath.Join(root.box("lead", "outbox/sent"), result.ID+".md")); err != nil || !result.Outbox.Written {
		t.Fatalf("outbox copy: %v %+v", err, result.Outbox)
	}
	// Failing on the first recipient delivers nothing and leaves nothing.
	deliverTo = func(Root, string, string, []byte) error { return errors.New("no") }
	if result, err := root.Send("lead", []string{"a", "c"}, "hi", SendOptions{Thread: "t"}); err == nil || errors.As(err, &partial) || result.ID != "" {
		t.Fatalf("first failed: %+v %v", result, err)
	}
}

// 시나리오: 배달 / 디렉터리 fsync를 지원하지 않는 마운트 (이슈 12)
func TestDeliveryReportsOnlyAfterTheDirectoryFlush(t *testing.T) {
	root := newRoot(t, "dev", "lead", "user")
	saved := state.DirSync
	t.Cleanup(func() { state.DirSync = saved })

	state.DirSync = func(*os.File) error { return syscall.EIO }
	if _, err := root.Send("lead", []string{"dev"}, "본문", SendOptions{Kind: "question"}); err == nil {
		t.Fatal("a delivery whose directory flush failed reported success")
	}

	for _, errno := range []syscall.Errno{syscall.EINVAL, syscall.ENOTSUP} {
		state.DirSync = func(*os.File) error { return errno }
		if _, err := root.Send("lead", []string{"dev"}, "본문", SendOptions{Kind: "question"}); err != nil {
			t.Fatalf("%v: a mount without directory fsync failed the delivery: %v", errno, err)
		}
		if err := state.WriteJSON(filepath.Join(t.TempDir(), "state.json"), map[string]any{"a": 1}); err != nil {
			t.Fatalf("%v: replacing a state file failed: %v", errno, err)
		}
	}
}
