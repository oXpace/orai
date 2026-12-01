package shelf

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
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
	go func() { AutoSync(ctx, p, "test"); close(done) }()
	defer func() { cancel(); <-done }()
	time.Sleep(200 * time.Millisecond)
	writeDoc(t, filepath.Join(p.Root, "docs", "build", "a.md"), "# built")
	time.Sleep(400 * time.Millisecond)
	if runs.Load() != 0 {
		t.Fatalf("an edit QMD never indexes triggered %d sync(s)", runs.Load())
	}
}

// 시나리오: 부정 조각
// 시나리오: 제외 항목
// The expected sets are what QMD 2.8.3 (its splitGlobMask, fast-glob 3.3.3, picomatch
// 4.0.5) selected from these files on 2026-12-01.
func TestMatchPatternReadsNegationAndExclusionsAsQMDDoes(t *testing.T) {
	files := []string{"a.md", "archive/x/b.md", "notes/c.md", "planning/d.md", "ui/e.md", "ui/penpot/captures/f.md"}
	for pattern, want := range map[string][]string{
		"{*.md,!(archive|notes)/**/*.md},!ui/penpot/captures/**": {"a.md", "planning/d.md", "ui/e.md"},
		"!(archive)/**/*.md": {"notes/c.md", "planning/d.md", "ui/e.md", "ui/penpot/captures/f.md"},
		"**/*.md,!notes/**":  {"a.md", "archive/x/b.md", "planning/d.md", "ui/e.md", "ui/penpot/captures/f.md"},
		"!notes/**":          nil, // exclusions alone select nothing
	} {
		var got []string
		for _, f := range files {
			if MatchPattern(pattern, f) {
				got = append(got, f)
			}
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: got %v, want %v", pattern, got, want)
		}
	}
}

// 시나리오: 읽지 못하는 extglob
func TestUnreadablePatternsAreNamed(t *testing.T) {
	for pattern, want := range map[string]bool{
		"@(guides|adr)/*.md": true, "+(a)/*.md": true, "**/*(x).md": true, "?(a)/*.md": true,
		"foo!(a)/*.md":       true,
		"!(archive)/**/*.md": false, "**/*.md,!notes/**": false, "{guides,adr}/**/*.md": false, "*.md": false,
	} {
		if got := len(UnreadableByBuiltIn(pattern)) > 0; got != want {
			t.Errorf("UnreadableByBuiltIn(%q) = %v, want %v", pattern, UnreadableByBuiltIn(pattern), want)
		}
	}
}

// The doctor names a collection whose pattern the built-in search cannot read.
func TestDoctorNamesAnUnreadablePattern(t *testing.T) {
	p := writeProject(t, t.TempDir(), "schema = 2\nsession = \"orai\"\n\n[integrations.shelf]\nengine = \"builtin\"\n"+
		"collections = { docs = { path = \"docs\", pattern = \"@(guides|adr)/*.md,*.md\" } }\n")
	writeDoc(t, filepath.Join(p.Root, "docs", "a.md"), "# a")
	var found bool
	for _, c := range diagnoseBuiltIn(NewSettings(p), false) {
		found = found || (c.Component == "shelf.patterns" && strings.Contains(c.Reason, "@(guides|adr)/*.md") && c.NextAction != "")
	}
	if !found {
		t.Fatalf("no shelf.patterns check: %+v", diagnoseBuiltIn(NewSettings(p), false))
	}
}
