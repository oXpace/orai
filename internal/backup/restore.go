package backup

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// UnknownRun is a stamp with no backup folder.
type UnknownRun struct{ Stamp string }

func (e *UnknownRun) Error() string {
	return fmt.Sprintf("no backup %s; `orai setup --backups` lists them", e.Stamp)
}

// Step is what restoring one entry did or would do.
type Step struct {
	Entry  Entry
	Done   bool   // undone (or would be, in a dry run)
	Reason string // why it was skipped or left, when not Done
}

// Restore undoes the run stamp of root in reverse order. The state it replaces is first
// kept as a new run (restore_of: stamp), so a restore can itself be restored. An entry
// whose item changed since setup left it, or whose place is taken, is skipped; a command
// is never undone. dry reports the plan and changes nothing. The new run's stamp is ""
// when nothing changed; with an error it holds what was undone before the failure.
func Restore(root, stamp, version string, dry bool) (steps []Step, kept string, err error) {
	folder := filepath.Join(Dir(root), stamp)
	if info, err := os.Stat(folder); stamp == "" || filepath.Base(stamp) != stamp || err != nil || !info.IsDir() {
		return nil, "", &UnknownRun{stamp}
	}
	m, err := ReadManifest(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", fmt.Errorf("backup %s was made before Orai 0.10 and has no record of what changed; copy files back by hand from %s", stamp, folder)
	}
	if err != nil {
		return nil, "", err
	}
	next := New(root, version)
	next.Manifest.RestoreOf = stamp
	defer func() {
		if err != nil && next.Close() == nil && len(next.Manifest.Entries) > 0 {
			kept = next.Stamp
		}
	}()
	for i := len(m.Entries) - 1; i >= 0; i-- {
		e := m.Entries[i]
		step := Step{Entry: e}
		path := next.Abs(e.Path)
		if e.Op == OpWorktree {
			step.Done, step.Reason = removeWorktree(root, path, dry)
			if step.Done && !dry {
				if err := next.Ran("git worktree remove "+e.Path, "the branch is kept; `git worktree add` brings it back"); err != nil {
					return steps, "", err
				}
			}
			steps = append(steps, step)
			continue
		}
		current, err := Tree(path)
		if err != nil {
			return steps, "", err
		}
		switch e.Op {
		case OpRun:
			step.Reason = "a command is not undone"
		case OpCreate, OpReturned:
			switch {
			case current == "":
				step.Reason = "already gone"
			case current != e.SHA256:
				step.Reason = "changed since setup left it"
			case dry:
				step.Done = true
			default:
				if err := next.Move(path); err != nil {
					return steps, "", err
				}
				step.Done = true
			}
		case OpUpdate, OpEdit:
			original := filepath.Join(folder, filepath.FromSlash(e.Backup))
			_, missing := os.Lstat(original)
			switch {
			case e.Backup == "" || missing != nil:
				step.Reason = "no original was kept"
			case current != e.SHA256:
				step.Reason = "changed since setup left it"
			case dry:
				step.Done = true
			default:
				if err := putBack(next, path, original); err != nil {
					return steps, "", err
				}
				step.Done = true
			}
		case OpMove:
			original := filepath.Join(folder, filepath.FromSlash(e.Backup))
			_, missing := os.Lstat(original)
			switch {
			case missing != nil:
				step.Reason = "the moved item is no longer in the backup"
			case current != "":
				step.Reason = "something else is in its place"
			case dry:
				step.Done = true
			default:
				// Copied back, not moved: the earlier run keeps its record whole.
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					return steps, "", err
				}
				if err := copyItem(original, path); err != nil {
					os.RemoveAll(path) // nothing was here before
					return steps, "", err
				}
				sum, err := Tree(path)
				if err != nil {
					return steps, "", err
				}
				if _, err := next.folder(); err != nil {
					return steps, "", err
				}
				next.add(Entry{Path: e.Path, Op: OpReturned, SHA256: sum, Link: e.Link})
				step.Done = true
			}
		default:
			step.Reason = "unknown entry " + e.Op
		}
		steps = append(steps, step)
	}
	if dry {
		return steps, "", nil
	}
	if err := next.Close(); err != nil {
		return steps, "", err
	}
	return steps, next.Stamp, nil
}

// putBack replaces path with the original kept at original, keeping the current file in
// next first.
func putBack(next *Run, path, original string) error {
	kept, err := next.Save(path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(original)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(original)
		if err != nil {
			return err
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := os.Symlink(link, path); err != nil {
			return err
		}
		return next.Changed(path, OpUpdate, kept, []byte(link))
	}
	data, err := os.ReadFile(original)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if current, err := os.Stat(path); err == nil {
		mode = current.Mode().Perm()
	}
	if err := writeFile(path, data, mode); err != nil {
		return err
	}
	return next.Changed(path, OpUpdate, kept, data)
}

// writeFile replaces path's content atomically, in its own folder.
func writeFile(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".orai-restore-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Print writes the steps of a restore, one line each.
func Print(out io.Writer, steps []Step, dry bool) {
	for _, s := range steps {
		what := s.Entry.Path
		if s.Entry.Op == OpRun {
			what = s.Entry.Command
		}
		switch {
		case s.Done && dry:
			fmt.Fprintf(out, "  · would undo %s %s\n", s.Entry.Op, what)
		case s.Done:
			fmt.Fprintf(out, "  ✓ undid %s %s\n", s.Entry.Op, what)
		case s.Entry.Op == OpRun:
			fmt.Fprintf(out, "  - left %s (%s)\n", what, s.Reason)
		default:
			fmt.Fprintf(out, "  ! skipped %s: %s\n", what, s.Reason)
		}
	}
}

// Skipped reports whether any entry other than a command was left undone.
func Skipped(steps []Step) bool {
	for _, s := range steps {
		if !s.Done && s.Entry.Op != OpRun && s.Reason != "already gone" {
			return true
		}
	}
	return false
}

// gitOut runs git in dir; tests may not replace it (worktrees are real in tests).
func gitOut(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// removeWorktree undoes a worktree setup added: only when it is there and has nothing
// uncommitted or untracked, so a restore never discards work.
func removeWorktree(root, path string, dry bool) (bool, string) {
	if _, err := os.Stat(path); err != nil {
		return false, "already gone"
	}
	status, err := gitOut(path, "status", "--porcelain")
	if err != nil {
		return false, "not a git worktree any more"
	}
	if status != "" {
		return false, "it has uncommitted or untracked files"
	}
	if dry {
		return true, ""
	}
	if out, err := gitOut(root, "worktree", "remove", path); err != nil {
		return false, "git worktree remove failed: " + out
	}
	return true, ""
}
