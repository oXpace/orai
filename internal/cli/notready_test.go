package cli

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

// Issue #182: a send to a role that runs without a notification path succeeds and says so.
func TestSendSaysTheRecipientIsNotNotified(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	if r := run("", "send", "dev", "x"); r.code != 0 || strings.Contains(r.out, "gets no notification") {
		t.Fatalf("a stopped role: %+v", r)
	}
	files := p.RoleFiles("dev")
	lock, err := state.RoleLock(files)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := state.WriteJSON(files.State(), map[string]any{"status": "running", "nonce": "n1", "cwd": p.Root, "captured_at": nil}); err != nil {
		t.Fatal(err)
	}
	if r := run("", "send", "dev", "x"); r.code != 0 || strings.Contains(r.out, "gets no notification") {
		t.Fatalf("a role that has just started: %+v", r)
	}
	started := time.Now().Add(-2 * time.Minute)
	if err := os.Chtimes(files.State(), started, started); err != nil {
		t.Fatal(err)
	}
	for _, argv := range [][]string{{"send", "dev", "x"}, {"todo", "dev", "--name", "a", "조건"}} {
		if r := run("", argv...); r.code != 0 || !strings.Contains(r.out, "note: dev is running but gets no notification (hook이 아직 돌지 않음)") {
			t.Fatalf("%v: %+v", argv, r)
		}
	}
	if r := run("", "send", "dev", "x", "--json"); r.code != 0 || strings.Contains(r.out, "note:") {
		t.Fatalf("--json: %+v", r)
	}
}

// Issue #188: the marker `inbox --settle --superseded-by` writes, read by `todo list`.
func TestTodoListShowsTheSuccessor(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "lead")
	for _, name := range []string{"old", "new", "local"} {
		if r := run("", "todo", "dev", "--name", name, "조건"); r.code != 0 {
			t.Fatalf("todo: %+v", r)
		}
	}
	_, sent, err := mail.Root(p.MailRoot()).Mailbox("lead")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, m := range sent {
		ids[strings.TrimPrefix(m.Header.Thread, "todo/")] = m.Header.ID
	}
	if r := run("", "inbox", "--settle", ids["old"], "--superseded-by", ids["new"], "--reason", "범위 변경"); r.code != 0 {
		t.Fatalf("supersede: %+v", r)
	}
	if r := run("", "inbox", "--close", "--sent", ids["local"]); r.code != 0 {
		t.Fatalf("close: %+v", r)
	}
	if r := run("", "todo", "list"); strings.Contains(r.out, ids["old"]) || strings.Contains(r.out, ids["local"]) || !strings.Contains(r.out, ids["new"]) {
		t.Fatalf("list: %+v", r)
	}
	if r := run("", "todo", "list", "--all"); !strings.Contains(r.out, "대체됨 → "+ids["new"]) || !strings.Contains(r.out, "닫음") {
		t.Fatalf("list --all: %+v", r)
	}
	// The recipient learns of the replacement, not of this side's own mark.
	asRole(t, p, "dev")
	if r := run("", "todo", "list"); strings.Contains(r.out, ids["old"]+"  ") || !strings.Contains(r.out, ids["local"]) {
		t.Fatalf("recipient: %+v", r)
	}
}
