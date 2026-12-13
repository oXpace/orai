package scaffold_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/scaffold"
)

// 시나리오: 역할 지침
func TestRoleGuidesSayWhoAssignsChanges(t *testing.T) {
	for name, want := range map[string]string{
		"manager.md":  "change를 맡기는 일은 이 역할이 한다",
		"engineer.md": "change는 `{{manager}}` 역할에게서 받는다",
		"role.md":     "(change를 다른 역할에 맡기는지, 누구에게서 받는지)",
	} {
		if !strings.Contains(scaffold.Template(name), want) {
			t.Errorf("%s lacks %q", name, want)
		}
	}
}

// 시나리오: 리더는 기본으로 사용자다 / 리더를 역할로 바꾼다
func TestManagerEngineerPresetNamesTheLeader(t *testing.T) {
	for preset, leader := range map[string]string{"manager-engineer": "user", "manager-engineer:leader=lead": "lead"} {
		root := t.TempDir()
		opts := scaffold.Options{Preset: preset}
		if leader == "lead" {
			opts.Roles = []scaffold.RoleSpec{{Name: "lead", Provider: "codex"}}
		}
		actions, _, err := scaffold.Plan(root, opts)
		if err != nil {
			t.Fatal(err)
		}
		if err := scaffold.Apply(root, actions, nil); err != nil {
			t.Fatal(err)
		}
		toml, _ := os.ReadFile(filepath.Join(root, "orai.toml"))
		data, err := os.ReadFile(filepath.Join(root, ".agents/roles/manager.md"))
		if err != nil || !strings.Contains(string(toml), "leader = \""+leader+"\"") ||
			!strings.Contains(string(data), "리더는 `"+leader+"`다") || strings.Contains(string(data), "{{") {
			t.Errorf("%s: orai.toml\n%s\nmanager guide: %v\n%s", preset, toml, err, data)
		}
	}
}

// 시나리오: 리더를 바꾼다
func TestChangingTheLeaderUpdatesTheGuideBlocks(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	guide := filepath.Join(root, ".agents/roles/engineer.md")
	own := "# engineer\n\n프로젝트가 쓴 내용\n\n"
	data, _ := os.ReadFile(guide)
	text := own + string(data)[strings.Index(string(data), scaffold.Markers["md"].Begin):]
	os.WriteFile(guide, []byte(text), 0o644)
	config := filepath.Join(root, "orai.toml")
	toml, _ := os.ReadFile(config)
	os.WriteFile(config, []byte(strings.Replace(string(toml), "leader = \"user\"", "leader = \"engineer\"", 1)), 0o644)
	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	data, _ = os.ReadFile(guide)
	if !strings.HasPrefix(string(data), own) || !strings.Contains(string(data), "리더는 `engineer`다") || strings.Contains(string(data), "리더는 `user`다") {
		t.Fatalf("guide:\n%s", data)
	}
}

// 시나리오: leader가 없는 기존 프로젝트
func TestNoLeaderKeyMeansNoLeaderLine(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "manager-engineer", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	config := filepath.Join(root, "orai.toml")
	toml, _ := os.ReadFile(config)
	lines := strings.Split(string(toml), "\n")
	var kept []string
	for _, line := range lines {
		if !strings.HasPrefix(line, "leader = ") {
			kept = append(kept, line)
		}
	}
	os.WriteFile(config, []byte(strings.Join(kept, "\n")), 0o644)
	// A 0.8 manager guide names the leader in its own text.
	guide := filepath.Join(root, ".agents/roles/manager.md")
	data, _ := os.ReadFile(guide)
	os.WriteFile(guide, []byte(strings.Replace(string(data), "리더가 change로", "리더(`lead`)가 change로", 1)), 0o644)
	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	data, _ = os.ReadFile(guide)
	if strings.Contains(string(data), "리더는 `") || !strings.Contains(string(data), "리더(`lead`)") {
		t.Fatalf("guide:\n%s", data)
	}
	if c := scaffold.Diagnose(root); !strings.Contains(c.NextAction, "leader = ") {
		t.Fatalf("doctor does not suggest the key: %+v", c)
	}
}

// 시나리오: 생성된 스킬 (job)
func TestSkillExplainsJobs(t *testing.T) {
	skill := scaffold.Template("skill.md")
	for _, want := range []string{"orai job run <mise task>", "앞 job이 끝날 때까지 기다린다", "백그라운드로 돌린다", "orai job show <ID>"} {
		if !strings.Contains(skill, want) {
			t.Errorf("skill lacks %q", want)
		}
	}
}
