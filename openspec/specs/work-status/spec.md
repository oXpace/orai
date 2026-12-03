# work-status Specification

## Purpose

역할 worktree에 흩어진 change의 진행을 메일 경계를 넘지 않고 `orai status` 한 곳에서 읽게 한다.

## Requirements

### Requirement: 역할 상태에 change 진행을 보여 준다
`orai status`와 `orai status <역할>`은 역할 worktree에서 진행 중인 change마다 이름과 완료한 task 수/전체 task 수를 `작업` 항목으로 보여 줘야 하고, `--json`에는 같은 값을 `changes` 필드로 넣어야 한다(SHALL). 이 명령은 상태를 바꾸거나 다른 역할의 메일을 읽지 않아야 한다(MUST).

#### Scenario: 병합 전 진행
- **GIVEN** 역할 worktree에서만 change `add-x`의 task 다섯 개 가운데 두 개를 체크했다
- **WHEN** 프로젝트 폴더에서 `orai status <역할>`을 실행한다
- **THEN** `작업` 항목에 `add-x 2/5`가 나온다

#### Scenario: JSON
- **GIVEN** 같은 역할 worktree
- **WHEN** `orai status --json`을 실행한다
- **THEN** 그 역할의 `changes`에 `{"name":"add-x","completed":2,"total":5}`가 있고 기존 필드는 그대로다

### Requirement: 진행을 읽지 못하면 빈 것으로 보이지 않는다
진행률을 읽지 못하면(OpenSpec이 없거나 실패하거나 시간을 넘김) `작업` 항목에 확인하지 못했다는 것과 이유를 보이고 JSON에 `changes_error`를 넣어야 한다(MUST). 진행 중인 change가 없을 때만 빈 값(`-`)으로 보인다.

#### Scenario: OpenSpec 실패
- **GIVEN** 역할 worktree에서 `openspec list --json`이 실패한다
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** `작업` 항목이 `확인 못 함`과 이유를 보이고 종료 코드는 바뀌지 않는다
