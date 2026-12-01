package codegraph_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/project"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// graph gives dir a stand-in graph whose database remembers where it was made, with
// the files a live CodeGraph server keeps beside it.
func graph(t *testing.T, dir string) {
	t.Helper()
	os.MkdirAll(filepath.Join(dir, ".codegraph"), 0o755)
	os.WriteFile(filepath.Join(dir, ".codegraph", "codegraph.db"), []byte(dir), 0o644)
	os.WriteFile(filepath.Join(dir, ".codegraph", "codegraph.db-wal"), []byte(dir), 0o644)
	for _, name := range runtimeFiles {
		os.WriteFile(filepath.Join(dir, ".codegraph", name), []byte("live"), 0o600)
	}
}

// runtimeFiles belong to the server that writes a graph; a copy must not carry them.
var runtimeFiles = []string{"writer.pid", "daemon.pid", "daemon.log", "codegraph.db-shm"}

// 시나리오: 하위 worktree의 색인 (가장 적게 다른 색인을 복사한다)
// 시나리오: 복사본은 원본 서버의 잠금 파일을 싣지 않는다
func TestInitCopiesTheGraphThatDiffersLeast(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	gitIn(t, root, "init", "-q", "-b", "trunk")
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte("/.codegraph/\n/.worktrees/\n/.orai/\n"), 0o644)
	os.WriteFile(filepath.Join(root, project.ConfigName), []byte(codegraphTOML), 0o644)
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-qm", "init")
	staff := filepath.Join(root, ".worktrees", "staff")
	gitIn(t, root, "worktree", "add", "-q", "-b", "staff", staff)
	for i := range 5 {
		os.WriteFile(filepath.Join(staff, "f"+string(rune('a'+i))+".go"), []byte("package x\n"), 0o644)
	}
	gitIn(t, staff, "add", "-A")
	gitIn(t, staff, "commit", "-qm", "work")
	graph(t, root)
	graph(t, staff)
	sub := filepath.Join(root, ".claude", "worktrees", "sub")
	gitIn(t, root, "worktree", "add", "-q", "-b", "sub", sub, "staff")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := codegraph.SeedSource(p, sub); got != staff {
		t.Fatalf("source %q, want the staff worktree (same commit)", got)
	}
	// From trunk, the main checkout is as close and wins the tie.
	other := filepath.Join(root, ".claude", "worktrees", "other")
	gitIn(t, root, "worktree", "add", "-q", "-b", "other", other, "trunk")
	if got := codegraph.SeedSource(p, other); got != root {
		t.Fatalf("source %q, want the main checkout", got)
	}

	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	fakeBinary(t, bin, "codegraph", `echo "$@" >> `+log+`
case "$1" in
  status) echo '{"initialized": true}';;
  init) mkdir -p "$2/.codegraph"; echo fresh > "$2/.codegraph/codegraph.db";;
esac
`)
	t.Setenv("PATH", pathWith(bin))
	t.Chdir(sub)
	var out bytes.Buffer
	if err := codegraph.Lifecycle(p, "init", &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	origin, _ := os.ReadFile(filepath.Join(sub, ".codegraph", "codegraph.db"))
	calls, _ := os.ReadFile(log)
	if string(origin) != staff || !strings.Contains(string(calls), "sync "+sub) || strings.Contains(string(calls), "init "+sub) {
		t.Fatalf("origin %q calls %q out %s", origin, calls, out.String())
	}
	if !strings.Contains(out.String(), "copied from "+staff) {
		t.Fatalf("output: %s", out.String())
	}
	// 시나리오: 하위 세션 worktree의 질의 안내 (the role's server answers for the
	// worktree only when a call names it as projectPath)
	if !strings.Contains(out.String(), "projectPath") || !strings.Contains(out.String(), sub) {
		t.Fatalf("no projectPath hint for the session's worktree: %s", out.String())
	}
	// Only the database and its write-ahead log travel. A copied writer.pid names the
	// source's live server, and CodeGraph then serves the copy read-only, without
	// keeping it in step with edits (issue 56).
	if wal, _ := os.ReadFile(filepath.Join(sub, ".codegraph", "codegraph.db-wal")); string(wal) != staff {
		t.Fatalf("write-ahead log %q, want the staff one", wal)
	}
	for _, name := range runtimeFiles {
		if _, err := os.Lstat(filepath.Join(sub, ".codegraph", name)); err == nil {
			t.Errorf("the copy carries the source server's %s", name)
		}
	}
}

// 시나리오: 복사한 색인이 열리지 않으면 새로 만든다
func TestInitBuildsFromScratchWhenTheCopyDoesNotOpen(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	gitIn(t, root, "init", "-q", "-b", "trunk")
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte("/.codegraph/\n/.worktrees/\n"), 0o644)
	os.WriteFile(filepath.Join(root, project.ConfigName), []byte(codegraphTOML), 0o644)
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-qm", "init")
	graph(t, root)
	sub := filepath.Join(root, ".worktrees", "sub")
	gitIn(t, root, "worktree", "add", "-q", "-b", "sub", sub)
	p, _ := project.Load(root)
	bin := t.TempDir()
	fakeBinary(t, bin, "codegraph", `case "$1" in
  status) echo '{"initialized": false}';;
  init) mkdir -p "$2/.codegraph"; echo fresh > "$2/.codegraph/codegraph.db";;
esac
`)
	t.Setenv("PATH", pathWith(bin))
	t.Chdir(sub)
	var out bytes.Buffer
	if err := codegraph.Lifecycle(p, "init", &out); err != nil {
		t.Fatal(err)
	}
	if origin, _ := os.ReadFile(filepath.Join(sub, ".codegraph", "codegraph.db")); string(origin) != "fresh\n" {
		t.Fatalf("origin %q\n%s", origin, out.String())
	}
}

// A project may commit .codegraph/.gitignore; that folder alone is not a graph, and a
// copy keeps the committed file.
func TestACommittedGitignoreIsNotAGraph(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".codegraph"), 0o755)
	os.WriteFile(filepath.Join(dir, ".codegraph", ".gitignore"), []byte("*\n"), 0o644)
	if codegraph.Indexed(dir) {
		t.Fatal("a folder holding only .gitignore counts as a graph")
	}
}
