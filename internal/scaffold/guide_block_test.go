package scaffold_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/scaffold"
)

// 시나리오: 프리셋 예시 지침 / 역할만 더한다
// A preset writes its example guides once, without any Orai block; a plain role gets
// no guide at all and no `guide` key.
func TestOraiWritesNoBlockIntoRoleGuides(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	for _, name := range []string{"manager", "engineer"} {
		data, err := os.ReadFile(filepath.Join(root, ".agents/roles", name+".md"))
		if err != nil || strings.Contains(string(data), "orai:begin") || strings.Contains(string(data), "{{") || strings.Contains(string(data), "channel_ready") {
			t.Errorf("%s.md: %v\n%s", name, err, data)
		}
	}
	plain := resolvePath(t, t.TempDir())
	actions, err := planRoles(t, plain, "lead=codex", "dev=claude")
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, plain, actions)
	if _, err := os.Stat(filepath.Join(plain, ".agents/roles")); err == nil {
		t.Error("a plain role got a guide")
	}
	if toml, _ := os.ReadFile(filepath.Join(plain, "orai.toml")); strings.Contains(string(toml), "guide = ") {
		t.Errorf("orai.toml names a guide:\n%s", toml)
	}
}

// 시나리오: 예전 블록을 걷어낸다
func TestTheOldGuideBlockIsTakenOutWithABackup(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	path := filepath.Join(root, ".agents/roles/engineer.md")
	m := scaffold.Markers["md"]
	own := "# engineer\n\n## 책임\n\n- 이 프로젝트가 쓴 책임\n"
	after := "## 끝\n\n프로젝트가 블록 뒤에 쓴 절\n"
	os.WriteFile(path, []byte(own+"\n"+m.Begin+"\n이전 버전의 협업 수칙\n"+m.End+"\n\n"+after), 0o644)

	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	action := findAction(actions, path)
	if action == nil || !strings.HasPrefix(action.Description, "Remove the Orai block from") || !action.Backup {
		t.Fatalf("action for the guide = %+v", action)
	}
	if c := scaffold.Diagnose(root); !strings.Contains(c.Reason, ".agents/roles/engineer.md") {
		t.Fatalf("doctor does not name the guide: %+v", c)
	}
	mustApply(t, root, actions)
	if data, _ := os.ReadFile(path); string(data) != own+"\n"+after {
		t.Fatalf("guide =\n%q\nwant\n%q", data, own+"\n"+after)
	}
	if actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch); findAction(actions, path) != nil {
		t.Fatal("the guide is planned again")
	}
	// A guide with only the block at its end keeps what was before it.
	os.WriteFile(path, []byte(own+"\n"+m.Begin+"\nx\n"+m.End+"\n"), 0o644)
	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	if data, _ := os.ReadFile(path); string(data) != own {
		t.Fatalf("guide =\n%q", data)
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

	skill := filepath.Join(root, ".agents/skills/orai/references/roles.md")
	older := strings.Replace(scaffold.Template("skill-roles.md"), "## 기본 흐름", "## 예전 절", 1)
	guide := filepath.Join(root, ".agents/roles/engineer.md")
	data, _ := os.ReadFile(guide)
	olderGuide := string(data) + "\n" + scaffold.Markers["md"].Begin + "\n예전 블록\n" + scaffold.Markers["md"].End + "\n"
	for path, text := range map[string]string{skill: older, guide: olderGuide} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	c := scaffold.Diagnose(root)
	if c.Status != doctor.Degraded || !strings.Contains(c.NextAction, "orai setup") ||
		!strings.Contains(c.Reason, ".agents/skills/orai/references/roles.md") || !strings.Contains(c.Reason, ".agents/roles/engineer.md") {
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
	os.WriteFile(filepath.Join(root, "docs/dev.md"), []byte("# dev\n\n"+scaffold.Markers["md"].Begin+"\nold\n"+scaffold.Markers["md"].End+"\n"), 0o644)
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
