package shelf

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
)

// 시나리오: 끈 뒤 남은 서버
func TestBuiltInReportsTheServerLeftFromQMD(t *testing.T) {
	noQMD(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	p := engineProject(t, "builtin", "", true)
	writeDoc(t, NewSettings(p).PIDFile(), strconv.Itoa(os.Getpid())+"\n")
	got := byComponent(Diagnose(p, false))["shelf.server"]
	if got.Status != doctor.Degraded || !strings.Contains(got.NextAction, "orai shelf stop") {
		t.Fatalf("shelf.server = %+v", got)
	}
}

// 시나리오: 끝난 서버의 기록
func TestBuiltInIgnoresThePIDOfAStoppedServer(t *testing.T) {
	noQMD(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	p := engineProject(t, "builtin", "", true)
	for _, pid := range []string{"2147483646", "0", "-1", "not a pid"} {
		writeDoc(t, NewSettings(p).PIDFile(), pid)
		if got, found := byComponent(Diagnose(p, false))["shelf.server"]; found {
			t.Fatalf("pid %q: %+v", pid, got)
		}
	}
}

// 시나리오: 색인 문서가 0개
func TestAnEmptyIndexIsNotCalledAnotherIndex(t *testing.T) {
	withOpenPort(t)
	s := twoCollectionsQMD(t)
	writeDoc(t, s.DB, "db")
	empty := map[string]any{"collections": []any{}, "totalDocuments": 0.0}
	setClient(t, &fakeClient{status: func() map[string]any { return map[string]any{"structuredContent": empty} }})

	check := byComponent(probe(s, false))["shelf.identity"]
	_, lifecycleErr := ownServerRunning(s)
	out := Search(s, "anything", 3)
	if check.Status != doctor.Blocked || lifecycleErr == nil || out.Mode != "keyword" {
		t.Fatalf("an index that cannot be identified is still refused: %+v %v %+v", check, lifecycleErr, out)
	}
	for where, text := range map[string]string{
		"doctor":    check.Reason + " " + check.NextAction,
		"lifecycle": lifecycleErr.Error(),
		"search":    out.Reason + " " + out.Fix,
	} {
		if strings.Contains(text, "serves another index") || !strings.Contains(text, "no indexed documents") || !strings.Contains(text, "orai shelf stop") {
			t.Errorf("%s: %s", where, text)
		}
	}
}

// 시나리오: 엔진이 건너뛰는 경로
func TestPathsQMDSkipsAreNotMissingFromTheIndex(t *testing.T) {
	for _, rel := range []string{"build/a.md", "x/node_modules/a.md", "vendor/a.md", "dist/a.md", ".cache/a.md", ".hidden.md"} {
		s := twoCollectionsQMD(t)
		writeDoc(t, filepath.Join(s.Collections["specs"], filepath.FromSlash(rel)), "# Skipped\n")
		if got := unindexed(served("docs", s.Collections["docs"]), s); len(got) != 0 {
			t.Errorf("%s: unindexed = %v", rel, got)
		}
	}
	for _, rel := range []string{"building/a.md", "build.md", "x/y.md"} {
		s := twoCollectionsQMD(t)
		writeDoc(t, filepath.Join(s.Collections["specs"], filepath.FromSlash(rel)), "# Real\n")
		if got := unindexed(served("docs", s.Collections["docs"]), s); len(got) != 1 {
			t.Errorf("%s: unindexed = %v", rel, got)
		}
	}
}

// 시나리오: 건너뛴 문서를 알린다
func TestSearchSaysWhatQMDDoesNotIndex(t *testing.T) {
	withOpenPort(t)
	s := twoCollectionsQMD(t)
	writeDoc(t, s.DB, "db")
	writeDoc(t, s.SyncedFile(), "now")
	writeDoc(t, filepath.Join(s.Collections["specs"], "build", "a.md"), "# Skipped\n")
	setClient(t, &fakeClient{
		status: func() map[string]any {
			return map[string]any{"structuredContent": served("docs", s.Collections["docs"])}
		},
		query: func(map[string]any) map[string]any { return map[string]any{"structuredContent": map[string]any{}} },
	})
	out := Search(s, "skipped", 3)
	if out.Mode != "engine" || out.Skipped != 1 || len(out.Stale) != 0 {
		t.Fatalf("outcome = %+v", out)
	}
}

func twoCollectionsQMD(t *testing.T) *Settings {
	t.Helper()
	s := twoCollections(t)
	s.Project.Config.Shelf.Engine = "qmd"
	return s
}

// 시나리오: 묶음 폴더가 없어도 멈춘다
func TestStopWorksWhenACollectionFolderIsMissing(t *testing.T) {
	calls := installSuccessMocks(t, false, nil, "/fake/qmd")
	p := writeProject(t, filepath.Join(t.TempDir(), "proj"), "schema = 2\n[integrations.shelf]\nengine = \"builtin\"\ncollections = { gone = \"gone\" }\n")
	if err := Lifecycle(p, "stop", io.Discard); err != nil || len(*calls) != 1 {
		t.Fatalf("%v %v", err, *calls)
	}
}
