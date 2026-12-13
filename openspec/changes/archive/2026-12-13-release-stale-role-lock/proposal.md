# Proposal

## Why

#141: Pockets에서 Codex 역할 pm을 끝낸 같은 터미널에서 `orai pm`이 "already running; use its existing terminal"로 막혔다. Orai는 역할 잠금 fd를 provider에 넘겼고(`ExtraFiles`), pm 세션이 띄운 Codex 공유 app-server 데몬(부모 1)이 그 fd를 물려받아 세션이 끝난 뒤에도 쥐고 있었다. 기록된 상태는 `stopped`였다. 메시지는 다음 행동을 알려 주지 않았다.

## What Changes

- 잠금은 실행한 orai가 쥐고 provider를 기다린다. provider에 넘기지 않는다.
- 끝난 실행(`status: stopped`)인데 잠금이 쥐어져 있으면 낡은 잠금으로 본다: 잠금 파일을 바꿔 새로 잡고, status·doctor는 실행 중으로 보지 않는다.
- 실행 중으로 막을 때 orai pid와 터미널이 없으면 그 프로세스를 끝내라는 안내를 보인다.

## Capabilities

### Modified Capabilities

- `role-sessions`: 역할 잠금

## Impact

- 코드: `internal/state/state.go`, `internal/runtime/runtime.go`
- 문서: `docs/architecture.md`
