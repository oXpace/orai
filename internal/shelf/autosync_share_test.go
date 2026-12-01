package shelf

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/project"
)

// autoSyncLab is a QMD project with a built index whose syncs are counted, not run.
func autoSyncLab(t *testing.T) (*project.Project, *atomic.Int32) {
	t.Helper()
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18561)
	s := NewSettings(p)
	writeDoc(t, s.DB, "db")
	writeDoc(t, s.ConfigFile, "{}")
	writeDoc(t, s.SyncedFile(), "now")
	savedLook, savedRun, savedDebounce, savedLooked := lookPath, autoSyncRun, autoSyncDebounce, autoSyncLooked
	t.Cleanup(func() {
		lookPath, autoSyncRun, autoSyncDebounce, autoSyncLooked = savedLook, savedRun, savedDebounce, savedLooked
	})
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	autoSyncDebounce = 50 * time.Millisecond
	runs := &atomic.Int32{}
	autoSyncRun = func(s *Settings, _ io.Writer) error {
		runs.Add(1)
		return os.WriteFile(s.SyncedFile(), []byte("later"), 0o600)
	}
	return p, runs
}

// startAutoSync runs AutoSync for role until the returned stop is called.
func runAutoSync(p *project.Project, role string) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { AutoSync(ctx, p, role); close(done) }()
	return func() { cancel(); <-done }
}

// 시나리오: 두 역할이 떠 있다
// 시나리오: 확인하던 역할이 끝났다
func TestOneRoleLooksOverTheDocumentsAndAnotherTakesOver(t *testing.T) {
	p, runs := autoSyncLab(t)
	var mu sync.Mutex
	looked := map[string]int{}
	autoSyncLooked = func(role string) { mu.Lock(); looked[role]++; mu.Unlock() }
	stopA := runAutoSync(p, "staff")
	time.Sleep(150 * time.Millisecond) // staff takes the look first
	stopB := runAutoSync(p, "pm")
	defer stopB()
	time.Sleep(300 * time.Millisecond)
	writeDoc(t, filepath.Join(p.Root, "docs", "a.md"), "# a")
	time.Sleep(400 * time.Millisecond)
	mu.Lock()
	if looked["staff"] == 0 || looked["pm"] != 0 || runs.Load() != 1 {
		mu.Unlock()
		t.Fatalf("looks %v, syncs %d", looked, runs.Load())
	}
	mu.Unlock()
	if holder := AutoSyncHolder(p); !strings.HasPrefix(holder, "staff") {
		t.Fatalf("holder %q", holder)
	}

	stopA()
	time.Sleep(300 * time.Millisecond)
	writeDoc(t, filepath.Join(p.Root, "docs", "b.md"), "# b")
	time.Sleep(400 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if looked["pm"] == 0 || runs.Load() != 2 {
		t.Fatalf("after staff ended: looks %v, syncs %d", looked, runs.Load())
	}
}

// 시나리오: 자동 sync를 껐다
// 시나리오: 세션 중에 껐다
func TestAutoSyncTurnsOffWithTheSetting(t *testing.T) {
	p, runs := autoSyncLab(t)
	stop := runAutoSync(p, "staff")
	defer stop()
	time.Sleep(150 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(p.Root, "orai.local.toml"), []byte("[integrations.shelf]\nautosync = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond) // the next look reads the setting
	writeDoc(t, filepath.Join(p.Root, "docs", "a.md"), "# a")
	time.Sleep(400 * time.Millisecond)
	if runs.Load() != 0 {
		t.Fatalf("%d sync(s) with autosync = false", runs.Load())
	}
	if AutoSyncHolder(p) != "" {
		t.Fatal("the look is still held while autosync is off")
	}
	// Back on: the change waiting since is synced.
	os.Remove(filepath.Join(p.Root, "orai.local.toml"))
	time.Sleep(500 * time.Millisecond)
	if runs.Load() != 1 {
		t.Fatalf("%d sync(s) after turning autosync back on", runs.Load())
	}
}

// 시나리오: 확인하는 역할
func TestDoctorShowsWhoLooksAndTheLastSync(t *testing.T) {
	p, _ := autoSyncLab(t)
	stop := runAutoSync(p, "staff")
	defer stop()
	time.Sleep(150 * time.Millisecond)
	c := autoSyncCheck(NewSettings(p))
	if c.Component != "shelf.autosync" || !strings.Contains(c.Reason, "staff") || !strings.Contains(c.Reason, "last sync") {
		t.Fatalf("%+v", c)
	}
}
