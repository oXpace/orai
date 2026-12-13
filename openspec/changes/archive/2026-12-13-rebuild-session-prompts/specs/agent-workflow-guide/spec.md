## REMOVED Requirements

### Requirement: 스킬 하나가 OpenSpec 전 단계를 안내한다
**Reason**: 사용자 결정(2026-12-13) A "OpenSpec에 맡기기": OpenSpec 단계는 OpenSpec 스킬이 받는다. 스킬 설명이 단계 이름을 담으면 같은 요청에 두 스킬이 함께 걸려 충돌했다.
**Migration**: "Orai 스킬은 OpenSpec 단계 요청을 가로채지 않는다"를 따른다. `workflow.md`의 단계 절은 0.13.0 스킬 재작성까지 남는다.

## ADDED Requirements

### Requirement: Orai 스킬은 OpenSpec 단계 요청을 가로채지 않는다
Orai 스킬은 다른 스킬 없이 OpenSpec의 탐색, 제안, 계획 수정, 구현, 검증, 보관을 수행할 명령과 금지를 담아야 한다(SHALL). Orai 스킬의 description은 OpenSpec과 그 단계 이름을 담지 않아야 한다(MUST): OpenSpec 단계 요청은 OpenSpec 스킬이 받는다. 역할 지침의 Orai 블록은 어떤 스킬이 사용자에게 묻고 기다리라고 해도 역할 세션에서는 Orai 메시지(`question`, `decision`)로 보내고 기다리지 않는다고 알려야 한다(SHALL).

#### Scenario: 단계 요청은 OpenSpec 스킬로 간다
- **WHEN** 생성된 `SKILL.md`의 description을 읽는다
- **THEN** OpenSpec, propose, apply, verify, sync, archive가 없다

#### Scenario: 묻기는 메시지로
- **WHEN** `orai setup`이 쓴 역할 지침의 Orai 블록을 읽는다
- **THEN** 스킬이 묻고 기다리라고 해도 묻지 않고 Orai 메시지로 보낸다는 줄이 있다

#### Scenario: 단계별 절
- **WHEN** 생성된 `workflow.md`를 읽는다
- **THEN** 탐색, 제안, 계획 수정, 구현, 검증, 보관 절이 있고 `openspec-*` 스킬을 읽으라는 지시가 없다

#### Scenario: 안전한 보관
- **WHEN** 생성된 `workflow.md`의 보관 절을 읽는다
- **THEN** 현재 스펙과의 diff 확인과 `--yes` 없는 첫 실행이 `--yes` 실행보다 앞에 있다

## MODIFIED Requirements

### Requirement: 겹치는 외부 지침을 알린다
`orai doctor`와 `orai setup`의 진단은 프로젝트와 사용자 폴더에서 Orai의 안내와 겹치는 다른 도구의 지침(CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, AMQ 스킬)을 찾아 위치와 지우는 방법을 알려야 한다(SHALL). OpenSpec 스킬은 OpenSpec의 것이므로 겹침으로 알리지 않아야 한다(MUST NOT). 그 파일은 대화형 `orai setup`에서 사용자가 항목별로 고르고 진행을 확인했을 때, 또는 `orai setup --apply`로 이름 붙여 골랐을 때만 백업한 뒤 바꿔야 한다(MUST). doctor와 `--apply` 없는 비대화형 setup은 바꾸지 않는다. doctor의 안내는 터미널에서 `orai setup`을 실행하면 정리할 수 있다고 알려야 한다(SHALL).

#### Scenario: 전역 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 `<!-- CODEGRAPH_START -->` 블록이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`이 그 파일과 지우는 방법, 대화형 `orai setup`을 알리고 파일은 그대로다

#### Scenario: OpenSpec 스킬
- **GIVEN** `~/.claude/skills/openspec-propose`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`에 그 폴더가 없다

#### Scenario: 비대화형 setup
- **GIVEN** `~/.claude/skills/amq-cli`가 있다
- **WHEN** 터미널이 아닌 곳에서 `--apply` 없이 `orai setup`을 실행한다
- **THEN** 그 폴더는 그대로다
