## ADDED Requirements

### Requirement: setup은 OpenSpec 스킬을 전역으로 설치한다
`[integrations.openspec]`이 있고 OpenSpec 2.0 이상이 설치돼 있으면, `orai setup`은 `openspec/changes`가 없거나 이 컴퓨터에 OpenSpec 스킬(`~/.claude/skills/openspec`, `~/.agents/skills/openspec`)이 없을 때 `openspec init --tools claude,codex --scope global`을 실행해야 한다(SHALL). 둘 다 있으면 실행하지 않는다. 프로젝트의 스킬 폴더에 이미 있는 OpenSpec 스킬은 지우거나 고치지 않는다(MUST). `orai doctor`는 프로젝트는 준비됐는데 스킬이 없으면 degraded와 `orai setup`을 알려야 한다(SHALL).

#### Scenario: 처음 setup
- **GIVEN** OpenSpec 2.4.1이 설치되고 `openspec/changes`가 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** `--tools claude,codex --scope global`을 포함한 init이 한 번 실행되고 스킬이 사용자 폴더에 생긴다
- **AND** 다시 `orai setup`을 실행하면 init이 실행되지 않는다

#### Scenario: 이 컴퓨터에 스킬이 없다
- **GIVEN** `openspec/changes`가 있고 사용자 폴더에 OpenSpec 스킬이 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `openspec`이 degraded이고 다음 단계가 `orai setup`이다
- **AND** `orai setup`을 실행하면 init이 실행되고 doctor가 healthy다

#### Scenario: 프로젝트에 설치된 OpenSpec 스킬
- **GIVEN** 프로젝트에 `.agents/skills/openspec-propose`가 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 그 스킬의 파일이 그대로 남는다

### Requirement: config.yaml에 Orai lifecycle 동작을 둔다
`[integrations.openspec]`이 있으면 setup은 `openspec/config.yaml` 끝의 Orai 표식 블록에 lifecycle 동작 `orai-report`(`change.apply.completed`, `auto`: Orai 역할 세션일 때만 받은 todo에 완료를 보고)를 두어야 한다(SHALL). 파일이 없으면 테스트 우선 시작 규칙과 블록으로 만든다. 블록 밖의 내용은 바꾸지 않아야 한다(MUST). 블록 밖에 최상위 `lifecycle:`이 있으면 블록을 더하지 않고 그 사실을 알려야 한다(MUST).

#### Scenario: 이미 있는 config.yaml
- **GIVEN** 사용자가 고친 `openspec/config.yaml`에 `lifecycle:`이 없다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 끝에 Orai 블록이 한 번 생기고 블록 밖 내용은 그대로이며, 두 번째 실행은 파일을 바꾸지 않는다

#### Scenario: 프로젝트가 자기 lifecycle을 가진다
- **GIVEN** `openspec/config.yaml`에 최상위 `lifecycle:`이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 파일이 그대로이고 setup 출력이 직접 더하는 법을 알린다

## REMOVED Requirements

### Requirement: setup은 스킬 없이 한 번 init한다
**Reason**: OpenSpec 단계는 OpenSpec 스킬이 맡는다(2026-12-13 결정 1-A, I-2 전역).
**Migration**: 다음 `orai setup`이 이 컴퓨터에 스킬이 없으면 전역으로 설치한다.

### Requirement: config.yaml은 없을 때만 만든다
**Reason**: setup이 Orai lifecycle 표식 블록을 관리한다(S-1 결정).
**Migration**: 다음 `orai setup`이 블록을 더한다. 블록을 원하지 않으면 지우지 말고 프로젝트의 `lifecycle:`을 둔다.
