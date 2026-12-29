package uninstall_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/uninstall"
)

// 시나리오: 걷어내고 되돌린다
func TestUninstallTakesOutWhatSetupPutInAndRestoreBringsItBack(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# My project\n\nOwn rules.\n"), 0o644)
	actions, _, err := scaffold.Plan(root, scaffold.Options{Preset: "manager-engineer"})
	if err != nil {
		t.Fatal(err)
	}
	if err := scaffold.Apply(root, actions, nil); err != nil {
		t.Fatal(err)
	}
	guide, _ := os.ReadFile(filepath.Join(root, ".agents/roles/manager.md"))
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	plan := uninstall.Plan(p, true)
	run := backup.New(root, "test")
	if err := scaffold.ApplyRecorded(root, plan, run, nil); err != nil {
		t.Fatal(err)
	}
	run.Close()
	if data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md")); string(data) != "# My project\n\nOwn rules.\n" {
		t.Fatalf("AGENTS.md:\n%s", data)
	}
	for _, gone := range []string{scaffold.SkillDir, scaffold.ClaudeSkillLink, "CLAUDE.md", project.MailName} {
		if _, err := os.Lstat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s is still there", gone)
		}
	}
	for _, kept := range []string{"orai.toml", ".agents/roles/manager.md"} {
		if _, err := os.Stat(filepath.Join(root, kept)); err != nil {
			t.Errorf("%s was taken", kept)
		}
	}
	if ignore, _ := os.ReadFile(filepath.Join(root, ".gitignore")); strings.Contains(string(ignore), "orai:begin") {
		t.Fatalf(".gitignore:\n%s", ignore)
	}
	if _, _, err := backup.Restore(root, run.Stamp, "test", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, scaffold.Skill)); err != nil {
		t.Fatal("restore did not bring the skill back")
	}
	if data, _ := os.ReadFile(filepath.Join(root, ".agents/roles/manager.md")); string(data) != string(guide) {
		t.Fatal("the guide changed")
	}
}

// 시나리오: 블록을 걷어낼 때도 남긴다
func TestUninstallKeepsWhatOpenSpecWroteInsideTheBlock(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	actions, _, err := scaffold.Plan(root, scaffold.Options{Preset: "minimal"})
	if err != nil {
		t.Fatal(err)
	}
	if err := scaffold.Apply(root, actions, nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, scaffold.OpenSpecConfig)
	data, _ := os.ReadFile(path)
	end := scaffold.Markers["hash"].End
	os.WriteFile(path, []byte(strings.Replace(string(data), end, "skillsScope: project\n"+end, 1)), 0o644)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := scaffold.Apply(root, uninstall.Plan(p, false), nil); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if text := string(data); !strings.HasSuffix(text, "\nskillsScope: project\n") || strings.Contains(text, "orai:begin") || strings.Contains(text, "lifecycle:") {
		t.Fatalf("config.yaml:\n%s", text)
	}
}
