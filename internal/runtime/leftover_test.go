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
	// 시나리오: 빈 흔적은 정보로 알린다
	if got, ok := leftover(); !ok || !strings.HasPrefix(got, "healthy|") || !strings.Contains(got, "`rm -r .agent-mail/orai/agents/old") {
		t.Fatalf("an empty leftover mailbox: %q", got)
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

	note := filepath.Join(dir, ".agents", "roles", "README.md")
	_ = os.WriteFile(note, []byte("notes\n"), 0o644)
	_ = os.WriteFile(filepath.Join(filepath.Dir(unread), ".DS_Store"), []byte("x"), 0o600)

	got, ok := leftover()
	if strings.Contains(got, "README.md") {
		t.Fatalf("a project note was taken for a leftover guide: %q", got)
	}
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

	dotted := writeProject(t, t.TempDir(), strings.Replace(twoRoles, `guide = "docs/dev.md"`, `guide = "./.agents/roles/dev.md"`, 1))
	_ = mail.Init(mail.Root(dotted.MailRoot()), dotted.Config.Handles())
	_ = os.MkdirAll(filepath.Join(dotted.Root, ".agents", "roles"), 0o755)
	_ = os.WriteFile(filepath.Join(dotted.Root, ".agents", "roles", "dev.md"), []byte("# dev\n"), 0o644)
	for _, c := range Diagnose(dotted) {
		if c.Component == "roles.leftover" {
			t.Fatalf("a guide written as ./path was taken for a leftover: %+v", c)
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
