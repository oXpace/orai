package scaffold_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/scaffold"
)

// 시나리오: 겹치는 외부 지침을 알린다 (파일은 바꾸지 않는다)
func TestOverlapCheckFindsAndOnlyReports(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	old := scaffold.Home
	scaffold.Home = func() (string, error) { return home, nil }
	defer func() { scaffold.Home = old }()

	if c := scaffold.OverlapCheck(root); c.Status != doctor.Healthy {
		t.Fatalf("nothing installed: %+v", c)
	}
	block := "# mine\n<!-- CODEGRAPH_START -->\n## CodeGraph\n<!-- CODEGRAPH_END -->\n"
	files := map[string]string{
		filepath.Join(home, ".claude", "CLAUDE.md"):                              block,
		filepath.Join(home, ".claude", "skills", "amq-cli", "SKILL.md"):          "x",
		filepath.Join(home, ".claude", "skills", "openspec-propose", "SKILL.md"): "x",
		filepath.Join(home, ".claude", "settings.json"):                          `{"hooks":{"UserPromptSubmit":[{"hooks":[{"type":"command","command":"codegraph prompt-hook"}]}]}}`,
		filepath.Join(root, "AGENTS.md"):                                         block,
	}
	for path, text := range files {
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(text), 0o644)
	}
	c := scaffold.OverlapCheck(root)
	if c.Status != doctor.Degraded {
		t.Fatalf("status %+v", c)
	}
	for _, want := range []string{"CLAUDE.md: CodeGraph", "AGENTS.md: CodeGraph", "amq-cli", "UserPromptSubmit", "`orai setup` removes the project's items"} {
		if !strings.Contains(c.Reason+c.NextAction, want) {
			t.Errorf("check lacks %q: %+v", want, c)
		}
	}
	if strings.Contains(c.Reason+c.NextAction, "openspec") {
		t.Errorf("OpenSpec's own skills are reported as an overlap: %+v", c)
	}
	for path, text := range files {
		if data, _ := os.ReadFile(path); string(data) != text {
			t.Fatalf("%s changed", path)
		}
	}
}
