# Proposal

## Why

역할이 요청을 열어 처리하고도 보낸 쪽에 답하지 않은 채 턴을 끝내면, 보낸 쪽은 끝난 줄 모르고 기다린다(#228). 스킬의 "턴 끝 점검"은 에이전트가 잊으면 그만이고, 이미 연 메시지는 다시 알리지 않는다.

## What Changes

- 역할이 열어 보고 아무 답도 하지 않은 요청이 있으면 턴 끝에 한 번 알리고 턴을 잇는다. 요청마다 한 번뿐이다.
- 실제 Codex와 Claude Code 계약 검사가 이 알림을 본다.

하지 않는 것: 여러 요청에 한꺼번에 답하기(#228의 네 번째 제안), 수락 뒤 멈춘 요청 다시 알리기, 끊긴 턴 깨우기.

## Capabilities

### New Capabilities

없음

### Modified Capabilities

- `role-sessions`: 답하지 않은 요청을 턴 끝에 한 번 알린다
- `codex-contract`, `claude-contract`: 계약 검사가 이 알림을 본다

## Impact

- 코드: `internal/runtime`(Stop hook 처리), `internal/state`, `cmd/orai`의 계약 검사
- 문서: 아키텍처, 운영 안내, 호환성, 이력, 스킬
- hook 명령과 설정은 그대로라 Codex가 신뢰를 다시 묻지 않는다
