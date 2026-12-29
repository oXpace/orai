package scaffold_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/scaffold"
)

// section returns the text of a "## <name>" section of a template, up to the next
// "## " heading.
func section(t *testing.T, template, name string) string {
	t.Helper()
	_, text, found := strings.Cut(scaffold.Template(template), "\n## "+name+"\n")
	if !found {
		t.Fatalf("%s has no section %q", template, name)
	}
	text, _, _ = strings.Cut(text, "\n## ")
	return text
}

func mustContain(t *testing.T, where, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("%s lacks %q", where, want)
		}
	}
}

// 시나리오: setup 뒤 스킬 / 짧은 입구
func TestSkillIsAShortEntryWithItsReferences(t *testing.T) {
	var rels []string
	for _, file := range scaffold.SkillFiles {
		rels = append(rels, strings.TrimPrefix(file.Rel, scaffold.SkillDir+"/"))
	}
	want := "SKILL.md references/messages.md references/roles.md references/search.md references/diagnosis.md agents/openai.yaml"
	if got := strings.Join(rels, " "); got != want {
		t.Fatalf("skill files: %s", got)
	}
	skill := scaffold.Template("skill.md")
	if n := strings.Count(skill, "\n"); n > 200 {
		t.Errorf("SKILL.md has %d lines", n)
	}
	headings := regexp.MustCompile(`(?m)^## (.+)$`).FindAllStringSubmatch(skill, -1)
	if len(headings) == 0 || headings[0][1] != "지금 어떤 경우인가" || headings[len(headings)-1][1] != "턴 끝 점검" {
		t.Errorf("sections: %v", headings)
	}
	front, _, _ := strings.Cut(strings.TrimPrefix(skill, "---\n"), "\n---\n")
	description := regexp.MustCompile(`(?m)^description: (.*)$`).FindStringSubmatch(front)
	if description == nil || len(description[1]) > 1024 {
		t.Errorf("description missing or over 1,024 bytes: %v", description)
	}
	mustContain(t, "frontmatter", front, "\nlicense: ", "\ncompatibility: ")
}

// 시나리오: 단계 요청은 OpenSpec 스킬로 간다 / 단계별 절 / 안전한 보관 / 묻기는 메시지로
func TestSkillLeavesOpenSpecStepsToOpenSpec(t *testing.T) {
	description := regexp.MustCompile(`(?m)^description: .*$`).FindString(scaffold.Template("skill.md"))
	for _, word := range []string{"OpenSpec", "propose", "apply", "verify", "sync", "archive"} {
		if strings.Contains(description, word) {
			t.Errorf("description names %q, so it competes with OpenSpec's skills", word)
		}
	}
	for _, file := range scaffold.SkillFiles {
		text := scaffold.Template(file.Template)
		for _, step := range []string{"\n## 탐색\n", "\n## 제안\n", "\n## 구현\n", "\n## 검증\n", "\n## 보관\n"} {
			if strings.Contains(text, step) {
				t.Errorf("%s still carries the OpenSpec step %q", file.Rel, strings.TrimSpace(step))
			}
		}
		if strings.Contains(text, "--json --yes") || strings.Contains(text, "openspec-license") {
			t.Errorf("%s still carries the copied OpenSpec procedure", file.Rel)
		}
	}
	with := section(t, "skill.md", "OpenSpec과 함께")
	mustContain(t, "OpenSpec과 함께", with, "OpenSpec 스킬", "불명확한 점을 묻고", "`question`", "`orai todo block`", "`decision`", "끝나거나 막힐 때까지")
	if rows := strings.Count(with, "\n| ") - 1; rows != 5 {
		t.Errorf("the asking table has %d rows, want 5", rows)
	}
	mustContain(t, "AGENTS block", scaffold.Template("agents-block.md"), "묻고 기다리라고 해도 묻지 않는다", "사용자의 승인이 아니다")
}

// 시나리오: 의사결정 요청
func TestSkillAsksWithoutStopping(t *testing.T) {
	mustContain(t, "묻지 않고 계속하기", section(t, "skill.md", "묻지 않고 계속하기"),
		"decision/<주제>", "질문:", "선택지:", "추천:", "기본값:", "되돌릴 수 있나:", "되돌릴 수 없는 일에는 기본값을 두지 않는다")
}

