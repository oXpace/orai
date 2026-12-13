package runtime

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// guideRepo makes the fixture's project a repository whose trunk tracks origin/trunk,
// with docs/lead.md committed on both. The remote ref is set with update-ref, so nothing
// is fetched.
func guideRepo(t *testing.T, f fixture) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@example.com")
	root := f.p.Root
	os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	os.WriteFile(filepath.Join(root, "docs/lead.md"), []byte("v1\n"), 0o644)
	git(t, root, "init", "-q", "-b", "trunk")
	git(t, root, "add", "docs/lead.md")
	git(t, root, "commit", "-q", "-m", "guide")
	git(t, root, "remote", "add", "origin", filepath.Join(root, "no-such-remote"))
	git(t, root, "update-ref", "refs/remotes/origin/trunk", "HEAD")
	git(t, root, "branch", "-q", "--set-upstream-to=origin/trunk")
}

// pushUpstream moves origin/trunk to a commit that changes docs/lead.md, as a push from
// a worktree followed by a fetch would; the project folder stays on its old commit.
func pushUpstream(t *testing.T, f fixture, text string) {
	t.Helper()
	root := f.p.Root
	here := git(t, root, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(root, "docs/lead.md"), []byte(text), 0o644)
	git(t, root, "commit", "-q", "-am", "guide upstream")
	git(t, root, "update-ref", "refs/remotes/origin/trunk", "HEAD")
	git(t, root, "reset", "-q", "--hard", here)
}

func TestGuideDriftAgainstTheTrackingBranch(t *testing.T) {
	f := newFixture(t)
	role := f.p.Config.Roles["lead"]

	// No repository: unknown, never up to date, and no session line.
	if d := guideDrift(f.p.Root, role.Guide); d.Unknown == "" || d.Drifted() {
		t.Fatalf("no repo: %+v", d)
	}
	if c := guideCheck(f.p, role); c.Status != doctor.NotChecked || !strings.Contains(c.Reason, "was not compared") {
		t.Fatalf("no repo check: %+v", c)
	}
	if strings.Contains(RecoveryContext(f.p, role), "역할 지침 docs/lead.md:") {
		t.Fatal("no repo: no session line")
	}

	guideRepo(t, f)
	if d := guideDrift(f.p.Root, role.Guide); d.Unknown != "" || d.Drifted() || d.Upstream != "origin/trunk" {
		t.Fatalf("same: %+v", d)
	}
	if c := guideCheck(f.p, role); c.Status != doctor.Healthy || !strings.Contains(c.Reason, "as of the last fetch") {
		t.Fatalf("same check: %+v", c)
	}

	// Pushed from a worktree and fetched: behind, said in status, doctor and the session.
	pushUpstream(t, f, "v2\n")
	d := guideDrift(f.p.Root, role.Guide)
	if !d.Behind || d.Local {
		t.Fatalf("behind: %+v", d)
	}
	c := guideCheck(f.p, role)
	if c.Status != doctor.Degraded || !strings.Contains(c.Reason, "is behind origin/trunk") ||
		!strings.Contains(c.Reason, "as of the last fetch") || !strings.Contains(c.NextAction, "git pull") {
		t.Fatalf("behind check: %+v", c)
	}
	for name, text := range map[string]string{"recovery": RecoveryContext(f.p, role), "clear": ClearContext(f.p, role)} {
		if !strings.Contains(text, "역할 지침 docs/lead.md: origin/trunk보다 뒤처짐 (마지막 fetch 기준)") {
			t.Fatalf("%s context: %s", name, text)
		}
	}
	var out bytes.Buffer
	if err := StatusRole(f.p, "lead", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "지침    origin/trunk보다 뒤처짐 (마지막 fetch 기준) → orai doctor") {
		t.Fatalf("status:\n%s", out.String())
	}

	// Updating the project folder clears it.
	git(t, f.p.Root, "merge", "-q", "--ff-only", "origin/trunk")
	if d := guideDrift(f.p.Root, role.Guide); d.Drifted() {
		t.Fatalf("after pull: %+v", d)
	}
	out.Reset()
	StatusRole(f.p, "lead", &out)
	if strings.Contains(out.String(), "지침 ") {
		t.Fatalf("status after pull:\n%s", out.String())
	}

	// Edited here: local, not behind.
	os.WriteFile(filepath.Join(f.p.Root, "docs/lead.md"), []byte("v3\n"), 0o644)
	if d := guideDrift(f.p.Root, role.Guide); !d.Local || d.Behind {
		t.Fatalf("local: %+v", d)
	}
	if c := guideCheck(f.p, role); c.Status != doctor.Degraded || !strings.Contains(c.Reason, "docs/lead.md has uncommitted changes") ||
		strings.Contains(c.Reason, "is has") || !strings.Contains(c.NextAction, "git commit") {
		t.Fatalf("local check: %+v", c)
	}

	// Committed and not pushed: push.
	git(t, f.p.Root, "commit", "-q", "-am", "guide here")
	if c := guideCheck(f.p, role); c.Status != doctor.Degraded || !strings.Contains(c.Reason, "has commits not pushed to origin/trunk") ||
		!strings.Contains(c.NextAction, "git push") || strings.Contains(c.NextAction, "git commit") {
		t.Fatalf("unpushed check: %+v", c)
	}
	git(t, f.p.Root, "update-ref", "refs/remotes/origin/trunk", "HEAD")
}

// 시나리오: setup이 Orai 블록만 고쳤다 (#136)
func TestGuideWithOnlyTheSetupBlockChangedAsksForACommit(t *testing.T) {
	f := newFixture(t)
	role := f.p.Config.Roles["lead"]
	guideRepo(t, f)
	path := filepath.Join(f.p.Root, "docs/lead.md")
	os.WriteFile(path, []byte("v1\n\n<!-- orai:begin (managed) -->\nold block\n<!-- orai:end -->\n"), 0o644)
	git(t, f.p.Root, "commit", "-q", "-am", "block")
	git(t, f.p.Root, "update-ref", "refs/remotes/origin/trunk", "HEAD")
	os.WriteFile(path, []byte("v1\n\n<!-- orai:begin (managed) -->\nnew block from setup\n<!-- orai:end -->\n"), 0o644)

	c := guideCheck(f.p, role)
	if c.Status != doctor.Healthy || !strings.Contains(c.Reason, "updated its Orai block") || !strings.Contains(c.NextAction, "git commit docs/lead.md") ||
		strings.Contains(c.NextAction, "push") {
		t.Fatalf("setup block check: %+v", c)
	}
	if strings.Contains(RecoveryContext(f.p, role), "역할 지침 docs/lead.md:") {
		t.Fatal("the session is told about a block the project folder already has")
	}

	// An edit outside the block is the project's: degraded as before.
	os.WriteFile(path, []byte("v2\n\n<!-- orai:begin (managed) -->\nnew block from setup\n<!-- orai:end -->\n"), 0o644)
	if c := guideCheck(f.p, role); c.Status != doctor.Degraded {
		t.Fatalf("edit outside the block: %+v", c)
	}

	// Untracked guide: unknown.
	other := f.p.Config.Roles["dev"]
	os.WriteFile(filepath.Join(f.p.Root, "docs/dev.md"), []byte("dev\n"), 0o644)
	if d := guideDrift(f.p.Root, other.Guide); d.Unknown == "" {
		t.Fatalf("untracked: %+v", d)
	}
}
