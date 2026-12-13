package scaffold_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/scaffold"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func gitEnv(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "t")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.com")
	}
}

// 시나리오: 역할 worktree를 만든다 / 첫 커밋 전 / 되돌리기
func TestSetupAddsTheRoleWorktreeAndSelectsItsEnvironment(t *testing.T) {
	gitEnv(t)
	root := resolvePath(t, t.TempDir())
	os.WriteFile(filepath.Join(root, "mise.toml"), []byte("[tools]\n"), 0o644)
	opts := scaffold.Options{Roles: []scaffold.RoleSpec{{Name: "lead", Provider: "codex"}, {Name: "dev", Provider: "claude"}}}
	actions, notes, err := scaffold.Plan(root, opts)
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, root, actions)
	if !strings.Contains(strings.Join(notes, "\n"), "first commit") {
		t.Fatalf("no first-commit note: %v", notes)
	}
	wt := filepath.Join(root, ".worktrees", "dev")
	if _, err := os.Stat(wt); err == nil {
		t.Fatal("a worktree before the first commit")
	}
	for _, name := range []string{"mise.dev.toml", "mise.lead.toml"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("%s was not created", name)
		}
	}

	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-qm", "setup")
	actions, _ = mustPlan(t, root, "", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	if branch := gitT(t, wt, "branch", "--show-current"); branch != "orai/dev" {
		t.Fatalf("worktree branch %q", branch)
	}
	data, err := os.ReadFile(filepath.Join(wt, ".miserc.local.toml"))
	if err != nil || !strings.Contains(string(data), `env = ["dev"]`) {
		t.Fatalf("miserc: %v %s", err, data)
	}
	if _, err := os.Stat(filepath.Join(root, ".miserc.local.toml")); err == nil {
		t.Fatal("the project folder's role got a selection file: it would apply to every shell there")
	}
	if ignore, _ := os.ReadFile(filepath.Join(root, ".gitignore")); !strings.Contains(string(ignore), "/.miserc.local.toml") {
		t.Fatalf(".gitignore:\n%s", ignore)
	}
	if actions, _ = mustPlan(t, root, "", scaffold.DefaultBranch); len(actions) != 0 {
		t.Fatalf("second run plans %v", actions[0].Description)
	}

	// Restoring that run takes the clean worktree away and keeps the branch.
	runs, _ := backup.List(root)
	if len(runs) == 0 {
		t.Fatal("no backup run")
	}
	steps, _, err := backup.Restore(root, runs[0].Stamp, "test", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(wt); err == nil {
		t.Fatalf("worktree still there after restore: %+v", steps)
	}
	gitT(t, root, "rev-parse", "--verify", "refs/heads/orai/dev")
}
