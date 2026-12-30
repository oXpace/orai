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

func show(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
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

// staleIn is what Find reports in a table it can compare as a whole.
func staleIn(t *testing.T, root string, owners map[string][]string) []Stale {
	t.Helper()
	r, err := Find(root, owners, nil)
	if err != nil || len(r.Unmatched) != 0 || len(r.Unchecked) != 0 {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	return r.Stale
}

func TestNothingChangedIsCurrent(t *testing.T) {
	root := repo(t)
	write(t, root, "src/other.go", "v2\n")
	commit(t, root, "other")
	if stale := staleIn(t, root, owners); len(stale) != 0 {
		t.Fatalf("stale=%v", stale)
	}
}

func TestPathsCommittedAfterTheDocument(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, root, "cli")
	write(t, root, "src/cli/main.go", "v3\n")
	commit(t, root, "cli again")
	stale := staleIn(t, root, owners)
	if len(stale) != 1 || stale[0].Doc != "docs/cli.md" || stale[0].Commits != 2 || stale[0].Uncommitted {
		t.Fatalf("stale=%+v", stale)
	}
	// One commit that changes both clears it.
	write(t, root, "src/cli/main.go", "v4\n")
	write(t, root, "docs/cli.md", "v2\n")
	commit(t, root, "both")
	if stale := staleIn(t, root, owners); len(stale) != 0 {
		t.Fatalf("stale after updating the document: %+v", stale)
	}
}

func TestUncommittedChangesCountUnlessTheDocumentHasThemToo(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/new.go", "new\n")
	stale := staleIn(t, root, owners)
	if len(stale) != 1 || !stale[0].Uncommitted || stale[0].Commits != 0 {
		t.Fatalf("stale=%+v", stale)
	}
	write(t, root, "docs/cli.md", "v2\n")
	if stale := staleIn(t, root, owners); len(stale) != 0 {
		t.Fatalf("a document being edited still reported: %+v", stale)
	}
}

func check(t *testing.T, root string, o config.DocOwners) doctor.Check {
	t.Helper()
	return Check(&project.Project{Root: root, Config: &config.Config{DocOwners: o}}, root)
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
	shallow := t.TempDir()
	git(t, shallow, "clone", "-q", "--depth=1", "file://"+root, ".")
	if c := check(t, shallow, config.DocOwners(owners)); c.Status != doctor.NotChecked || !strings.Contains(c.Reason, "shallow") {
		t.Fatalf("shallow: %+v", c)
	}
}

// rendered is what `orai doctor` prints by default (problems and next steps only).
func rendered(c doctor.Check) string {
	var b strings.Builder
	doctor.Render(&b, []doctor.Check{c}, false, "doctor")
	return b.String()
}

// notHealthy checks that a table problem is named where people and agents read it, and
// that the exit code stays 0.
func notHealthy(t *testing.T, c doctor.Check, names ...string) {
	t.Helper()
	if c.Status != doctor.NotChecked {
		t.Errorf("status %s: %+v", c.Status, c)
	}
	for _, name := range names {
		if !strings.Contains(c.Reason, name) || !strings.Contains(rendered(c), name) {
			t.Errorf("%q is not named:\n%s\n%s", name, c.Reason, rendered(c))
		}
	}
	if _, code := doctor.Overall([]doctor.Check{c}); code != doctor.ExitOK {
		t.Errorf("exit code %d", code)
	}
}

func TestAPatternThatMatchesNothingIsNotHealthy(t *testing.T) {
	root := repo(t)
	c := check(t, root, config.DocOwners{"src/cli/**": {"docs/cli.md"}, "src/gone/**": {"docs/cli.md"}})
	notHealthy(t, c, "src/gone/**")
	if got := c.Detail["unmatched"].([]string); len(got) != 1 || got[0] != "src/gone/**" {
		t.Fatalf("detail %+v", c.Detail)
	}
	// A file that is not committed yet is a match, as it is a change.
	write(t, root, "src/gone/new.go", "v1\n")
	if c := check(t, root, config.DocOwners{"src/gone/**": {"docs/cli.md"}}); len(c.Detail["unmatched"].([]string)) != 0 {
		t.Fatalf("an uncommitted file is no match: %+v", c)
	}
}

func TestADocumentThatIsNotThereIsNotHealthy(t *testing.T) {
	table := config.DocOwners(owners)
	t.Run("renamed", func(t *testing.T) {
		root := repo(t)
		git(t, root, "mv", "docs/cli.md", "docs/commands.md")
		commit(t, root, "rename")
		notHealthy(t, check(t, root, table), "docs/cli.md does not exist")
	})
	t.Run("deleted, not committed", func(t *testing.T) {
		root := repo(t)
		os.Remove(filepath.Join(root, "docs/cli.md"))
		notHealthy(t, check(t, root, table), "docs/cli.md does not exist")
	})
	t.Run("never committed", func(t *testing.T) {
		root := repo(t)
		write(t, root, "docs/new.md", "v1\n")
		notHealthy(t, check(t, root, config.DocOwners{"src/cli/**": {"docs/new.md"}}), "docs/new.md is not committed")
	})
}

func TestOneDocumentThatCannotBeComparedLeavesTheRest(t *testing.T) {
	root := repo(t)
	write(t, root, "docs/new.md", "v1\n")
	write(t, root, "src/cli/main.go", "v2\n")
	git(t, root, "commit", "-q", "-m", "cli", "src/cli/main.go")
	c := check(t, root, config.DocOwners{"src/cli/**": {"docs/new.md", "docs/cli.md", "docs/none.md"}})
	notHealthy(t, c, "docs/new.md is not committed", "docs/none.md does not exist", "docs/cli.md")
	stale := c.Detail["stale"].([]Stale)
	if len(stale) != 1 || stale[0].Doc != "docs/cli.md" || stale[0].Commits != 1 {
		t.Fatalf("stale %+v", stale)
	}
	if got := c.Detail["unchecked"].([]Unchecked); len(got) != 2 {
		t.Fatalf("unchecked %+v", got)
	}
}

// Docs-Checked: <document> in a commit's trailers says the document was read against the
// code up to that commit.
func TestDocsCheckedTrailerClearsUpToItsCommit(t *testing.T) {
	root := repo(t)
	table := map[string][]string{"src/cli/**": {"docs/cli.md", "README.md"}}
	write(t, root, "README.md", "v1\n")
	commit(t, root, "readme")
	write(t, root, "src/cli/main.go", "v2\n")
	// The change and the record are one commit, with another trailer after it.
	commit(t, root, "cli\n\nWhy.\n\nDocs-Checked: docs/cli.md\nCo-Authored-By: t <t@example.com>")
	stale := staleIn(t, root, table)
	if len(stale) != 1 || stale[0].Doc != "README.md" {
		t.Fatalf("only README.md is unchecked: %+v", stale)
	}
	// Several documents, recorded later in an empty commit as the guidance says.
	git(t, root, "commit", "-q", "--allow-empty", "-m", "Check documents",
		"--trailer", "Docs-Checked: README.md", "--trailer", "Docs-Checked: ./docs/cli.md")
	if stale := staleIn(t, root, table); len(stale) != 0 {
		t.Fatalf("stale after the record: %+v", stale)
	}
	// Later changes are reported again, and only those.
	write(t, root, "src/cli/main.go", "v3\n")
	commit(t, root, "cli again")
	if stale := staleIn(t, root, table); len(stale) != 2 || stale[0].Commits != 1 {
		t.Fatalf("stale %+v", stale)
	}
}

func TestDocsCheckedInTheBodyIsNotARecord(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, root, "cli\n\nDocs-Checked: docs/cli.md\n\nCo-Authored-By: t <t@example.com>")
	if stale := staleIn(t, root, owners); len(stale) != 1 {
		t.Fatalf("a line outside the last paragraph counted: %+v", stale)
	}
}

