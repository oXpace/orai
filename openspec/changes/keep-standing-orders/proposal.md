# Proposal

## Why

#128: `orai inbox --close`의 조건 정리와 `--settle`은 라벨을 보지 않고 대상을 고른다. 사람이 오래 지켜야 할 지시(AMQ 라벨 `pinned`, `standing-order`)를 todo로 보냈다면 "14일 넘은 요청 정리" 한 번에 닫혀 목록에서 사라진다. 철회(`standing-order-withdrawn`)가 사라지면 옛 지시가 다시 최신처럼 보인다. AMQ는 이 라벨 메시지와 그 철회를 정리에서 빼고, 지시 원문은 바꾸지 않은 채 상태만 파생한다(upstream `389088c` #1984, `4dde99c` #2125). #118의 인계 기록(라벨 `handoff`)도 같은 규칙을 따라야 한다.

## What Changes

- 라벨 `pinned`, `standing-order`, `standing-order-withdrawn`, `handoff`가 붙은 요청은 조건으로 고르는 `--close`와 `--settle`에서 빠진다. 미리 보기와 결과에 뺀 건수와 ID로 닫는 법을 알린다.
- 요청자의 `settled-through` 표식도 이 라벨 요청은 닫지 않는다.
- ID를 직접 준 `--close <ID>`는 그대로 닫는다(사람이 고른 것).
- 열린 요청 JSON에 `labels`를 싣는다.

## Capabilities

### Modified Capabilities

- `message-commands`: 고정 지시와 인계 기록은 일괄 정리에서 빠진다.

## Impact

- 코드: `internal/work/work.go`(`Request.Labels`, 보존 라벨, settle 판정), `internal/work/followup.go`(`SettlePlan`), `internal/cli/work.go`(조건 닫기)
- 문서: `docs/operations.md`, 생성 스킬의 "요청 닫기"
