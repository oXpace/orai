# Proposal

## Why

#130: `orai trace <ID>`가 메시지를 찾지 못하면 종료 코드 3과 "찾지 못함"만 보인다. 어느 메일함과 폴더를 봤는지 모르면 "찾지 못함"을 "보낸 적 없음"으로 읽기 쉽다(원칙 4). 다른 프로젝트 폴더에서 실행했거나 역할 이름이 바뀐 경우가 특히 그렇다. AMQ도 같은 이유로 못 찾은 trace에 찾아본 메일함을 붙였다(upstream `0ae9cd9`, #2109).

## What Changes

- 메시지를 찾지 못했거나 일부를 확인하지 못했을 때, 찾아본 메일함 루트와 메일함(handle) 목록, 폴더(`outbox/sent`, `inbox/new`, `inbox/cur`, `dlq/new`, `dlq/cur`, 수신 영수증)를 사람이 읽는 출력과 JSON(`searched`)에 함께 보인다.
- 찾은 경우의 출력과 종료 코드는 바꾸지 않는다.

## Capabilities

### Modified Capabilities

- `message-trace`: 찾지 못한 결과에 찾아본 곳을 붙인다.

## Impact

- 코드: `internal/mail/trace.go`, `internal/cli/trace.go`
- 문서: `orai trace --help`, 생성 스킬 `references/diagnosis.md`
