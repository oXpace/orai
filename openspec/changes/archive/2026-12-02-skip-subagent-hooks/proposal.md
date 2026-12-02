# Proposal

## Why

provider 설정으로 넘긴 hook은 서브에이전트 안에서도 실행된다(Claude Code: "Hooks from settings files ... also run inside subagents"). 서브에이전트에서 온 SessionStart hook은 역할 세션의 신원과 관계가 없는데, `_capture`가 이를 역할 세션의 hook으로 보고 cwd 불일치로 실패하거나(#73에서 사용자가 서브에이전트에서 났다고 확인), 같은 ID면 기록된 transcript를 서브에이전트의 것으로 바꿀 수 있다. 두 provider 모두 서브에이전트에서만 hook을 끄는 설정은 없다.

## What Changes

- hook 입력에 `agent_id`(Claude Code가 서브에이전트·팀원 안의 hook에 넣는 필드)가 있으면 `_capture`는 아무것도 하지 않고 성공한다.
- 기록된 ID와 같은 ID로 온 hook은 이미 기록된 transcript를 바꾸지 않는다(Codex는 서브에이전트 hook에 부모 세션 ID를 넣는다).
- 하지 않는 것: provider 전역 설정 변경, 서브에이전트 정의 파일 생성.

## Capabilities

### Modified Capabilities

- `role-sessions`: 신원 캡처가 서브에이전트 hook을 무시

## Impact

- `internal/runtime/runtime.go`(`Capture`), `docs/architecture.md`의 신원 캡처 설명.
