package scaffold_test

import (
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

// 시나리오: 받은 메시지별 턴 끝 표
func TestHandOffHasATurnEndTablePerReceivedMessage(t *testing.T) {
	hand := section(t, "skill-workflow.md", "역할 사이에서")
	mustContain(t, "hand-off", hand,
		"### 받은 메시지별 턴 끝",
		"| 역할 | 받은 메시지 | 이 턴에 할 일 | 보낸 뒤 턴을 끝낼 메시지 |",
		"리더의 todo", "검토 요청", "검토 승인", "수정 요청", "완료 회신",
		"--again <판정-ID>",
	)
	// The engineer's todo row carries the whole step in one turn: accept, design and
	// failing tests committed, then the review request.
	var row string
	for _, line := range strings.Split(hand, "\n") {
		if strings.HasPrefix(line, "| 엔지니어 | 매니저의 todo |") {
			row = line
		}
	}
	if row == "" {
		t.Fatal("no row for an engineer receiving a todo")
	}
	mustContain(t, "engineer todo row", row, "수락", "실패하는 테스트", "커밋", "orai review")
	accept, review := strings.Index(row, "수락"), strings.Index(row, "orai review")
	if accept > review {
		t.Errorf("engineer todo row puts the review before the accept: %s", row)
	}
}

// 시나리오: 한 단계씩 멈추지 않는다
func TestRoleSessionsDoNotStopAfterOneArtifact(t *testing.T) {
	head, _, _ := strings.Cut(scaffold.Template("skill-workflow.md"), "\n## 기록할 곳\n")
	mustContain(t, "workflow head", head, "산출물 하나만 만들고 멈추는 방식은 역할 세션에서 쓰지 않는다", "OpenSpec 2.3.0")
}

// 시나리오: 구현 반복
func TestImplementLoopsUntilDoneOrBlocked(t *testing.T) {
	impl := section(t, "skill-workflow.md", "구현")
	first := strings.TrimSpace(strings.SplitN(strings.TrimSpace(impl), "\n", 2)[0])
	if !strings.Contains(first, "끝나거나 막힐 때까지 이어서") {
		t.Errorf("the implement section does not open with the loop: %q", first)
	}
	mustContain(t, "implement", impl,
		"`sourcePath`", "`openspec instructions apply --change <변경> --json`을 다시 실행해 진행률",
		"다음 task로 간다",
	)
}

// 시나리오: 멈춤 조건과 메시지
func TestImplementPausesOnlyWithAMessage(t *testing.T) {
	impl := section(t, "skill-workflow.md", "구현")
	mustContain(t, "implement pause", impl,
		"### 멈출 때",
		"task가 불명확하다", "설계 문제", "스펙과 tasks 밖", "오류나 막힘", "사람이 멈추라고 한다",
		"--kind question", "--kind decision", "orai todo block <받은-ID>",
		"메시지 없이 멈추지 않는다",
	)
}

// 시나리오: 지킬 것과 보고 틀
func TestImplementHasGuardrailsAndReportFrames(t *testing.T) {
	impl := section(t, "skill-workflow.md", "구현")
	mustContain(t, "implement guardrails", impl,
		"### 지킬 것",
		"끝나거나 막힐 때까지 이어서 한다",
		"조용히 줄이거나 미루거나 단순화해 없애지 않는다",
		"그 동작이 다 구현됐을 때만 `[x]`",
		"### 보고 틀",
		"진행: 7/7", "진행: 4/7", "선택지:", "추천:",
	)
}

// 시나리오: 제안 끝
func TestProposeHandsTheVerifiedPlanToTheNextRole(t *testing.T) {
	propose := section(t, "skill-workflow.md", "제안")
	mustContain(t, "propose", propose,
		"계획만 허락한다",
		"orai todo <매니저>", "--kind decision",
		"보낸 뒤 멈춘다",
		"역할 세션 밖에서는 계획을 보여 준 뒤 멈춘다",
	)
	if strings.Contains(propose, "계획을 보여 준 뒤 멈춘다. 구현은 새 요청") {
		t.Error("propose still stops without sending anything")
	}
}

// 시나리오: 스킬의 요청 닫기
func TestClosingRequestsChecksTheNextMessageBeforeTheTurnEnds(t *testing.T) {
	closing := section(t, "skill.md", "요청 닫기")
	mustContain(t, "skill closing", closing,
		"턴을 끝내기 전에 `orai inbox --open`",
		"받은 요청마다 다음 메시지",
		"수락 회신만 보내고 턴을 끝내지 않는다",
	)
}

// 시나리오: 역할 지침 블록
func TestRoleBlockPointsAtTheTurnEndTable(t *testing.T) {
	block := scaffold.RoleBlock("user")
	mustContain(t, "role block", block, "받은 메시지별 턴 끝", "수락 회신만 보내고 턴을 끝내지 않는다")
	for _, name := range []string{"engineer.md", "manager.md"} {
		mustContain(t, name, scaffold.Template(name), "받은 메시지별 턴 끝")
	}
}

// 시나리오: lifecycle 규칙 / lifecycle이 없는 OpenSpec
func TestLifecycleActionsAreFollowedOnce(t *testing.T) {
	impl := section(t, "skill-workflow.md", "구현")
	mustContain(t, "implement lifecycle", impl,
		"`lifecycle.before`", "편집하기 전에 한 번",
		"`lifecycle.completed`", "`all_done`",
		"`lifecycleError`",
		"다시 실행한 출력의 `lifecycle`은 무시한다",
		"멈췄거나 `blocked`이면 lifecycle을 처리하지 않는다",
		"`suggest`", "`auto`",
		"둘 다 없으면 lifecycle 단계를 건너뛴다",
	)
	archive := section(t, "skill-workflow.md", "보관")
	mustContain(t, "archive lifecycle", archive, "`lifecycle.before`", "`lifecycle.completed`", "`lifecycleError`")
}

// 시나리오: 건너뛴 확인
func TestVerifyNeverScoresASkippedCheckAsPassing(t *testing.T) {
	verify := section(t, "skill-workflow.md", "검증")
	mustContain(t, "verify", verify, "통과로 세지 않는다", "`미검증(<이유>)`", "보관할 준비가 됐다고 하지 않는다")
}

// The notice names every OpenSpec release the workflow text was adapted from.
func TestNoticeNamesTheAdaptedOpenSpecReleases(t *testing.T) {
	mustContain(t, "license notice", scaffold.Template("openspec-license.txt"), "OpenSpec 2.1.1 and 2.3.0")
}
