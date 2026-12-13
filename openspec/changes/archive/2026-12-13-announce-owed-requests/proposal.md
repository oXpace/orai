# Proposal

## Why

`/clear`나 compact 뒤 역할은 이미 읽었지만 답하지 않은 요청을 잊는다(#78이 이 경로로 생겼다). SessionStart 문맥은 받지 않은 메시지 수만 알린다. AMQ는 0.210.0부터 startup·resume·clear·compact 안내에 답할 요청 명령을 한 줄 넣고, 메일함을 읽지 못하면 0건이 아니라 오류로 알린다.

## What Changes

- 재개 문맥(`RecoveryContext`)과 clear 문맥(`ClearContext`)에 받은 열린 요청이 있으면 `답할 요청 N건: orai inbox --open`을 붙인다. 10건 이상이면 오래된 것을 정리하는 명령을 함께 알린다.
- 열린 요청을 읽지 못하면 0건으로 두지 않고 `답할 요청을 확인하지 못함: <이유> (orai inbox --open)`을 붙인다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `role-sessions`: 세션 문맥이 답할 요청 수를 알린다.

## Impact

- 코드: `internal/runtime/runtime.go`(`RecoveryContext`, `ClearContext`)
- 문서: `docs/operations.md`
