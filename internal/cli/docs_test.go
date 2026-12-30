package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/docowners"
	"github.com/oXpace/orai/internal/project"
)

// The user docs must keep up with the CLI. These tests catch the drift that a
// feature change leaves behind when only the code and --help were updated
// (AGENTS.md "기능을 바꿀 때 함께 갱신할 곳").

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func publicCommands() []string {
	var out []string
	for c := range commands {
		if strings.HasPrefix(c, "_") || c == "help" || c == "version" {
			continue
		}
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// Every option a command help defines on an option line is in its usage block, which
// is what `orai --help` shows: a flag added to the body alone would not reach it.
func TestHelpOptionsAreInTheUsageBlock(t *testing.T) {
	defined := regexp.MustCompile(`(?m)^ {2,4}(?:-[a-z], )?(--[a-z][a-z-]*[a-z])`)
	for _, c := range commandTable {
		block := usageBlock(c.help)
		body := strings.TrimPrefix(c.help, block)
		for _, m := range defined.FindAllStringSubmatch(body, -1) {
			if !strings.Contains(block, m[1]) {
				t.Errorf("`orai %s --help` defines %s but its usage block (and so `orai --help`) does not show it", c.name, m[1])
			}
		}
		for _, line := range usageLines(c.help) {
			if !strings.Contains(help, "  "+line+"\n") {
				t.Errorf("orai --help lacks the usage line %q of %s", line, c.name)
			}
		}
	}
}

func TestSetupApplyIsInTopLevelHelp(t *testing.T) {
	if !strings.Contains(help, "setup --apply ID[,ID...]") {
		t.Errorf("orai --help does not show setup --apply:\n%s", help)
	}
}

// docs/cli.md is generated from the command table; ORAI_UPDATE_DOCS=1 rewrites it.
func TestCLIReferenceIsCurrent(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "cli.md")
	want := cliReference()
	if os.Getenv("ORAI_UPDATE_DOCS") == "1" {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("docs/cli.md is not what the command table generates; run `mise run gen`")
	}
}

func TestEveryCommandIsInHelpAndOperations(t *testing.T) {
	ops := readRepoFile(t, "docs/operations.md")
	for _, c := range publicCommands() {
		if !regexp.MustCompile(`(?m)^  `+c+`\b`).MatchString(help) && !strings.Contains(help, "orai "+c) {
			t.Errorf("orai --help does not list %q", c)
		}
		if !strings.Contains(ops, "orai "+c) {
			t.Errorf("docs/operations.md does not mention `orai %s`", c)
		}
	}
}

func TestEveryHelpFlagIsInOperations(t *testing.T) {
	ops := readRepoFile(t, "docs/operations.md")
	flag := regexp.MustCompile(`--[a-z][a-z-]*[a-z]`)
	for _, c := range commandTable {
		cmd, text := c.name, c.help
		seen := map[string]bool{}
		for _, f := range flag.FindAllString(text, -1) {
			if seen[f] || f == "--help" || f == "--project" {
				continue
			}
			seen[f] = true
			if !strings.Contains(ops, f) {
				t.Errorf("`orai %s --help` has %s but docs/operations.md does not", cmd, f)
			}
		}
	}
}

// docs/architecture.md's module map names every package, and no package that is gone.
func TestModuleMapNamesEveryPackage(t *testing.T) {
	_, text, ok := strings.Cut(readRepoFile(t, "docs/architecture.md"), "## 모듈 지도")
	if !ok {
		t.Fatal("docs/architecture.md has no module map")
	}
	text, _, _ = strings.Cut(text, "\n## ")
	mapped := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\| `internal/([a-z]+)` \\|").FindAllStringSubmatch(text, -1) {
		mapped[m[1]] = true
	}
	entries, err := os.ReadDir("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if !mapped[e.Name()] {
			t.Errorf("the module map in docs/architecture.md lacks internal/%s", e.Name())
		}
		delete(mapped, e.Name())
	}
	for name := range mapped {
		t.Errorf("the module map names internal/%s, which does not exist", name)
	}
}

// [docs.owners] in this repository names paths, documents and sections that exist. It need
// not cover every package: one without a document that describes it is left out.
func TestDocsOwnersNameWhatExists(t *testing.T) {
	root := filepath.Join("..", "..")
	c, err := config.Load(filepath.Join(root, project.ConfigName))
	if err != nil {
		t.Fatal(err)
	}
	for pattern, docs := range c.DocOwners {
		if _, err := os.Stat(filepath.Join(root, strings.TrimSuffix(pattern, "/**"))); err != nil {
			t.Errorf("[docs.owners] %q matches nothing", pattern)
		}
		for _, doc := range docs {
			file, heading, isSection := strings.Cut(doc, "#")
			text, err := os.ReadFile(filepath.Join(root, file))
			if err != nil {
				t.Errorf("[docs.owners] %q names %s, which does not exist", pattern, doc)
			} else if _, found := docowners.Section(string(text), heading); isSection && found != 1 {
				t.Errorf("[docs.owners] %q names %s, which matches %d headings", pattern, doc, found)
			}
		}
	}
}

// Formats are not frozen and no version is a gate (docs/release.md), so user
// docs must not promise one.
func TestUserDocsMakeNoVersionPromises(t *testing.T) {
	banned := regexp.MustCompile(`(^|[^0-9.])1\.0(에서|부터| 이후| 계약)|하위 호환을 보장|형식을 고정한다`)
	for _, rel := range []string{"README.md", "docs/operations.md", "docs/architecture.md", "docs/compatibility.md", "internal/scaffold/templates/skill.md"} {
		text := readRepoFile(t, rel)
		for _, b := range banned.FindAllString(text, -1) {
			t.Errorf("%s says %q; versions and formats carry no promises (docs/release.md)", rel, b)
		}
	}
}
