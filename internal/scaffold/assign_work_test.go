package scaffold_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/scaffold"
)

// 시나리오: todo 인계 지침 / 지난 맥락 찾기 / 선행 change
func TestWorkflowAssignsWorkByChangeThread(t *testing.T) {
	_, section, found := strings.Cut(scaffold.Template("skill-workflow.md"), "\n## 역할 사이에서\n")
	if !found {
		t.Fatal("no hand-off section")
	}
	for _, want := range []string{
		"orai todo <역할> <이름>:<번호>",
		"`change: <이름> task: 1.2`",
		"순서 id",
		"thread가 `change/<이름>`인 메시지만",
		"`x-after`",
		"보관된 뒤",
		"시나리오만",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("hand-off lacks %q", want)
		}
	}
}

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

// 시나리오: 기본 흐름 / todo 흐름 지침 / change 없는 todo / 의사결정 요청
func TestWorkflowLaysOutTheLeaderManagerEngineerFlow(t *testing.T) {
	_, section, _ := strings.Cut(scaffold.Template("skill-workflow.md"), "\n## 역할 사이에서\n")
	for _, want := range []string{
		"리더", "매니저", "엔지니어", "사용자 메일함 `user`",
		"기술 설계와 테스트 설계", "orai review <매니저> <이름>", "서브에이전트", "검수",
		"`상태: 수락`", "`상태: 반려`", "`상태: 막힘`", "`상태: 완료`",
		"`todo/<짧은 이름>`", "`todo: <짧은 이름>`",
		"--kind decision --thread decision/<주제>", "선택지, 추천과 근거", "orai send user",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("hand-off lacks %q", want)
		}
	}
}

// 시나리오: 리더는 기본으로 사용자다 / 리더를 역할로 바꾼다
func TestManagerEngineerPresetNamesTheLeader(t *testing.T) {
	for preset, leader := range map[string]string{"manager-engineer": "`user`", "manager-engineer:leader=lead": "`lead`"} {
		root := t.TempDir()
		actions, _, err := scaffold.Plan(root, scaffold.Options{Preset: preset})
		if err != nil {
			t.Fatal(err)
		}
		if err := scaffold.Apply(root, actions, nil); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(root, ".agents/roles/manager.md"))
		if err != nil || !strings.Contains(string(data), "리더("+leader+")") || strings.Contains(string(data), "{{") {
			t.Errorf("%s: manager guide: %v\n%s", preset, err, data)
		}
	}
}

// 시나리오: 병합·보관 (각 역할이 직접 한다, 2026-11-29 사용자 결정)
func TestWorkflowHasTheManagerMergeAndArchive(t *testing.T) {
	_, section, _ := strings.Cut(scaffold.Template("skill-workflow.md"), "\n## 역할 사이에서\n")
	if !strings.Contains(section, "| 8. 병합·보관 | 매니저 |") || strings.Contains(section, "리더에게 병합할") {
		t.Error("hand-off does not give merge and archive to the manager")
	}
	if !strings.Contains(scaffold.Template("manager.md"), "직접 기준 브랜치에 병합하고") {
		t.Error("manager guide does not merge")
	}
}

// 시나리오: 생성된 스킬 (job)
func TestSkillExplainsJobs(t *testing.T) {
	skill := scaffold.Template("skill.md")
	for _, want := range []string{"orai job run <task>", "끝날 때까지 기다린다", "백그라운드 실행", "orai job show <job-ID>"} {
		if !strings.Contains(skill, want) {
			t.Errorf("skill lacks %q", want)
		}
	}
}
