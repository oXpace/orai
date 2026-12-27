# Proposal

## Why

역할이 todo A를 하다가 검토 요청 B를 먼저 처리하면, B에 판정을 보낸 뒤 새 메시지가 없어 A로 돌아가지 못할 수 있다(#193). A와 다음 행동은 메일함과 `orai handoff`에 이미 남길 수 있지만 다시 보여 주는 때가 없다.

## What Changes

- `orai todo done|reject|block`과 `orai review approve|changes`가 보낸 결과 뒤에 남은 열린 요청과 열린 인계를 붙인다.
- `orai board`의 `내 차례`에 내 열린 인계를 더한다.
- 역할 스킬에 멈춘 일을 `orai handoff --work`로 남기고 돌아오는 법을 적는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `work-actions`: 회신 뒤 남은 일 표시
- `work-board`: `내 차례`의 인계
- `agent-workflow-guide`: 멈춘 일을 남기고 돌아오는 안내

## Impact

- 코드: `internal/work/handoff.go`, `internal/board`, `internal/cli`
- `orai board --json`의 `mine.handoffs`가 더해진다. 새 명령과 새 상태 파일은 없다
- 문서: `docs/operations.md`, `orai todo --help`, `orai board --help`, 역할 스킬