// 시나리오: 현황을 묻는다 / AGENTS.md 블록 / 스킬의 세션 시작 (add-work-board)
func TestSkillAnswersWhereTheWorkStandsFromTheBoard(t *testing.T) {
	description := regexp.MustCompile(`(?m)^description: .*$`).FindString(scaffold.Template("skill.md"))
	mustContain(t, "description", description, "현재 상황·진행 현황·남은 일을 물었을 때")
	mustContain(t, "지금 어떤 경우인가", section(t, "skill.md", "지금 어떤 경우인가"), `현황·진행·남은 일을 물었다 → "현황"`)
	mustContain(t, "현황", section(t, "skill.md", "현황"), "`orai board`", `"받기"`, "내 차례, 멈춘 것, 진행, 다음 할 일", "`확인 못 함`")
	mustContain(t, "세션 시작", section(t, "skill.md", "세션 시작"), "`channel_ready`", "`orai handoff --show`", "`orai inbox`", "`orai board`")
	_, everyTurn, _ := strings.Cut(scaffold.Template("agents-block.md"), "매 턴 지킨다")
	mustContain(t, "매 턴 지킨다", everyTurn, "현황을 답하기 전에 `orai board`를 본다")
	for _, file := range scaffold.SkillFiles {
		if strings.Contains(scaffold.Template(file.Template), "목록에 나오지 않는다") || strings.Contains(scaffold.Template(file.Template), "목록에는 나오지 않는다") {
			t.Errorf("%s says a decision asked for is not listed as open", file.Rel)
		}
	}
}

// 시나리오: 스킬의 요청 닫기 / 역할 지침 블록
func TestTurnEndChecksTheNextMessage(t *testing.T) {
	mustContain(t, "턴 끝 점검", section(t, "skill.md", "턴 끝 점검"),
		"`orai inbox --open`", "다음 메시지", "보낸 것이 수락뿐인 요청이 없다", "--open --sent")
	mustContain(t, "AGENTS block", scaffold.Template("agents-block.md"), "references/roles.md", "수락 회신만 보내고 턴을 끝내지 않는다")
	for _, name := range []string{"engineer.md", "manager.md"} {
		mustContain(t, name, scaffold.Template(name), "references/roles.md")
	}
}

// 시나리오: todo 흐름 지침 / todo 인계 지침 / 지난 맥락 찾기 / 선행 change / change 없는 todo
func TestMessagesReferenceCarriesTheFormat(t *testing.T) {
	text := scaffold.Template("skill-messages.md")
	mustContain(t, "messages.md", text,
		"`상태: 수락|반려|막힘|완료`", "수락 회신은 선택이다", "첫 진행 메시지가 수락을 겸한다",
		"`change/<이름>`", "`change: <이름> task: 1.2`", "순서 id", "thread가 `change/<이름>`인 메시지만",
		"`x-after", "보관된 뒤", "`todo/<짧은 이름>`", "`todo: <짧은 이름>`")
	mustContain(t, "SKILL.md 보내기", section(t, "skill.md", "보내기"), "orai todo <역할> <change>:<번호>", "시나리오")
}

// 시나리오: 예시 흐름 / 병합·보관 / 제안 끝 / 받은 메시지별 턴 끝 표 / 한 단계씩 멈추지 않는다
func TestRolesReferenceLaysOutTheFlow(t *testing.T) {
	flow := section(t, "skill-roles.md", "예시 흐름")
	mustContain(t, "예시 흐름", flow, "리더", "매니저", "엔지니어", "기술 설계와 테스트 설계", "orai review <매니저> <change>",
		"서브에이전트", "검수", "| 7. 병합·보관 | 매니저 |", "orai send user", "다음 역할에 `orai todo`", "승인 회신이 구현의 시작")
	if strings.Contains(flow, "리더에게 병합할") {
		t.Error("the flow hands the merge to the leader")
	}
	turns := section(t, "skill-roles.md", "받은 메시지별 턴 끝")
	mustContain(t, "턴 끝", turns, "| 역할 | 받은 메시지 | 이 턴에 할 일 | 보낸 뒤 턴을 끝낼 메시지 |",
		"리더의 todo", "검토 요청", "검토 승인", "수정 요청", "완료 회신", "--again <판정-ID>", "산출물 하나만 만들고 멈추지 않는다")
	var row string
	for _, line := range strings.Split(turns, "\n") {
		if strings.HasPrefix(line, "| 엔지니어 | 매니저의 todo |") {
			row = line
		}
	}
	mustContain(t, "engineer todo row", row, "실패하는 테스트", "커밋", "orai review")
	if strings.Contains(row, "수락") {
		t.Errorf("the engineer row still asks for an acceptance first: %s", row)
	}
	if !strings.Contains(scaffold.Template("manager.md"), "직접 기준 브랜치에 병합하고") {
		t.Error("manager guide does not merge")
	}
}

