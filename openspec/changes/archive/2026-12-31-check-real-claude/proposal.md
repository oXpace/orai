# Proposal

## Why

Codex와의 계약은 배포 전에 실제 Codex로 검사하지만 Claude Code는 하지 않아, 바뀐 동작을 사용자가 먼저 만난다. 또 텔레메트리나 기능 플래그를 끈 환경에서는 Claude Code가 새 메시지 알림을 조용히 버리는데, `orai status`는 `준비됨`이라고 한다.

## What Changes

- `mise run compat`이 PATH의 실제 Claude Code를 가짜 모델과 격리한 폴더로 띄워 새 대화, 이어가기, `/clear`, `Esc`, 알림을 검사한다.
- 검사하지 못한 것이 있으면 `NOT CHECKED`로 알리고 `mise run release`가 게시하지 않는다(Codex와 같은 규칙).
- Claude Code가 알림을 버리게 하는 변수가 켜져 있으면 시작 화면, `orai status`, `orai doctor`, `channel_ready` 결과가 변수 이름과 함께 알린다.

하지 않는 것: 사용자의 환경변수 바꾸기, 실제 모델이나 로그인을 쓰는 검사.

## Capabilities

### New Capabilities

- `claude-contract`: 실제 Claude Code에서 역할 세션의 계약 검사

### Modified Capabilities

- `role-sessions`: 알림을 받지 못하는 까닭에 `channel_off`를 더하고 시작 화면에서 경고한다

## Impact

- 코드: `internal/providers`, `internal/channel`, `internal/runtime`, `cmd/orai`의 계약 검사, `mise.toml`
- 문서: 운영 안내, 아키텍처, 호환성, 배포 절차, AGENTS.md, 스킬의 진단 표
- 배포하는 컴퓨터에 Claude Code와 인터넷 연결이 필요하다
