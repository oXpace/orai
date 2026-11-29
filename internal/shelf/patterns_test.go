package shelf

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// 시나리오: 쉼표와 중괄호 패턴 (QMD 2.8.3 splitGlobMask와 fast-glob)
func TestMatchPatternReadsCommasAndBracesAsQMDDoes(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"*.md,*.txt", "a.txt", true}, {"*.md,*.txt", "a.md", true}, {"*.md,*.txt", "a.rst", false},
		{"**/*.{md,mdx}", "x/a.mdx", true}, {"**/*.{md,mdx}", "x/a.txt", false},
		{"{guides,adr}/**/*.md", "adr/1/a.md", true}, {"{guides,adr}/**/*.md", "other/a.md", false},
		{"{a,{b,c}}/*.md", "c/x.md", true},
		{"[ab].md,{x,y}.md", "y.md", true}, {"[a,b].md", "a.md", true}, {"[a,b].md", "b].md", false},
		{"{a}.md", "{a}.md", true}, {"{a}.md", "a.md", false},
		{"*.md, *.txt", "a.txt", true}, {"*.md,", "a.md", true},
	} {
		if got := MatchPattern(c.pattern, c.path); got != c.want {
			t.Errorf("MatchPattern(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

// 시나리오: 엔진이 건너뛰는 경로의 편집
func TestAutoSyncIgnoresEditsInPathsQMDSkips(t *testing.T) {
	p := makeQMDProject(t, filepath.Join(t.TempDir(), "proj"), 18559)
	s := NewSettings(p)
	writeDoc(t, s.DB, "db")
	writeDoc(t, s.ConfigFile, "{}")
	writeDoc(t, s.SyncedFile(), "now")
	savedLook, savedRun, savedDebounce := lookPath, autoSyncRun, autoSyncDebounce
	t.Cleanup(func() { lookPath, autoSyncRun, autoSyncDebounce = savedLook, savedRun, savedDebounce })
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	autoSyncDebounce = 50 * time.Millisecond
	var runs atomic.Int32
	autoSyncRun = func(s *Settings, _ io.Writer) error {
		runs.Add(1)
		return os.WriteFile(s.SyncedFile(), []byte("later"), 0o600)
	}
	if err := os.MkdirAll(filepath.Join(p.Root, "docs", "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { AutoSync(ctx, p); close(done) }()
	defer func() { cancel(); <-done }()
	time.Sleep(200 * time.Millisecond)
	writeDoc(t, filepath.Join(p.Root, "docs", "build", "a.md"), "# built")
	time.Sleep(400 * time.Millisecond)
	if runs.Load() != 0 {
		t.Fatalf("an edit QMD never indexes triggered %d sync(s)", runs.Load())
	}
}
