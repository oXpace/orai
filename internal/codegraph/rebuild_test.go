package codegraph_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/project"
)

// rebuildScript is a fake `codegraph` that logs every call to CODEGRAPH_LOG. Its status
// asks for a rebuild of the folder CODEGRAPH_STALE_DIR names (CODEGRAPH_STALE_JSON)
// until `index` has run there; `index` fails with CODEGRAPH_INDEX_ERROR when it is set.
const rebuildScript = `
echo "$@" >> "$CODEGRAPH_LOG"
case "$1" in
  status) if [ "$3" = "$CODEGRAPH_STALE_DIR" ] && [ ! -e "$3/.rebuilt" ]; then
      printf '%s' "$CODEGRAPH_STALE_JSON"
    else
      printf '{"initialized":true,"index":{"state":"complete","reindexRecommended":false}}'
    fi ;;
  index) if [ -n "$CODEGRAPH_INDEX_ERROR" ]; then echo "$CODEGRAPH_INDEX_ERROR" >&2; exit 1; fi
    : > "$3/.rebuilt" ;;
  *) printf '{}' ;;
esac
`

// rebuildProject is a project with a lead in the project folder and dev in
// .worktrees/dev, both with a built graph, and the fake above on PATH. stale names the
// folder CodeGraph asks to rebuild, with the status it answers there.
func rebuildProject(t *testing.T, staleStatus string, staleIn func(p string) string) (*project.Project, string, string) {
	t.Helper()
	p := worktreeProject(t)
	devDir := filepath.Join(p.Root, ".worktrees", "dev")
	for _, dir := range []string{p.Root, devDir} {
		if err := builtGraph(dir); err != nil {
			t.Fatal(err)
		}
	}
	if resolved, err := filepath.EvalSymlinks(devDir); err == nil {
		devDir = resolved
	}
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBinary(t, bin, "codegraph", rebuildScript)
	t.Setenv("PATH", pathWith(bin))
	log := filepath.Join(t.TempDir(), "calls")
	t.Setenv("CODEGRAPH_LOG", log)
	t.Setenv("CODEGRAPH_STALE_JSON", staleStatus)
	target := devDir
	if staleIn != nil {
		target = staleIn(p.Root)
	}
	t.Setenv("CODEGRAPH_STALE_DIR", target)
	return p, target, log
}

const reindexStatus = `{"initialized":true,"index":{"state":"complete","reindexRecommended":true}}`

// What doctor flags after a CodeGraph upgrade, setup fixes: it rebuilds that folder
// with `index --quiet`, and the diagnosis that follows is clean.
func TestSetupRebuildsTheGraphCodegraphAsksFor(t *testing.T) {
	p, devDir, log := rebuildProject(t, reindexStatus, nil)

	if got := codegraph.SetupStep(p); got != "codegraph: rebuilt .worktrees/dev (CodeGraph asked for it)" {
		t.Fatalf("SetupStep() = %q", got)
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "index --quiet "+devDir+"\n") || strings.Count(string(calls), "index ") != 1 {
		t.Fatalf("calls:\n%s\nwant one `index --quiet %s`", calls, devDir)
	}
	for _, c := range codegraph.Diagnose(p, false) {
		if c.Component == "codegraph.worktrees" {
			t.Fatalf("after setup the diagnosis still flags %+v", c)
		}
	}
	if got := codegraph.SetupStep(p); got != "codegraph: already indexed" {
		t.Fatalf("second SetupStep() = %q, want already indexed", got)
	}
}

// An unfinished index in the project folder is rebuilt too.
func TestSetupRebuildsAnUnfinishedProjectGraph(t *testing.T) {
	p, _, _ := rebuildProject(t, `{"initialized":true,"index":{"state":"partial"}}`, func(root string) string { return root })
	if got := codegraph.SetupStep(p); got != "codegraph: rebuilt the project folder (CodeGraph asked for it)" {
		t.Fatalf("SetupStep() = %q", got)
	}
}

// A status without the values is not judged: no rebuild.
func TestSetupLeavesAGraphWhoseStatusSaysNothing(t *testing.T) {
	p, _, log := rebuildProject(t, `{"initialized":true}`, nil)
	if got := codegraph.SetupStep(p); got != "codegraph: already indexed" {
		t.Fatalf("SetupStep() = %q", got)
	}
	if calls, _ := os.ReadFile(log); strings.Contains(string(calls), "index ") {
		t.Fatalf("calls:\n%s\nwant no index", calls)
	}
}

// A failed rebuild is reported with the tail of its output and does not fail setup.
func TestSetupReportsAFailedRebuild(t *testing.T) {
	p, _, _ := rebuildProject(t, reindexStatus, nil)
	t.Setenv("CODEGRAPH_INDEX_ERROR", "write lock held")
	if got := codegraph.SetupStep(p); got != "codegraph: rebuild failed: .worktrees/dev: write lock held" {
		t.Fatalf("SetupStep() = %q", got)
	}
}

func TestCodeInitRebuildsTheGraphCodegraphAsksFor(t *testing.T) {
	p, devDir, log := rebuildProject(t, reindexStatus, nil)
	var out bytes.Buffer
	if err := codegraph.Lifecycle(p, "init", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), devDir+": rebuilt (CodeGraph recommended it)\n") ||
		strings.Contains(out.String(), devDir+": already built") {
		t.Fatalf("output:\n%s", out.String())
	}
	if calls, _ := os.ReadFile(log); !strings.Contains(string(calls), "index --quiet "+devDir+"\n") {
		t.Fatalf("calls:\n%s", calls)
	}

	t.Setenv("CODEGRAPH_INDEX_ERROR", "write lock held")
	if err := os.Remove(filepath.Join(devDir, ".rebuilt")); err != nil {
		t.Fatal(err)
	}
	if err := codegraph.Lifecycle(p, "init", &out); err == nil || !strings.Contains(err.Error(), "rebuild failed: write lock held") {
		t.Fatalf("err = %v", err)
	}
}
