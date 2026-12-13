package docowners

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, root, rel, text string) {
	t.Helper()
	os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o755)
	if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, root, msg string) {
	t.Helper()
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", msg)
}

// repo is a repository with docs/cli.md describing src/cli/, both committed once.
func repo(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@example.com")
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "trunk")
	write(t, root, "src/cli/main.go", "v1\n")
	write(t, root, "src/other.go", "v1\n")
	write(t, root, "docs/cli.md", "v1\n")
	commit(t, root, "start")
	return root
}

var owners = map[string][]string{"src/cli/**": {"docs/cli.md"}}

func TestNothingChangedIsCurrent(t *testing.T) {
	root := repo(t)
	write(t, root, "src/other.go", "v2\n")
	commit(t, root, "other")
	stale, err := Find(root, owners)
	if err != nil || len(stale) != 0 {
		t.Fatalf("stale=%v err=%v", stale, err)
	}
}

func TestPathsCommittedAfterTheDocument(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, root, "cli")
	write(t, root, "src/cli/main.go", "v3\n")
	commit(t, root, "cli again")
	stale, err := Find(root, owners)
	if err != nil || len(stale) != 1 || stale[0].Doc != "docs/cli.md" || stale[0].Commits != 2 || stale[0].Uncommitted {
		t.Fatalf("stale=%+v err=%v", stale, err)
	}
	// One commit that changes both clears it.
	write(t, root, "src/cli/main.go", "v4\n")
	write(t, root, "docs/cli.md", "v2\n")
	commit(t, root, "both")
	if stale, _ := Find(root, owners); len(stale) != 0 {
		t.Fatalf("stale after updating the document: %+v", stale)
	}
}

func TestUncommittedChangesCountUnlessTheDocumentHasThemToo(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/new.go", "new\n")
	stale, err := Find(root, owners)
	if err != nil || len(stale) != 1 || !stale[0].Uncommitted || stale[0].Commits != 0 {
		t.Fatalf("stale=%+v err=%v", stale, err)
	}
	write(t, root, "docs/cli.md", "v2\n")
	if stale, _ := Find(root, owners); len(stale) != 0 {
		t.Fatalf("a document being edited still reported: %+v", stale)
	}
}

func check(t *testing.T, root string, o config.DocOwners) doctor.Check {
	t.Helper()
	return Check(&project.Project{Root: root, Config: &config.Config{DocOwners: o}})
}

func TestCheckIsAdviceAndNeverChangesTheExitCode(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, root, "cli")
	c := check(t, root, config.DocOwners(owners))
	if c.Status != doctor.Healthy || !strings.Contains(c.Reason, "docs/cli.md") ||
		!strings.Contains(c.NextAction, "src/cli/** changed since: 1 commit") {
		t.Fatalf("check = %+v", c)
	}
	if _, code := doctor.Overall([]doctor.Check{c}); code != doctor.ExitOK {
		t.Fatalf("exit code %d", code)
	}
}

func TestWhatCannotBeComparedIsNotChecked(t *testing.T) {
	if c := check(t, t.TempDir(), nil); c.Status != doctor.NotChecked || !strings.Contains(c.NextAction, "[docs.owners]") {
		t.Fatalf("unset: %+v", c)
	}
	root := repo(t)
	if c := check(t, t.TempDir(), config.DocOwners(owners)); c.Status != doctor.NotChecked {
		t.Fatalf("outside git: %+v", c)
	}
	missing := config.DocOwners{"src/cli/**": {"docs/none.md"}}
	if c := check(t, root, missing); c.Status != doctor.NotChecked || !strings.Contains(c.Reason, "docs/none.md is not committed") {
		t.Fatalf("uncommitted document: %+v", c)
	}
	shallow := t.TempDir()
	git(t, shallow, "clone", "-q", "--depth=1", "file://"+root, ".")
	if c := check(t, shallow, config.DocOwners(owners)); c.Status != doctor.NotChecked || !strings.Contains(c.Reason, "shallow") {
		t.Fatalf("shallow: %+v", c)
	}
}
