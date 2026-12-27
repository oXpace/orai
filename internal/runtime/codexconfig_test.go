package runtime

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
)

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// A Codex role in its own worktree: the hook goes to the main checkout's file (Codex
// reads a linked worktree's hooks there), effort and servers to the worktree's; both
// stay out of git; a committed file is never written.
func TestWriteCodexConfigSplitsHookAndRoleSettings(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	f := newFixture(t)
	gitRun(t, f.p.Root, "init", "-q", "-b", "trunk")
	gitRun(t, f.p.Root, "add", "-A")
	gitRun(t, f.p.Root, "commit", "-qm", "init")
	worktree := filepath.Join(f.p.Root, ".worktrees", "lead")
	gitRun(t, f.p.Root, "worktree", "add", "-q", worktree)
	role := f.p.Config.Roles["lead"]
	saved := MCPServers
	t.Cleanup(func() { MCPServers = saved })
	MCPServers = func(_ *project.Project, _ config.Role) map[string]map[string]any {
		return map[string]map[string]any{"codegraph": {"command": "codegraph"}}
	}

	if _, err := WriteCodexConfig(f.p, role, worktree); err != nil {
		t.Fatal(err)
	}
	rootFile, _ := os.ReadFile(filepath.Join(f.p.Root, ".codex", "config.toml"))
	ownFile, _ := os.ReadFile(filepath.Join(worktree, ".codex", "config.toml"))
	if !strings.Contains(string(rootFile), "exec orai _capture") || strings.Contains(string(rootFile), "model_reasoning_effort") ||
		strings.Contains(string(rootFile), "codegraph") {
		t.Fatalf("main checkout file:\n%s", rootFile)
	}
	if strings.Contains(string(ownFile), "hooks") || !strings.Contains(string(ownFile), `model_reasoning_effort = "medium"`) ||
		!strings.Contains(string(ownFile), "[mcp_servers.codegraph]") {
		t.Fatalf("worktree file:\n%s", ownFile)
	}
	for _, dir := range []string{f.p.Root, worktree} {
		out, _ := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
		if strings.Contains(string(out), ".codex") {
			t.Fatalf("%s: the Codex config shows in git status:\n%s", dir, out)
		}
	}

	// A committed file is not written.
	other := writeProject(t, t.TempDir(), twoRoles)
	gitRun(t, other.Root, "init", "-q", "-b", "trunk")
	os.MkdirAll(filepath.Join(other.Root, ".codex"), 0o755)
	os.WriteFile(filepath.Join(other.Root, ".codex", "config.toml"), []byte("approval_policy = \"never\"\n"), 0o644)
	gitRun(t, other.Root, "add", "-A")
	gitRun(t, other.Root, "commit", "-qm", "init")
	if _, err := WriteCodexConfig(other, other.Config.Roles["lead"], other.Root); err == nil || !strings.Contains(err.Error(), "committed") {
		t.Fatalf("a committed file: %v", err)
	}
	if data, _ := os.ReadFile(filepath.Join(other.Root, ".codex", "config.toml")); string(data) != "approval_policy = \"never\"\n" {
		t.Fatalf("the committed file changed: %s", data)
	}
}

// Roles that start together share the main checkout's file and the exclude file (#197).
func TestWriteCodexConfigFromManyRolesAtOnce(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	f := newFixture(t)
	gitRun(t, f.p.Root, "init", "-q", "-b", "trunk")
	target := filepath.Join(t.TempDir(), "config.toml")
	os.WriteFile(target, []byte("approval_policy = \"never\"\n"), 0o600)
	link := filepath.Join(f.p.Root, ".codex", "config.toml")
	os.MkdirAll(filepath.Dir(link), 0o755)
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		role := f.p.Config.Roles["lead"]
		role.Effort = []string{"low", "high"}[i%2]
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := WriteCodexConfig(f.p, role, f.p.Root); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	data, _ := os.ReadFile(link)
	text := string(data)
	if strings.Count(text, "exec orai _capture") != 1 || strings.Count(text, "model_reasoning_effort") != 1 || !strings.Contains(text, "approval_policy") {
		t.Fatalf("config:\n%s", text)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced")
	}
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode())
	}
	exclude, _ := os.ReadFile(filepath.Join(f.p.Root, ".git", "info", "exclude"))
	if strings.Count(string(exclude), "/.codex/config.toml\n") != 1 {
		t.Fatalf("exclude:\n%s", exclude)
	}
}

func TestForwardSignalsEndsWithTheRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	signals, ended, done := make(chan os.Signal), make(chan bool, 2), make(chan struct{})
	go func() { defer close(done); forwardSignals(ctx, signals, func() { ended <- true }) }()
	signals <- syscall.SIGINT
	signals <- syscall.SIGTERM
	<-ended
	if len(ended) != 0 {
		t.Fatal("SIGINT was forwarded")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the goroutine outlives the run")
	}
}
