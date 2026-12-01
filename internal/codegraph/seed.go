package codegraph

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/project"
)

// gitLines runs git read-only in dir and returns its non-empty output lines.
var gitLines = func(dir string, args ...string) ([]string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// worktrees lists the checkouts git knows for the project's repository, the main one
// first. Outside Git it is empty.
func worktrees(p *project.Project) []string {
	lines, err := gitLines(p.Root, "worktree", "list", "--porcelain")
	if err != nil {
		return nil
	}
	var dirs []string
	for _, line := range lines {
		if path, ok := strings.CutPrefix(line, "worktree "); ok {
			if resolved, err := filepath.EvalSymlinks(path); err == nil {
				path = resolved
			}
			dirs = append(dirs, path)
		}
	}
	return dirs
}

// SeedSource picks the graph to copy into target: among the repository's worktrees
// that have their own graph, the one whose files differ least from target (files that
// differ between its HEAD and target's HEAD, plus its own uncommitted files). A tie
// goes to the main checkout, which git lists first. It never climbs parent folders.
// The choice only changes how much the following sync re-reads: sync compares file
// contents, so any source ends in the same graph.
func SeedSource(p *project.Project, target string) string {
	head, err := gitLines(target, "rev-parse", "HEAD")
	if err != nil || len(head) == 0 {
		return ""
	}
	best, bestScore := "", -1
	for _, dir := range worktrees(p) {
		if dir == target || !Indexed(dir) {
			continue
		}
		theirs, err := gitLines(dir, "rev-parse", "HEAD")
		if err != nil || len(theirs) == 0 {
			continue
		}
		differ, err := gitLines(target, "diff", "--name-only", theirs[0], head[0])
		if err != nil {
			continue
		}
		dirty, err := gitLines(dir, "status", "--porcelain")
		if err != nil {
			continue
		}
		if score := len(differ) + len(dirty); bestScore < 0 || score < bestScore {
			best, bestScore = dir, score
		}
	}
	return best
}

// graphFiles are the files a copy carries: the database and its write-ahead log. The
// rest of .codegraph belongs to the server writing the source graph (writer.pid,
// daemon.pid, its socket and log) or is rebuilt from the log (the -shm index). A
// copied writer.pid names the source's live server, and CodeGraph then serves the copy
// read-only without keeping it in step with edits (issue 56).
var graphFiles = []string{"codegraph.db", "codegraph.db-wal"}

// copyGraph copies graphFiles from src into dst, keeping their modes. A file dst
// already has is kept; the copied ones are returned so a failed copy can be taken back
// without touching the rest (a committed .gitignore).
func copyGraph(src, dst string) (copied []string, err error) {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	for _, name := range graphFiles {
		from, target := filepath.Join(src, name), filepath.Join(dst, name)
		info, err := os.Lstat(from)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return copied, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		if _, err := os.Lstat(target); err == nil {
			continue
		}
		in, err := os.Open(from)
		if err != nil {
			return copied, err
		}
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
		if err != nil {
			in.Close()
			return copied, err
		}
		copied = append(copied, target)
		_, err = io.Copy(out, in)
		in.Close()
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return copied, err
		}
	}
	return copied, nil
}

// build gives dir a graph: a copy of the closest graph brought up to date with sync,
// or a fresh init when there is none or the copy does not open (it may have been
// copied mid-write). It returns how the graph was made.
func build(p *project.Project, binary, dir string, out io.Writer) (string, error) {
	if source := SeedSource(p, dir); source != "" {
		copied, err := copyGraph(filepath.Join(source, ".codegraph"), filepath.Join(dir, ".codegraph"))
		if err == nil {
			err = runStreaming(out, []string{binary, "sync", dir}, dir)
		}
		if err == nil {
			if status, statusErr := runJSON([]string{binary, "status", "--json", dir}, dir); statusErr == nil {
				if m, ok := status.(map[string]any); ok && truthy(m["initialized"]) {
					return "copied from " + source + " and synced", nil
				}
			}
			err = fmt.Errorf("the copied graph does not open")
		}
		fmt.Fprintf(out, "%s: copying the graph from %s did not work (%v); building it from scratch\n", dir, source, err)
		for _, path := range copied {
			_ = os.Remove(path)
		}
	}
	if err := runStreaming(out, []string{binary, "init", dir}, dir); err != nil {
		return "", err
	}
	return "built", nil
}

// currentWorktree is the worktree of the current folder when it belongs to the
// project's repository but is not one of Folders (a worktree a session made for
// itself). A variable for tests.
var currentWorktree = func(p *project.Project) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	top := project.WorktreeRoot(cwd)
	if top == "" {
		return ""
	}
	for _, dir := range worktrees(p) {
		if dir == top {
			return top
		}
	}
	return ""
}
