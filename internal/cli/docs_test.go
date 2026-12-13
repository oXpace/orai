package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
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
	helps := map[string]string{"setup": setupHelp, "run": runHelp, "status": statusHelp, "doctor": doctorHelp,
		"msg": msgHelp, "shelf": shelfHelp, "handoff": handoffHelp, "search": searchHelp, "read": readHelp,
		"code": codeHelp, "job": jobHelp, "trace": traceHelp, "todo": todoHelp, "review": reviewHelp, "role": roleHelp}
	flag := regexp.MustCompile(`--[a-z][a-z-]*[a-z]`)
	for cmd, text := range helps {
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
