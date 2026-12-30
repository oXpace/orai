package docowners

import (
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/config"
)

const guide = `# Guide

intro

## Run

run text

` + "```sh\n# Check\norai run\n```" + `

### Options (` + "`--x`" + `)

option text

## Check

check text

## Same

one

## Same

two
`

func TestSectionOfADocument(t *testing.T) {
	for heading, want := range map[string]struct {
		text  string // what the section holds
		not   string // and what it does not
		found int
	}{
		"Run":             {"option text", "check text", 1}, // to the next heading of its level, subsections included
		"run":             {"run text", "", 1},
		"Options (`--x`)": {"option text", "run text", 1},
		"Options (--x)":   {"option text", "", 1},
		"options---x":     {"option text", "", 1}, // the anchor GitHub gives it
		"Check":           {"check text", "orai run", 1},
		"Guide":           {"two", "", 1},
		"Same":            {"", "", 2},
		"Gone":            {"", "", 0},
	} {
		text, found := Section(guide, heading)
		if found != want.found || !strings.Contains(text, want.text) || (want.not != "" && strings.Contains(text, want.not)) {
			t.Errorf("%q: %d found, %q", heading, found, text)
		}
	}
	if a, _ := Section("## 기능을 바꿀 때 (`orai x`)\n", "기능을-바꿀-때-orai-x"); a == "" {
		t.Error("a Korean anchor was not found")
	}
}

// sectionRepo is repo with a guide whose sections describe different paths.
func sectionRepo(t *testing.T) (string, map[string][]string) {
	root := repo(t)
	write(t, root, "docs/guide.md", guide)
	write(t, root, "src/check/main.go", "v1\n")
	commit(t, root, "guide")
	return root, map[string][]string{"src/cli/**": {"docs/guide.md#Run"}, "src/check/**": {"docs/guide.md#Check"}}
}

func edit(t *testing.T, root, old, new string) {
	t.Helper()
	data := show(t, root, "docs/guide.md")
	if !strings.Contains(data, old) {
		t.Fatalf("no %q", old)
	}
	write(t, root, "docs/guide.md", strings.Replace(data, old, new, 1))
}

func TestOnlyAChangeInTheSectionUpdatesIt(t *testing.T) {
	root, table := sectionRepo(t)
	write(t, root, "src/cli/main.go", "v2\n")
	write(t, root, "src/check/main.go", "v2\n")
	commit(t, root, "both paths")
	edit(t, root, "check text", "check text, corrected")
	commit(t, root, "Check only")
	stale := staleIn(t, root, table)
	if len(stale) != 1 || stale[0].Doc != "docs/guide.md#Run" || stale[0].Commits != 1 {
		t.Fatalf("only Run is behind: %+v", stale)
	}
	edit(t, root, "option text", "option text, corrected") // a subsection of Run
	if stale := staleIn(t, root, table); len(stale) != 0 {
		t.Fatalf("Run is being edited: %+v", stale)
	}
	commit(t, root, "Run's options")
	if stale := staleIn(t, root, table); len(stale) != 0 {
		t.Fatalf("stale %+v", stale)
	}
	// An uncommitted edit elsewhere in the document is not one of the section.
	write(t, root, "src/cli/main.go", "v3\n")
	commit(t, root, "cli")
	edit(t, root, "intro", "introduction")
	if stale := staleIn(t, root, table); len(stale) != 1 {
		t.Fatalf("stale %+v", stale)
	}
	// A table that names the file alone takes any change, as before.
	commit(t, root, "intro")
	if stale := staleIn(t, root, map[string][]string{"src/cli/**": {"docs/guide.md"}}); len(stale) != 0 {
		t.Fatalf("stale %+v", stale)
	}
}

func TestMovingASectionIsNoUpdate(t *testing.T) {
	root, table := sectionRepo(t)
	write(t, root, "src/check/main.go", "v2\n")
	commit(t, root, "check")
	edit(t, root, "## Check\n\ncheck text\n\n", "")
	edit(t, root, "## Run\n", "## Check\n\ncheck text\n\n## Run\n")
	commit(t, root, "reorder")
	if stale := staleIn(t, root, table); len(stale) != 1 || stale[0].Doc != "docs/guide.md#Check" {
		t.Fatalf("stale %+v", stale)
	}
}

