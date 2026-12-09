# work-status Specification

## Purpose

역할 worktree에 흩어진 change의 진행을 메일 경계를 넘지 않고 `orai status` 한 곳에서 읽게 한다.

## Requirements

### Requirement: 역할 상태에 change 진행을 보여 준다
`orai status`와 `orai status <역할>`은 역할 worktree에서 진행 중인 change의 진행을 `작업` 항목으로 보여 줘야 하고, `--json`에는 change마다 이름과 완료한 task 수/전체 task 수를 `changes` 필드로 넣어야 한다(SHALL). 글 출력의 `작업` 항목은 change 수와 남은 task 수, 남은 task가 많은 change 셋(이름과 완료/전체)을 보이고, 앞에서 보인 역할과 같은 worktree를 쓰는 역할은 그 역할과 같다고만 보여야 한다(SHALL). `orai status --changes`는 change마다 이름과 완료/전체를 모두 보인다. 이 명령은 상태를 바꾸거나 다른 역할의 메일을 읽지 않아야 한다(MUST).

#### Scenario: 병합 전 진행
- **GIVEN** 역할 worktree에서만 change `add-x`의 task 다섯 개 가운데 두 개를 체크했고, `fix-y`는 셋 가운데 하나도 체크하지 않았다
- **WHEN** 프로젝트 폴더에서 `orai status <역할>`을 실행한다
- **THEN** `작업` 항목에 `변경 2개 · 남은 과제 6개 (add-x 2/5 · fix-y 0/3)`가 나온다

#### Scenario: 활성 change가 많다
- **GIVEN** 같은 worktree를 쓰는 두 역할과 진행 중인 change 다섯 개(그중 하나는 `0/0`)
- **WHEN** `orai status`를 실행한다
- **THEN** 요약은 한 번만 나오고 남은 task가 많은 셋과 나머지 수, `orai status --changes`가 나오며, 다른 역할은 `<역할> 역할과 같음`이다

#### Scenario: 전체 목록
- **WHEN** `orai status --changes`를 실행한다
- **THEN** `0/0`을 포함한 모든 change가 이름과 완료/전체로 나온다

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
