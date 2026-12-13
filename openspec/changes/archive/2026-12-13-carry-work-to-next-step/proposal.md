# Proposal

## Why

역할 세션이 받은 일을 수락만 하고 턴을 끝내거나, 계획을 쓴 뒤 아무에게도 보내지 않고 멈춰 흐름이 끊긴다(`.agents/notes/handoff-stall-analysis.md`). OpenSpec 스킬은 사람이 매 단계를 불러 주고 스킬이 "끝나거나 막힐 때까지 이어서"와 다음 명령을 말하는데, Orai는 다음 단계를 다른 역할의 메시지가 깨워야 시작된다. 0.7.0에서 OpenSpec 스킬을 줄여 옮길 때 반복 지시, 멈춤 조건, 단계 끝 handoff가 빠졌고, 0.10.0부터 수락 회신은 아무도 깨우지 않아 수락만 하고 끝내면 다시 시작할 신호가 없다.

## What Changes

- 작업 흐름 참조 문서(`references/workflow.md`)에 역할×받은 메시지마다 "이 턴에 어디까지 하고 무엇을 보낸 뒤 끝내나" 표를 둔다.
- 구현 절을 OpenSpec 2.3.0 apply 원문 구조로 다시 쓴다: 끝나거나 막힐 때까지 task를 이어서 구현하는 반복, 멈춤 조건 5개, 지킬 것 목록, 완료·멈춤 보고 틀. 원문의 "묻고 기다린다"는 역할 세션에서 Orai 메시지(question, decision, `orai todo block`)로 바꾼다.
- 제안 절의 "계획을 보여 준 뒤 멈춘다"를 역할 세션에서는 다음 역할에게 `orai todo`를(승인이 필요하면 리더에게 `decision`을) 보낸 뒤 멈추는 것으로 바꾼다. 한 번에 산출물 하나 만들고 멈추는 방식은 역할 세션에서 쓰지 않는다고 적는다.
- 턴 종료 조건: 턴을 끝내기 전에 받은 요청마다 다음 메시지(검토 요청, 완료, 막힘, 질문, 결정 요청)를 보냈는지 `orai inbox --open`으로 확인하고, 수락은 단독 회신으로 끝내지 않는다. 역할 세션 시작 프롬프트와 스킬의 "요청 닫기" 절에 넣는다.
- `openspec instructions apply|archive --json`의 `lifecycle` 필드가 있으면 따른다: `before`는 편집 전에 한 번, `completed`는 끝났을 때 한 번, 멈춤·blocked에서는 하지 않는다.
- 검증 절에 "실행하지 않은 확인은 통과로 세지 않는다"를 OpenSpec verify 원문대로 옮긴다.
- 옮긴 원천 표기를 OpenSpec 2.3.0으로 갱신한다(고지 파일, 호환성 문서, 이력).

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `agent-workflow-guide`: 받은 메시지별 턴 끝 표, 구현 반복과 멈춤 조건, 제안 뒤 handoff, 턴 종료 확인, lifecycle 따르기, 건너뛴 확인의 미검증 표기 요구를 더한다.
- `role-sessions`: 역할 세션 시작 프롬프트가 턴 종료 조건을 알리는 요구를 더한다.

## Impact

- 템플릿: `internal/scaffold/templates/skill-workflow.md`, `skill.md`, `role-block.md`, `engineer.md`, `manager.md`, `openspec-license.txt`
- 코드: `internal/runtime/runtime.go`의 `Kickoff`(시작·재개 프롬프트 문구)
- 생성 파일: 이 저장소의 `.agents/skills/orai/`, 역할 지침의 Orai 블록(`orai setup --no-tools`로 갱신)
- 문서: `docs/compatibility.md`, `docs/history.md`
- 기존 프로젝트는 `orai setup`으로 스킬과 역할 지침 블록이 갱신된다. 역할 지침의 블록 밖(`engineer.md`, `manager.md`의 예시)은 새 프로젝트에만 반영된다.
