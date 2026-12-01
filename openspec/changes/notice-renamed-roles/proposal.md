# Proposal

> 초안, 사용자 검토 전이다. 구현하지 않는다(0.9.0 후보, `.agents/notes/0.9.0-plan.md`).

## Why

`orai role rename dev engineer` 뒤 다른 역할이 `dev`에게서 받은 옛 메시지에 답하면 `unknown or incomplete mailbox: dev`로 실패한다(이슈 #58, 실측). 메시지는 사라지지 않지만, 오류가 새 이름을 알려 주지 않아 사람이나 에이전트가 다시 보낼 대상을 찾아야 한다. `orai todo`·`orai review`의 회신도 같은 경로다.

## What Changes

- `role rename`과 `role remove`가 옛 이름이 어떻게 됐는지(새 이름, 또는 보관 위치)를 기록한다.
- 선언되지 않은 이름으로 보내거나 답하면, 그 기록이 있을 때 "dev는 engineer로 바뀌었다"처럼 알리고 보내지 않는다.
- 하지 않는 것: 새 이름으로 자동 배달, 메시지 파일의 옛 이름 고치기(AMQ 형식).

## Capabilities

### Modified Capabilities

- `role-migration`: 바뀌거나 지운 이름으로 보낼 때의 안내

## Impact

- `internal/runtime/migrate.go`(기록), `internal/mail`·`internal/cli`(보내기 오류). 새 로컬 상태 파일 하나.
