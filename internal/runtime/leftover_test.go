package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

// 시나리오: 선언에서 빠진 역할의 흔적 / 흔적이 없다
func TestDiagnoseNamesWhatAnUndeclaredRoleLeftWithoutRemovingIt(t *testing.T) {
	clearOraiEnv(t)
	dir := t.TempDir()
	p := writeProject(t, dir, twoRoles)
	leftover := func() (string, bool) {
		for _, c := range Diagnose(p) {
			if c.Component == "roles.leftover" {
				return c.Status + "|" + c.Reason + "|" + c.NextAction, true
			}
		}
		return "", false
	}
	root := mail.Root(p.MailRoot())
	if err := mail.Init(root, append(p.Config.Handles(), "old")); err != nil {
		t.Fatal(err)
	}
	if _, ok := leftover(); !ok {
		// an empty mailbox of an undeclared role is still reported
		t.Fatal("no leftover check for the old mailbox")
	}
	unread := root.Path("agents", "old", "inbox", "new", "m1.md")
	if err := os.WriteFile(unread, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := state.WriteJSON(p.RoleFiles("old").State(), map[string]any{"provider": "codex"}); err != nil {
		t.Fatal(err)
	}
	guide := filepath.Join(dir, ".agents", "roles", "old.md")
	_ = os.MkdirAll(filepath.Dir(guide), 0o755)
	_ = os.WriteFile(guide, []byte("# old\n"), 0o644)

	got, ok := leftover()
	if !ok || !strings.HasPrefix(got, "degraded|") || !strings.Contains(got, "old") ||
		!strings.Contains(got, "1 unread") || !strings.Contains(got, ".agents/roles/old.md") ||
		!strings.Contains(got, "inbox/new") {
		t.Fatalf("leftover = %q", got)
	}
	for _, path := range []string{unread, p.RoleFiles("old").State(), guide} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("doctor removed %s", path)
		}
	}

	fresh := writeProject(t, t.TempDir(), twoRoles)
	_ = mail.Init(mail.Root(fresh.MailRoot()), fresh.Config.Handles())
	for _, c := range Diagnose(fresh) {
		if c.Component == "roles.leftover" {
			t.Fatalf("leftover check without leftovers: %+v", c)
		}
	}
}