func TestDocsCheckedDoesNotCoverUncommittedChanges(t *testing.T) {
	root := repo(t)
	git(t, root, "commit", "-q", "--allow-empty", "-m", "check\n\nDocs-Checked: docs/cli.md")
	write(t, root, "src/cli/main.go", "v2\n")
	if stale := staleIn(t, root, owners); len(stale) != 1 || !stale[0].Uncommitted || stale[0].Commits != 0 {
		t.Fatalf("stale %+v", stale)
	}
}

// The document's last commit and the record may be on two merged branches, neither an
// ancestor of the other: each covers the changes it could see.
func TestDocsCheckedAcrossMergedBranches(t *testing.T) {
	root := repo(t)
	git(t, root, "switch", "-q", "-c", "checked")
	write(t, root, "src/cli/a.go", "v1\n")
	commit(t, root, "a\n\nDocs-Checked: docs/cli.md")
	git(t, root, "switch", "-q", "trunk")
	write(t, root, "src/cli/b.go", "v1\n")
	write(t, root, "docs/cli.md", "v2\n")
	commit(t, root, "b and its document")
	git(t, root, "switch", "-q", "-c", "unchecked", "trunk~1")
	write(t, root, "src/cli/c.go", "v1\n")
	commit(t, root, "c")
	git(t, root, "switch", "-q", "trunk")
	git(t, root, "merge", "-q", "--no-edit", "checked")
	if stale := staleIn(t, root, owners); len(stale) != 0 {
		t.Fatalf("both sides were covered: %+v", stale)
	}
	git(t, root, "merge", "-q", "--no-edit", "unchecked")
	if stale := staleIn(t, root, owners); len(stale) != 1 || stale[0].Commits != 1 {
		t.Fatalf("c.go is unchecked: %+v", stale)
	}
}

// Merging two branches that both changed the document updates nothing by itself.
func TestAMergeIsNoUpdateOfTheDocument(t *testing.T) {
	root := repo(t)
	write(t, root, "docs/cli.md", "one\ntwo\nthree\nfour\nfive\n")
	commit(t, root, "long document")
	git(t, root, "switch", "-q", "-c", "side")
	write(t, root, "src/cli/a.go", "v1\n")
	write(t, root, "docs/cli.md", "ONE\ntwo\nthree\nfour\nfive\n")
	commit(t, root, "a and its document")
	write(t, root, "src/cli/late.go", "v1\n")
	commit(t, root, "after the document")
	git(t, root, "switch", "-q", "trunk")
	write(t, root, "src/cli/b.go", "v1\n")
	write(t, root, "docs/cli.md", "one\ntwo\nthree\nfour\nFIVE\n")
	commit(t, root, "b and its document")
	git(t, root, "merge", "-q", "--no-edit", "side")
	if stale := staleIn(t, root, owners); len(stale) != 1 || stale[0].Commits != 1 {
		t.Fatalf("only late.go is uncovered: %+v", stale)
	}
	git(t, root, "commit", "-q", "--allow-empty", "-m", "check\n\nDocs-Checked: docs/cli.md")
	if stale := staleIn(t, root, owners); len(stale) != 0 {
		t.Fatalf("stale after the record: %+v", stale)
	}
}
