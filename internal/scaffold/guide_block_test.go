package scaffold_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/scaffold"
)

// guideBlock is the Orai block of a guide in a project made with the manager-engineer
// preset, whose orai.toml names the user as the leader.
func guideBlock() string {
	m := scaffold.Markers["md"]
	return m.Begin + "\n" + strings.TrimRight(scaffold.RoleBlock("user"), "\n") + "\n" + m.End + "\n"
}

// A new guide carries the Orai block once, after the project's part.
func TestNewGuideCarriesTheOraiBlock(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	for _, name := range []string{"manager", "engineer"} {
		data, err := os.ReadFile(filepath.Join(root, ".agents/roles", name+".md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(data), guideBlock()) || strings.Count(string(data), scaffold.Markers["md"].End) != 1 {
			t.Errorf("%s.md does not end with exactly one Orai block:\n%s", name, data)
		}
	}
}

// 시나리오: 블록이 낡았다
func TestOnlyTheGuideBlockIsRefreshed(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	path := filepath.Join(root, ".agents/roles/engineer.md")
	m := scaffold.Markers["md"]
	own := "# engineer\n\n## 책임\n\n- 이 프로젝트가 쓴 책임\n\n"
	after := "\n## 끝\n\n프로젝트가 블록 뒤에 쓴 절\n"
	old := own + m.Begin + "\n이전 버전의 협업 수칙\n" + m.End + "\n" + after
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	action := findAction(actions, path)
	if action == nil || !strings.HasPrefix(action.Description, "Update the Orai block in") || !action.Backup {
		t.Fatalf("action for the guide = %+v", action)
	}
	mustApply(t, root, actions)
	data, _ := os.ReadFile(path)
	if want := own + guideBlock() + after; string(data) != want {
		t.Fatalf("guide =\n%s\nwant\n%s", data, want)
	}
	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	if findAction(actions, path) != nil {
		t.Fatal("a current guide is planned again")
	}
}

func TestBrokenGuideBlockIsAConflict(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	path := filepath.Join(root, ".agents/roles/manager.md")
	broken := "# manager\n" + scaffold.Markers["md"].Begin + "\nno end\n"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := scaffold.Plan(root, scaffold.Options{})
	var conflict *scaffold.Conflict
	if !errors.As(err, &conflict) || !strings.Contains(err.Error(), ".agents/roles/manager.md") {
		t.Fatalf("err = %v, want a conflict naming the guide", err)
	}
	if data, _ := os.ReadFile(path); string(data) != broken {
		t.Fatal("the broken guide was changed")
	}
}

// 시나리오: 최신 / Orai를 올린 뒤
func TestDiagnoseReportsStaleGuidanceWithoutFixingIt(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	if c := scaffold.Diagnose(root); c.Status != doctor.Healthy || c.Component != "guidance" {
		t.Fatalf("fresh setup: %+v", c)
	}

	skill := filepath.Join(root, ".agents/skills/orai/references/workflow.md")
	older := strings.Replace(scaffold.Template("skill-workflow.md"), "## 역할 사이에서", "## 예전 절", 1)
	guide := filepath.Join(root, ".agents/roles/engineer.md")
	data, _ := os.ReadFile(guide)
	olderGuide := strings.Replace(string(data), guideBlock(), scaffold.Markers["md"].Begin+"\n예전 블록\n"+scaffold.Markers["md"].End+"\n", 1)
	for path, text := range map[string]string{skill: older, guide: olderGuide} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	c := scaffold.Diagnose(root)
	if c.Status != doctor.Degraded || !strings.Contains(c.NextAction, "orai setup") ||
		!strings.Contains(c.Reason, ".agents/skills/orai/references/workflow.md") || !strings.Contains(c.Reason, ".agents/roles/engineer.md") {
		t.Fatalf("stale guidance: %+v", c)
	}
	if now, _ := os.ReadFile(skill); string(now) != older {
		t.Fatal("doctor changed the skill file")
	}
}

func TestDiagnoseCountsAMissingAgentsFile(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	if err := os.Remove(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if c := scaffold.Diagnose(root); c.Status != doctor.Degraded || !strings.Contains(c.Reason, "AGENTS.md") {
		t.Fatalf("missing AGENTS.md: %+v", c)
	}
}

func TestSharedGuideIsPlannedOnceAndGeneratedFilesAreNotGuides(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	shared := "schema = 2\nsession = \"x\"\n\n[roles.one]\nprovider = \"claude\"\nworktree = \".\"\nguide = \"docs/dev.md\"\n\n" +
		"[roles.two]\nprovider = \"claude\"\nworktree = \".worktrees/two\"\nguide = \"docs/dev.md\"\n"
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "orai.toml"), []byte(shared), 0o644)
	os.WriteFile(filepath.Join(root, "docs/dev.md"), []byte("# dev\n"), 0o644)
	actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	count := 0
	for _, a := range actions {
		if strings.HasSuffix(a.Path, "docs/dev.md") {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("shared guide planned %d times", count)
	}

	agents := strings.Replace(shared, "docs/dev.md\"\n\n[roles.two]", "AGENTS.md\"\n\n[roles.two]", 1)
	os.WriteFile(filepath.Join(root, "orai.toml"), []byte(agents), 0o644)
	if _, _, err := scaffold.Plan(root, scaffold.Options{}); err == nil || !strings.Contains(err.Error(), "AGENTS.md is a file Orai generates") {
		t.Fatalf("guide = AGENTS.md: %v", err)
	}
}

func TestLeaderSlotNames(t *testing.T) {
	if _, err := scaffold.ResolvePreset("manager-engineer:leader=user"); err != nil {
		t.Errorf("leader=user: %v", err)
	}
	if _, err := scaffold.ResolvePreset("manager-engineer:leader=manager"); err == nil {
		t.Error("leader=manager was accepted")
	}
	if _, err := scaffold.ResolvePreset("manager-engineer:engineer=user"); err == nil {
		t.Error("a session named user was accepted")
	}
}
