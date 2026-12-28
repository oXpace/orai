package backup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Contract tests for add-guided-setup: the record of what setup changed and --restore.

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// change records a run that rewrote kept.md, made new.md and ran a command.
func change(t *testing.T, root string) string {
	t.Helper()
	kept, made := filepath.Join(root, "kept.md"), filepath.Join(root, "new.md")
	write(t, kept, "original\n")
	run := New(root, "test")
	saved, err := run.Save(kept)
	if err != nil {
		t.Fatal(err)
	}
	write(t, kept, "by setup\n")
	if err := run.Changed(kept, OpUpdate, saved, []byte("by setup\n")); err != nil {
		t.Fatal(err)
	}
	write(t, made, "made\n")
	if err := run.Created(made, []byte("made\n")); err != nil {
		t.Fatal(err)
	}
	if err := run.Ran("git init", "not undone"); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
	return run.Stamp
}

// Scenario: 파일을 고친 실행 / 바꾼 것이 없는 실행
func TestARunRecordsItsChangesAndAnEmptyRunLeavesNothing(t *testing.T) {
	root := t.TempDir()
	empty := New(root, "test")
	if err := empty.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Dir(root)); !os.IsNotExist(err) {
		t.Fatalf("an empty run made %s", Dir(root))
	}
	stamp := change(t, root)
	m, err := ReadManifest(filepath.Join(Dir(root), stamp))
	if err != nil || len(m.Entries) != 3 {
		t.Fatalf("manifest %+v %v", m, err)
	}
	first := m.Entries[0]
	if first.Path != "kept.md" || first.Op != OpUpdate || first.Backup != "kept.md" || first.SHA256 == "" {
		t.Fatalf("update entry %+v", first)
	}
	if read(t, filepath.Join(Dir(root), stamp, "kept.md")) != "original\n" {
		t.Fatal("original not kept")
	}
	// Two runs in the same second do not share a folder.
	if again := change(t, root); again == stamp {
		t.Fatalf("same folder %s", again)
	}
}

// Scenario: 백업으로 되돌린다 (and the restore is itself restorable)
func TestRestoreUndoesARunAndCanBeUndone(t *testing.T) {
	root := t.TempDir()
	stamp := change(t, root)
	steps, dryStamp, err := Restore(root, stamp, "test", true)
	if err != nil || dryStamp != "" || read(t, filepath.Join(root, "kept.md")) != "by setup\n" {
		t.Fatalf("dry run changed things: %v %q", err, dryStamp)
	}
	if len(steps) != 3 || !steps[1].Done || !steps[2].Done || steps[0].Done {
		t.Fatalf("dry steps %+v", steps)
	}
	steps, next, err := Restore(root, stamp, "test", false)
	if err != nil || next == "" || Skipped(steps) {
		t.Fatalf("restore: %+v %q %v", steps, next, err)
	}
	if read(t, filepath.Join(root, "kept.md")) != "original\n" {
		t.Fatal("kept.md not restored")
	}
	if _, err := os.Stat(filepath.Join(root, "new.md")); !os.IsNotExist(err) {
		t.Fatal("new.md not removed")
	}
	m, _ := ReadManifest(filepath.Join(Dir(root), next))
	if m.RestoreOf != stamp {
		t.Fatalf("restore run %+v", m)
	}
	if _, _, err := Restore(root, next, "test", false); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(root, "kept.md")) != "by setup\n" || read(t, filepath.Join(root, "new.md")) != "made\n" {
		t.Fatal("restoring the restore did not bring setup's state back")
	}
}

// Scenario: 그 뒤에 고친 파일
func TestRestoreSkipsWhatChangedSinceSetup(t *testing.T) {
	root := t.TempDir()
	stamp := change(t, root)
	write(t, filepath.Join(root, "kept.md"), "edited by hand\n")
	steps, _, err := Restore(root, stamp, "test", false)
	if err != nil || !Skipped(steps) {
		t.Fatalf("%+v %v", steps, err)
	}
	if read(t, filepath.Join(root, "kept.md")) != "edited by hand\n" {
		t.Fatal("a hand edit was overwritten")
	}
}

// Scenario: 외부 지침 정리를 되돌린다 — a link outside the project moves as a link.
func TestAMovedLinkComesBackPointingWhereItDid(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	target := filepath.Join(home, ".agents", "skills", "openspec")
	write(t, filepath.Join(target, "SKILL.md"), "skill\n")
	link := filepath.Join(home, ".claude", "skills", "openspec")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	run := New(root, "test")
	if err := run.Move(link); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal("link still in place")
	}
	if read(t, filepath.Join(target, "SKILL.md")) != "skill\n" {
		t.Fatal("the folder the link pointed to was touched")
	}
	if e := run.Manifest.Entries[0]; e.Path != link || e.Link != target {
		t.Fatalf("entry %+v", e)
	}
	if _, next, err := Restore(root, run.Stamp, "test", false); err != nil || next == "" {
		t.Fatalf("restore %q %v", next, err)
	}
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Fatalf("link back as %q %v", got, err)
	}
}

// Scenario: 예전 백업이 섞여 있다 / 없는 시각
func TestListShowsOldBackupsAsNotRestorable(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(Dir(root), "20261101T101010", "AGENTS.md"), "old\n")
	stamp := change(t, root)
	runs, err := List(root)
	if err != nil || len(runs) != 2 || runs[0].Stamp != stamp || !runs[0].Restorable || runs[1].Restorable {
		t.Fatalf("runs %+v %v", runs, err)
	}
	var unknown *UnknownRun
	if _, _, err := Restore(root, "20000101T000000", "test", false); !errors.As(err, &unknown) {
		t.Fatalf("unknown stamp: %v", err)
	}
	if _, _, err := Restore(root, "20261101T101010", "test", false); err == nil {
		t.Fatal("restored a run without a record")
	}
}

