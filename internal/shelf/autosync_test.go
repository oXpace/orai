package shelf

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/project"
)

// startAutoSync runs AutoSync on a built QMD shelf with a short debounce and counts
// the syncs it performs. It stops when the test ends.
func startAutoSync(t *testing.T, p *project.Project) *atomic.Int32 {
	t.Helper()
	return startAutoSyncSynced(t, p, time.Now())
}

// startAutoSyncSynced is startAutoSync with the last sync marked at synced.
func startAutoSyncSynced(t *testing.T, p *project.Project, synced time.Time) *atomic.Int32 {
	t.Helper()
	s := NewSettings(p)
	writeDoc(t, s.DB, "db")
	writeDoc(t, s.ConfigFile, "{}")
	writeDoc(t, s.SyncedFile(), "now")
	if err := os.Chtimes(s.SyncedFile(), synced, synced); err != nil {
		t.Fatal(err)
	}
	savedLook, savedRun, savedDebounce := lookPath, autoSyncRun, autoSyncDebounce
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	autoSyncDebounce = 50 * time.Millisecond
	var runs atomic.Int32
	autoSyncRun = func(s *Settings, _ io.Writer) error {
		runs.Add(1)
		return os.WriteFile(s.SyncedFile(), []byte("later"), 0o600)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { AutoSync(ctx, p, "test"); close(done) }()
	t.Cleanup(func() {
		cancel()
		<-done
		lookPath, autoSyncRun, autoSyncDebounce = savedLook, savedRun, savedDebounce
	})
	time.Sleep(200 * time.Millisecond)
	return &runs
}

func waitForRuns(runs *atomic.Int32, want int32) int32 {
	deadline := time.Now().Add(3 * time.Second)
	for runs.Load() < want && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	return runs.Load()
}

func openFiles(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Skip("cannot count open files here:", err)
	}
	return len(entries)
}

// 시나리오: 큰 묶음을 감시해도 파일 핸들이 늘지 않는다 (이슈 36, 43, 46)
func TestAutoSyncHoldsNoHandlePerFile(t *testing.T) {
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18560)
	for d := 0; d < 10; d++ {
		for f := 0; f < 50; f++ {
			writeDoc(t, filepath.Join(p.Root, "docs", fmt.Sprint("d", d), fmt.Sprint("f", f, ".md")), "# doc")
		}
	}
	before := openFiles(t)
	runs := startAutoSync(t, p)
	// Build tools delete and recreate output folders over and over.
	for i := 0; i < 20; i++ {
		out := filepath.Join(p.Root, "docs", "out")
		writeDoc(t, filepath.Join(out, "x.bin"), "x")
		if err := os.RemoveAll(out); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(200 * time.Millisecond)
	if during := openFiles(t); during-before > 10 {
		t.Fatalf("open files went from %d to %d while watching 500 documents", before, during)
	}
	if runs.Load() != 0 {
		t.Fatalf("files outside the pattern triggered %d sync(s)", runs.Load())
	}
}

// 시나리오: 세션이 꺼진 동안 문서가 바뀌었다 (이슈 12)
func TestAutoSyncCatchesUpAtStart(t *testing.T) {
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18562)
	writeDoc(t, filepath.Join(p.Root, "docs", "changed.md"), "# changed while no session ran")
	runs := startAutoSyncSynced(t, p, time.Now().Add(-time.Hour))
	if got := waitForRuns(runs, 1); got != 1 {
		t.Fatalf("runs = %d, want one sync at start for a document newer than the last sync", got)
	}
	time.Sleep(200 * time.Millisecond)
	if got := runs.Load(); got != 1 {
		t.Fatalf("runs = %d after catching up with no further change, want 1", got)
	}
}

// 시나리오: 다른 역할의 sync가 이미 반영했다
func TestAutoSyncSkipsWhatAnotherSyncCovered(t *testing.T) {
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18563)
	writeDoc(t, filepath.Join(p.Root, "docs", "old.md"), "# old")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(p.Root, "docs", "old.md"), old, old); err != nil {
		t.Fatal(err)
	}
	runs := startAutoSync(t, p)
	time.Sleep(200 * time.Millisecond)
	if got := runs.Load(); got != 0 {
		t.Fatalf("runs = %d, want none when the last sync is newer than every document", got)
	}
}

// 시나리오: git이 무시하는 경로의 문서를 고쳤다 / 문서를 지웠다
func TestAutoSyncSkipsWhatGitIgnoresAndSeesRemovals(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18561)
	if out, err := exec.Command("git", "init", "-q", p.Root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeDoc(t, filepath.Join(p.Root, ".gitignore"), "docs/generated/\n")
	writeDoc(t, filepath.Join(p.Root, "docs", "kept.md"), "# kept")
	writeDoc(t, filepath.Join(p.Root, "docs", "generated", "old.md"), "# generated")
	runs := startAutoSync(t, p)

	writeDoc(t, filepath.Join(p.Root, "docs", "generated", "new.md"), "# generated")
	time.Sleep(300 * time.Millisecond)
	if runs.Load() != 0 {
		t.Fatalf("an ignored document triggered %d sync(s)", runs.Load())
	}
	if err := os.Remove(filepath.Join(p.Root, "docs", "kept.md")); err != nil {
		t.Fatal(err)
	}
	if got := waitForRuns(runs, 1); got != 1 {
		t.Fatalf("runs = %d, want one sync after a document was removed", got)
	}
}

// A git failure in a collection git listed before must not read as a change.
func TestDocumentStampsSkipsALookWhenGitFailsAfterListing(t *testing.T) {
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18562)
	writeDoc(t, filepath.Join(p.Root, "docs", "a.md"), "# a")
	saved := gitListFiles
	t.Cleanup(func() { gitListFiles = saved })
	s := NewSettings(p)
	usedGit := map[string]bool{}
	gitListFiles = func(string) ([]string, error) { return []string{"a.md"}, nil }
	if stamps, ok := s.documentStamps(usedGit); !ok || len(stamps) != 1 {
		t.Fatalf("listed = %v, %v", stamps, ok)
	}
	gitListFiles = func(string) ([]string, error) { return nil, fmt.Errorf("git broke") }
	if _, ok := s.documentStamps(usedGit); ok {
		t.Fatal("a failed git listing was treated as a fresh look")
	}
}
