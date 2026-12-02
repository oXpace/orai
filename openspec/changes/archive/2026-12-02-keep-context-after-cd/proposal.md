# Proposal

## Why

`Capture`는 hook 입력의 `cwd`가 역할 worktree와 다르면 source와 상관없이 거부한다. Claude Code의 `cwd`는 Bash `cd`를 따라가므로, 세션이 다른 폴더로 옮긴 뒤 compact하면 hook이 실패하고 역할 문맥이 다시 들어가지 않는다(이슈 #73). compact와 resume은 이미 기록된 같은 세션 ID로 온다.

## What Changes

- hook의 세션 ID가 기록된 ID와 같으면 cwd를 보지 않고 상태를 갱신하고 문맥을 다시 넣는다.
- 첫 캡처와 clear로 ID를 바꿀 때는 지금처럼 cwd가 역할 작업 폴더와 같아야 한다.
- 하지 않는 것: `CLAUDE_PROJECT_DIR` 같은 provider 전용 신호, 복구 문맥 문구 변경.

## Capabilities

### Modified Capabilities

- `role-sessions`: 신원 캡처의 cwd 조건

## Impact

- `internal/runtime/runtime.go`(`Capture`), `docs/architecture.md`의 신원 캡처 설명.
