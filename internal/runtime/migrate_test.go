package runtime

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

const renamedRoles = `schema = 2
session = "orai"

[roles.lead]
provider = "codex"
worktree = "."

[roles.engineer]
provider = "claude"
worktree = "."
guide = ".agents/roles/engineer.md"
`

// retiredDev leaves behind what a role named dev had: an unread message, a saved
// conversation and a guide, while orai.toml now declares engineer instead.
func retiredDev(t *testing.T) (*project.Project, string) {
	t.Helper()
	clearOraiEnv(t)
	p := writeProject(t, t.TempDir(), renamedRoles)
	root := mail.Root(p.MailRoot())
	if err := mail.Init(root, []string{"lead", "dev"}); err != nil {
		t.Fatal(err)
	}
	sent, err := root.Send("lead", []string{"dev"}, "change: add-x task: 1.1", mail.SendOptions{Kind: "todo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.WriteJSON(p.RoleFiles("dev").State(), map[string]any{"provider": "claude", "session_id": "s-1"}); err != nil {
		t.Fatal(err)
	}
	guide := filepath.Join(p.Root, ".agents", "roles", "dev.md")
	os.MkdirAll(filepath.Dir(guide), 0o755)
	os.WriteFile(guide, []byte("# dev 역할\n"), 0o644)
	return p, sent.ID
}

// 시나리오: 받지 않은 메시지가 있는 역할의 이름 바꾸기
func TestRenameRoleCarriesMailStateAndGuide(t *testing.T) {
	p, id := retiredDev(t)
	var out bytes.Buffer
	if err := RenameRole(p, "dev", "engineer", true, &out); err != nil || !strings.Contains(out.String(), "would move") {
		t.Fatalf("dry run: %v %s", err, out.String())
	}
	if _, err := os.Stat(p.RoleFiles("dev").State()); err != nil {
		t.Fatal("the dry run moved something")
	}
	out.Reset()
	if err := RenameRole(p, "dev", "engineer", false, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	root := mail.Root(p.MailRoot())
	if pending, _ := root.Pending("engineer"); len(pending) != 1 || pending[0] != id {
		t.Fatalf("engineer's inbox: %v\n%s", pending, out.String())
	}
	if saved, _ := state.ReadJSON(p.RoleFiles("engineer").State()); saved["session_id"] != "s-1" {
		t.Fatalf("saved conversation: %v", saved)
	}
	if data, _ := os.ReadFile(filepath.Join(p.Root, ".agents", "roles", "engineer.md")); string(data) != "# dev 역할\n" {
		t.Fatalf("guide: %q", data)
	}
	if _, found := leftover(p); found {
		c, _ := leftover(p)
		t.Fatalf("leftovers remain: %+v", c)
	}
}

// 시나리오: 역할 지우기
func TestRemoveRoleArchivesWithoutDeleting(t *testing.T) {
	p, id := retiredDev(t)
	var out bytes.Buffer
	if err := RemoveRole(p, "dev", false, &out); err != nil {
		t.Fatal(err)
	}
	matches, _ := filepath.Glob(filepath.Join(p.StateDir(), "archive", "dev-*", "mailbox", "inbox", "new", id+".md"))
	if len(matches) != 1 {
		t.Fatalf("archived mailbox: %v\n%s", matches, out.String())
	}
	if _, found := leftover(p); found {
		t.Fatal("leftovers remain after archiving")
	}
}

func TestRoleMigrationRefusals(t *testing.T) {
	p, _ := retiredDev(t)
	var out bytes.Buffer
	var refused *MigrationError
	for _, tc := range []struct{ old, new, want string }{
		{"lead", "engineer", "still declared"},
		{"dev", "reviewer", "not declared"},
		{"user", "engineer", "user's mailbox"},
		{"ghost", "engineer", "left nothing"},
	} {
		if err := RenameRole(p, tc.old, tc.new, false, &out); !errors.As(err, &refused) || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s→%s: %v", tc.old, tc.new, err)
		}
	}
	lock, err := state.RoleLock(p.RoleFiles("engineer"))
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := RenameRole(p, "dev", "engineer", false, &out); !errors.As(err, &refused) || !strings.Contains(err.Error(), "running") {
		t.Fatalf("running: %v", err)
	}
}

// The notified ledger and the hook record follow a renamed role; the new name keeps its
// own, and doctor does not count them as traces of an undeclared role.
func TestRoleRecordsFollowARenameAndAreNotLeftovers(t *testing.T) {
	p, _ := retiredDev(t)
	dev, engineer := p.RoleFiles("dev"), p.RoleFiles("engineer")
	os.WriteFile(dev.Notified(), []byte(`{"id":"x"}`+"\n"), 0o600)
	if err := state.WriteJSON(dev.Reminded(), map[string]any{"x": 1.0}); err != nil {
		t.Fatal(err)
	}
	recordHookRun(dev, "claude", time.Now())
	recordHookRun(engineer, "claude", time.Now())
	recordHookRun(p.RoleFiles("lead"), "codex", time.Now())
	if c, _ := leftover(p); strings.Contains(c.Reason, "hook") || strings.Contains(c.Reason, "notified") || strings.Contains(c.Reason, "reminded") {
		t.Fatalf("records read as leftovers: %s", c.Reason)
	}
	var out bytes.Buffer
	if err := RenameRole(p, "dev", "engineer", false, &out); err != nil {
		t.Fatalf("rename: %v %s", err, out.String())
	}
	if _, err := os.Stat(engineer.Notified()); err != nil {
		t.Fatal("ledger not carried")
	}
	if value, _ := state.ReadJSON(engineer.Reminded()); value["x"] == nil {
		t.Fatal("reminded requests not carried")
	}
	if !strings.Contains(out.String(), "kept .orai/roles/dev.hook.json") {
		t.Fatalf("own hook record: %s", out.String())
	}
}
