package mail

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Contract tests for wake-only-when-needed (openspec mailbox).

// Scenario: passive 머리말 / 깨진 파일이 있어도 알림 ID가 나온다
func TestPassiveReadsOnlyTheHeader(t *testing.T) {
	root := newRoot(t, "dev", "lead")
	passive, err := root.Send("lead", []string{"dev"}, "수락", SendOptions{Kind: "status", Notify: NotifyPassive})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := root.Send("lead", []string{"dev"}, "질문", SendOptions{Kind: "question"})
	if err != nil {
		t.Fatal(err)
	}
	newDir := filepath.Join(string(root), "agents", "dev", "inbox", "new")
	broken := "2026-12-03T00-00-00.000Z_pid1_deadbeef"
	if err := os.WriteFile(filepath.Join(newDir, broken+".md"), []byte("not a message"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A header too large to fit the limit is not trusted to be passive.
	big := "2026-12-03T00-00-01.000Z_pid1_feedface"
	huge := "---json\n{\"subject\": \"" + strings.Repeat("x", 5000) + "\", \"notify\": \"passive\"}\n---\nbody\n"
	if err := os.WriteFile(filepath.Join(newDir, big+".md"), []byte(huge), 0o600); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{passive.ID: true, plain.ID: false, broken: false, big: false, "missing": false} {
		if got := root.Passive("dev", id); got != want {
			t.Errorf("Passive(%s) = %v, want %v", id, got, want)
		}
	}
	ids, err := root.Pending("dev")
	if err != nil || len(ids) != 4 {
		t.Fatalf("pending %v %v", ids, err)
	}
	if _, err := root.Send("lead", []string{"dev"}, "x", SendOptions{Notify: "later"}); err == nil {
		t.Fatal("accepted an unknown notify value")
	}
}

// AMQ writes and reads the same field.
func TestNotifyInteroperatesWithRealAMQ(t *testing.T) {
	if _, err := exec.LookPath("amq"); err != nil {
		t.Skip("amq not installed")
	}
	root := newRoot(t, "dev", "lead")
	amq(t, root, "lead", "send", "--to", "dev", "--body", "from amq", "--notify", "passive", "--json")
	ids, _ := root.Pending("dev")
	if len(ids) != 1 || !root.Passive("dev", ids[0]) {
		t.Fatalf("amq's passive message: %v", ids)
	}
	sent, err := root.Send("dev", []string{"lead"}, "from orai", SendOptions{Notify: NotifyPassive})
	if err != nil {
		t.Fatal(err)
	}
	out := string(amq(t, root, "lead", "read", "--id", sent.ID, "--json"))
	if !strings.Contains(out, `"notify": "passive"`) && !strings.Contains(out, `"notify":"passive"`) {
		t.Fatalf("amq read: %s", out)
	}
}

// Scenario: 머리말이 깨진 메시지 / kind와 notify는 머리말에서만 읽는다
func TestHeadReadsKindAndNotifyFromTheHeaderOnly(t *testing.T) {
	root := newRoot(t, "dev", "lead")
	body := strings.Repeat("x", 5000) + "\n---json\n{\"kind\": \"todo\"}\n"
	status, err := root.Send("lead", []string{"dev"}, body, SendOptions{Kind: "status"})
	if err != nil {
		t.Fatal(err)
	}
	passive, _ := root.Send("lead", []string{"dev"}, "수락", SendOptions{Kind: "status", Notify: NotifyPassive})
	bare, _ := root.Send("lead", []string{"dev"}, "kind 없음", SendOptions{})
	newDir := filepath.Join(string(root), "agents", "dev", "inbox", "new")
	broken := "2026-12-03T00-00-00.000Z_pid1_deadbeef"
	if err := os.WriteFile(filepath.Join(newDir, broken+".md"), []byte("not a message"), 0o600); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]Head{status.ID: {Kind: "status"}, passive.ID: {Kind: "status", Notify: NotifyPassive},
		bare.ID: {}, broken: {}, "missing": {}} {
		if got := root.Head("dev", id); got != want {
			t.Errorf("Head(%s) = %+v, want %+v", id, got, want)
		}
	}
}