// 시나리오: 구현 반복 / 멈춤 조건과 메시지 / 지킬 것과 보고 틀
func TestRolesReferenceNeverStopsSilently(t *testing.T) {
	stop := section(t, "skill-roles.md", "멈출 때")
	mustContain(t, "멈출 때", stop, "메시지 없이 멈추지 않는다",
		"task가 불명확하다", "설계 문제", "스펙과 tasks 밖", "오류나 막힘", "사람이 멈추라고 한다",
		"`question`", "`decision`", "orai todo block <받은-ID>", "조용히", "진행: 4/7", "선택지:", "추천:")
	mustContain(t, "roles flow", section(t, "skill-roles.md", "예시 흐름"), "끝나거나 막힐 때까지")
}

// 시나리오: 보고 형식 표 / 건너뛴 확인 / 작업 흐름과 AGENTS 블록
func TestRolesReferenceSeparatesVerification(t *testing.T) {
	report := section(t, "skill-roles.md", "보고 형식")
	mustContain(t, "보고 형식", report, "시나리오별 검증", "실행한 명령", "검증하지 못한 범위", "`미검증(<이유>)`", "보관할 준비가 됐다고 하지 않는다")
	for _, name := range []string{"skill-roles.md", "agents-block.md"} {
		mustContain(t, name, scaffold.Template(name), "요구와 동작 계약", "설계·기술 결정과 구현 단계", "실검증·재검증·테스트 보강·버그", "이슈 트래커")
	}
}

// 시나리오: 새 프로젝트의 시작 규칙
func TestStarterKeepsVerificationOutOfTasks(t *testing.T) {
	_, rules, _ := strings.Cut(scaffold.Template("openspec-config.yaml"), "\n  tasks:\n")
	rules, _, _ = strings.Cut(rules, "\noperations:")
	if !strings.Contains(rules, "이슈 트래커") || strings.Contains(rules, "테스트 작성을 첫 작업") {
		t.Fatalf("tasks rules:\n%s", rules)
	}
}

// 시나리오: 새 프로젝트의 작성 규칙
func TestStarterAsksForScopeAndImpact(t *testing.T) {
	_, rules, _ := strings.Cut(scaffold.Template("openspec-config.yaml"), "\nrules:\n")
	rules, _, _ = strings.Cut(rules, "\noperations:")
	mustContain(t, "rules", rules, "하는 것과 하지 않는 것", "누가 쓰는지, 무엇을 유지·변경·제거하는지", "따로 끝났는지 판정")
}

// 시나리오: 규칙을 고친 프로젝트
func TestSetupKeepsTheRulesOfAnExistingConfig(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	const own = "schema: spec-driven\nrules:\n  tasks:\n    - 우리 규칙\n"
	for name, text := range map[string]string{"orai.toml": "schema = 2\nsession = \"t\"\n\n[integrations.openspec]\n", "openspec/config.yaml": own} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	got, err := os.ReadFile(filepath.Join(root, "openspec/config.yaml"))
	if err != nil || !strings.HasPrefix(string(got), own) || strings.Contains(string(got), "proposal") {
		t.Fatalf("%v\n%s", err, got)
	}
}

// 시나리오: change의 일부를 맡았다
func TestRolesCheckOnlyTheirTasks(t *testing.T) {
	mustContain(t, "roles flow", section(t, "skill-roles.md", "예시 흐름"), "맡은 과제만 체크하고 나머지는 미완료로 남긴다")
}

// 시나리오: 코드 그래프 안내 / 텍스트가 기본이다
func TestSkillPointsAtTheCodeGraphAndText(t *testing.T) {
	s := scaffold.Template("skill.md")
	mustContain(t, "SKILL.md", s, "`codegraph_explore`", "--in code")
	mustContain(t, "search.md", scaffold.Template("skill-search.md"), "--json")
}

