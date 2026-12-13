# Proposal

## Why

#124 (#82 관련): Claude 채널과 Codex notifier는 한 연결에서 ID마다 한 번만 알린다. 대화가 그 알림을 처리하지 못하면(진행 중인 턴에 묻힘, 확인 대화상자, 입력 중) 메시지는 `inbox/new`에 남은 채 다시 알려지지 않고, 사람이 보기 전까지 아무도 모른다. AMQ는 받지 않은 알림을 `re_ring_after`(기본 3분, 0이면 끔) 뒤에 한 번만 다시 울린다(upstream `b69ad15`, #2200).

## What Changes

- 알린 뒤 3분이 지나도 아직 받지 않은(`inbox/new`에 남은) ID는 같은 연결에서 한 번만 다시 알린다. 그 사이에 받으면 다시 알리지 않는다. 두 번째 뒤에는 더 알리지 않는다(같은 연결 안에서). 알림 내용은 그대로 ID만 담는다.
- 다시 알린 것도 알린 기록에 `re_ring: true`로 남겨 `orai trace`의 알림 단계에 보인다.
- 깨우지 않는 메시지(passive)는 혼자 알리지 않으므로 다시 알리지도 않는다.

## Capabilities

### Modified Capabilities

- `notifications`: 받지 않은 알림을 한 번 더 울린다.

## Impact

- 코드: `internal/providers`(다시 알림 판정, 기록), `internal/channel/channel.go`, `internal/providers/providers.go`(Codex notifier), `internal/cli/trace.go`
- 문서: `docs/architecture.md`의 알림 절, `docs/operations.md`
