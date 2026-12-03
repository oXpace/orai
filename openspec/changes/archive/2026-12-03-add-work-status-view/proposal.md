# Proposal

## Why

작업을 change와 메일로 맡기면(`assign-work-with-changes`) 진행 상태가 역할 worktree마다 흩어진다. 병합 전의 task 체크는 프로젝트 폴더의 `openspec list`에 보이지 않아, 누가 어느 change를 어디까지 했는지 worktree를 하나씩 열거나 메일을 짜 맞춰야 한다.

## What Changes

- `orai status`와 `orai status <역할>`의 항목표에 `작업` 항목을 더해, 그 역할 worktree에서 진행 중인 change의 이름과 task 진행률을 보인다. `--json`에는 `changes` 필드를 더한다.
- 읽기 전용이다. 상태를 바꾸지 않고 다른 역할의 메일을 읽지 않는다.
- 하지 않는 것: 새 명령, `x-after` 의존 표시, 배정 저장, 임대, 다른 역할의 메일 본문 읽기.

## Capabilities

### New Capabilities

- `work-status`: 역할별 change 진행의 읽기 전용 현황

### Modified Capabilities

(없음)

## Impact

- `internal/cli`(status), `internal/openspec`(목록 읽기), `orai status --json`에 필드 추가(호환 계약은 필드 추가만), 도움말·`docs/operations.md`·스킬 안내.