// 시나리오: 0.12로 만든 프로젝트 / 사용자가 만든 같은 이름의 파일
func TestSetupRetiresTheOldWorkflowReference(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	old := filepath.Join(root, scaffold.SkillDir, "references", "workflow.md")
	notice := filepath.Join(root, scaffold.SkillDir, "references", "openspec-license.txt")
	os.WriteFile(old, []byte(scaffold.Generated+" -->\n# 스펙과 테스트로 일하기\n"), 0o644)
	os.WriteFile(notice, []byte("MIT License "+scaffold.Generated+" -->\n"), 0o644)
	if c := scaffold.Diagnose(root); !strings.Contains(c.Reason, "references/workflow.md") {
		t.Fatalf("doctor does not report the retired file: %+v", c)
	}
	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	for _, path := range []string{old, notice} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s is still there", path)
		}
	}
	moved, _ := filepath.Glob(filepath.Join(root, ".orai", "backups", "*", "files", "*", "skills", "orai", "references", "workflow.md"))
	all, _ := filepath.Glob(filepath.Join(root, ".orai", "backups", "*", "manifest.json"))
	found := false
	for _, m := range all {
		data, _ := os.ReadFile(m)
		found = found || strings.Contains(string(data), "references/workflow.md")
	}
	if !found {
		t.Fatalf("no backup run records the move (%v)", moved)
	}

	// A file of the same name without the mark is the user's.
	os.WriteFile(old, []byte("the user's own notes\n"), 0o644)
	actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	if data, _ := os.ReadFile(old); string(data) != "the user's own notes\n" {
		t.Fatalf("the user's file changed: %q", data)
	}
}

// 시나리오: 이미 있는 config.yaml / 프로젝트가 자기 lifecycle을 가진다
func TestOpenSpecConfigGetsTheLifecycleBlock(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	path := filepath.Join(root, scaffold.OpenSpecConfig)
	own := "schema: spec-driven\n\n# 프로젝트가 고친 줄\ncontext: |\n  우리 규칙\n"
	os.WriteFile(path, []byte(own), 0o644)
	for i := 0; i < 2; i++ {
		actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
		mustApply(t, root, actions)
	}
	data, _ := os.ReadFile(path)
	text := string(data)
	if !strings.HasPrefix(text, own) || strings.Count(text, scaffold.Markers["hash"].End) != 1 ||
		!strings.Contains(text, "orai-report") || !strings.Contains(text, "change.apply.completed") {
		t.Fatalf("config.yaml:\n%s", text)
	}

	theirs := "schema: spec-driven\nlifecycle:\n  actions: {}\n  triggers: []\n"
	os.WriteFile(path, []byte(theirs), 0o644)
	actions, notes, err := scaffold.Plan(root, scaffold.Options{})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, root, actions)
	if data, _ := os.ReadFile(path); string(data) != theirs {
		t.Fatalf("a project lifecycle was changed:\n%s", data)
	}
	if !strings.Contains(strings.Join(notes, "\n"), "declares its own lifecycle") {
		t.Fatalf("notes: %v", notes)
	}
}

// 시나리오: OpenSpec이 블록 안에 쓴 설정
// OpenSpec adds a setting after the last top-level key, which is the block's lifecycle.
// Setup and uninstall take such keys out of the block instead of dropping them.
func TestSettingsOpenSpecWroteInsideTheBlockSurvive(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	path := filepath.Join(root, scaffold.OpenSpecConfig)
	clean, _ := os.ReadFile(path)
	end := scaffold.Markers["hash"].End + "\n"
	extra := "skillsScope: project\n\n# cloud files\ngithubCopilot:\n  cloudAgent: false\n"
	os.WriteFile(path, []byte(strings.Replace(string(clean), end, extra+end, 1)), 0o644)

	want := string(clean) + "\n" + extra
	for i := 0; i < 2; i++ {
		actions, _ = mustPlan(t, root, "minimal", scaffold.DefaultBranch)
		mustApply(t, root, actions)
		if data, _ := os.ReadFile(path); string(data) != want {
			t.Fatalf("run %d:\n%s", i+1, data)
		}
	}
	for _, action := range actions {
		if action.Path == path {
			t.Fatalf("the second run still changes config.yaml: %s", action.Description)
		}
	}

	// A block that kept only OpenSpec's settings, as `openspec preset extract` leaves it.
	begin := scaffold.Markers["hash"].Begin + "\n"
	only := "context: |\n  규칙\n\n" + begin + extra + end + "\n# 뒤의 줄\n"
	if got := scaffold.FreeOpenSpecKeys(only); got != "context: |\n  규칙\n\n"+begin+end+"\n"+extra+"\n# 뒤의 줄\n" {
		t.Fatalf("got:\n%s", got)
	}
	for _, same := range []string{string(clean), "schema: spec-driven\n", begin + "skillsScope: project\n"} {
		if got := scaffold.FreeOpenSpecKeys(same); got != same {
			t.Fatalf("changed %q to %q", same, got)
		}
	}
}

// 시나리오: 스킬의 서명 안내
func TestSkillSignsIssuesAndPRsWithTheRole(t *testing.T) {
	mustContain(t, "보내기", section(t, "skill.md", "보내기"), "이슈·PR·댓글", "`— <역할> (Orai)`")
}