func TestASectionThatIsNotThereIsNotHealthy(t *testing.T) {
	root, _ := sectionRepo(t)
	c := check(t, root, config.DocOwners{"src/cli/**": {"docs/guide.md#Gone", "docs/guide.md#Same", "docs/none.md#Run"}})
	write(t, root, "docs/new.md", guide)
	notHealthy(t, check(t, root, config.DocOwners{"src/cli/**": {"docs/new.md#Run"}}), "docs/new.md#Run is not committed")
	notHealthy(t, c, "docs/guide.md#Gone has no such heading", "docs/guide.md#Same matches 2 headings", "docs/none.md#Run does not exist")
}

func TestDocsCheckedForASection(t *testing.T) {
	root, table := sectionRepo(t)
	table["src/cli/**"] = []string{"docs/guide.md#Run", "docs/guide.md#Check", "docs/guide.md"}
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, root, "cli\n\nDocs-Checked: docs/guide.md#run")
	stale := staleIn(t, root, table)
	if len(stale) != 2 || stale[0].Doc != "docs/guide.md" || stale[1].Doc != "docs/guide.md#Check" {
		t.Fatalf("a section's record covers that section only: %+v", stale)
	}
	git(t, root, "commit", "-q", "--allow-empty", "-m", "check\n\nDocs-Checked: docs/guide.md")
	if stale := staleIn(t, root, table); len(stale) != 0 {
		t.Fatalf("the document's record covers its sections: %+v", stale)
	}
}

// Two merged branches updated the section; one changed the path once more after it.
func TestASectionUpdatedOnMergedBranches(t *testing.T) {
	root, table := sectionRepo(t)
	git(t, root, "switch", "-q", "-c", "side")
	write(t, root, "src/cli/a.go", "v1\n")
	edit(t, root, "run text", "run text a")
	commit(t, root, "a")
	git(t, root, "switch", "-q", "trunk")
	write(t, root, "src/cli/b.go", "v1\n")
	edit(t, root, "option text", "option text b")
	commit(t, root, "b")
	write(t, root, "src/cli/late.go", "v1\n")
	commit(t, root, "late")
	git(t, root, "merge", "-q", "--no-edit", "side")
	if stale := staleIn(t, root, table); len(stale) != 1 || stale[0].Commits != 1 {
		t.Fatalf("only late.go is uncovered: %+v", stale)
	}
}

// The section last changed further back than the first batch of commits read, and the
// project is a folder inside its repository.
func TestASectionChangedLongAgoInASubfolder(t *testing.T) {
	top := repo(t)
	root := top + "/app"
	write(t, root, "src/cli/main.go", "v1\n")
	write(t, root, "docs/guide.md", guide)
	commit(t, top, "app")
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, top, "cli")
	text := "intro"
	for range batch + 2 {
		edit(t, root, text, text+".")
		text += "."
		commit(t, top, "intro")
	}
	table := map[string][]string{"src/cli/**": {"docs/guide.md#Run"}}
	if stale := staleIn(t, root, table); len(stale) != 1 || stale[0].Commits != 1 {
		t.Fatalf("stale %+v", stale)
	}
}

func TestIgnoredPathsAreNoChanges(t *testing.T) {
	root := repo(t)
	write(t, root, "src/cli/main_test.go", "v1\n")
	commit(t, root, "test")
	ignore := []string{"**/*_test.go"}
	r, err := Find(root, owners, ignore)
	if err != nil || len(r.Stale) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	write(t, root, "src/cli/main_test.go", "v2\n") // uncommitted
	if r, _ := Find(root, owners, ignore); len(r.Stale) != 0 {
		t.Fatalf("%+v", r)
	}
	write(t, root, "src/cli/main.go", "v2\n")
	commit(t, root, "cli and its test")
	if r, _ := Find(root, owners, ignore); len(r.Stale) != 1 || r.Stale[0].Commits != 1 {
		t.Fatalf("%+v", r)
	}
}