// A restore that stops halfway keeps the record of what it had already undone, so that
// part can be brought back.
func TestARestoreThatFailsHalfwayCanBeUndone(t *testing.T) {
	root := t.TempDir()
	stamp := change(t, root)
	// The original of kept.md became a folder: it is undone after new.md, and fails.
	original := filepath.Join(Dir(root), stamp, "kept.md")
	if err := os.Remove(original); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(original, "x"), "")
	steps, next, err := Restore(root, stamp, "test", false)
	if err == nil || next == "" || len(steps) != 2 || !steps[1].Done {
		t.Fatalf("steps %+v kept %q err %v", steps, next, err)
	}
	if read(t, filepath.Join(root, "kept.md")) != "by setup\n" {
		t.Fatal("the file whose restore failed was changed")
	}
	if _, err := os.Stat(filepath.Join(root, "new.md")); !os.IsNotExist(err) {
		t.Fatal("new.md was not undone before the failure")
	}
	if _, _, err := Restore(root, next, "test", false); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(root, "new.md")) != "made\n" {
		t.Fatal("new.md did not come back")
	}
	// Now new.md is there again but edited, so nothing is undone before the failure.
	write(t, filepath.Join(root, "new.md"), "edited by hand\n")
	before, _ := List(root)
	if _, next, err := Restore(root, stamp, "test", false); err == nil || next != "" {
		t.Fatalf("kept %q err %v", next, err)
	}
	if after, _ := List(root); len(after) != len(before) {
		t.Fatalf("a restore that undid nothing left a backup: %+v", after)
	}
}

// Scenario: 그 뒤에 고친 파일 (만든 파일, 옮긴 파일의 자리, 지워진 백업)
func TestRestoreLeavesWhatItCannotUndoSafely(t *testing.T) {
	root := t.TempDir()
	moved, made, gone := filepath.Join(root, "moved.md"), filepath.Join(root, "made.md"), filepath.Join(root, "gone.md")
	write(t, moved, "mine\n")
	write(t, gone, "mine\n")
	run := New(root, "test")
	for _, path := range []string{moved, gone} {
		if err := run.Move(path); err != nil {
			t.Fatal(err)
		}
	}
	write(t, made, "made\n")
	if err := run.Created(made, []byte("made\n")); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
	write(t, made, "edited by hand\n")
	write(t, moved, "a new one\n")
	if err := os.Remove(filepath.Join(run.Folder, "gone.md")); err != nil {
		t.Fatal(err)
	}
	steps, next, err := Restore(root, run.Stamp, "test", false)
	if err != nil || next != "" || !Skipped(steps) {
		t.Fatalf("%+v %q %v", steps, next, err)
	}
	for i, want := range []string{"changed since setup left it", "the moved item is no longer in the backup", "something else is in its place"} {
		if steps[i].Done || steps[i].Reason != want {
			t.Errorf("step %d: %+v, want %q", i, steps[i], want)
		}
	}
	if read(t, made) != "edited by hand\n" || read(t, moved) != "a new one\n" {
		t.Fatal("a skipped file was changed")
	}
	if runs, _ := List(root); len(runs) != 1 {
		t.Fatalf("a restore that changed nothing left a backup: %+v", runs)
	}
}

func TestUndoPutsBackAStepThatFailedHalfway(t *testing.T) {
	root := t.TempDir()
	before, script, moved := filepath.Join(root, "before.md"), filepath.Join(root, "run.sh"), filepath.Join(root, "moved.md")
	write(t, script, "original\n")
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, moved, "mine\n")
	run := New(root, "test")
	write(t, before, "earlier step\n")
	if err := run.Created(before, []byte("earlier step\n")); err != nil {
		t.Fatal(err)
	}
	mark := run.Mark()
	saved, err := run.Save(script)
	if err != nil {
		t.Fatal(err)
	}
	write(t, script, "half done\n")
	if err := run.Changed(script, OpEdit, saved, []byte("half done\n")); err != nil {
		t.Fatal(err)
	}
	if err := run.Move(moved); err != nil {
		t.Fatal(err)
	}
	if err := run.Undo(mark); err != nil {
		t.Fatal(err)
	}
	if read(t, script) != "original\n" || read(t, moved) != "mine\n" || read(t, before) != "earlier step\n" || run.Mark() != mark {
		t.Fatalf("undo left %+v", run.Manifest.Entries)
	}
	if info, err := os.Stat(script); err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode %v %v", info.Mode(), err)
	}
}

func TestRestoreRemovesOnlyACleanWorktree(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := gitOut(root, append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "first")
	run := New(root, "test")
	for _, name := range []string{"clean", "dirty"} {
		path := filepath.Join(root, ".worktrees", name)
		git("worktree", "add", "-q", "-b", name, path)
		if err := run.Worktree(path, name); err != nil {
			t.Fatal(err)
		}
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(root, ".worktrees", "dirty", "work.md")
	write(t, work, "not committed\n")
	steps, _, err := Restore(root, run.Stamp, "test", false)
	if err != nil || len(steps) != 2 || steps[0].Done || !steps[1].Done {
		t.Fatalf("%+v %v", steps, err)
	}
	if read(t, work) != "not committed\n" {
		t.Fatal("work was lost")
	}
	if _, err := os.Stat(filepath.Join(root, ".worktrees", "clean")); !os.IsNotExist(err) {
		t.Fatal("the clean worktree is still there")
	}
	git("rev-parse", "--verify", "-q", "refs/heads/clean") // the branch stays
}
