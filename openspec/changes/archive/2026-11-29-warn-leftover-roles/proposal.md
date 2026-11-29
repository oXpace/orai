# Proposal

## Why

역할 이름을 바꾸거나 지우면 예전 이름의 메일함(받지 않은 메시지 포함), 저장된 대화, 지침 파일이 남는데 아무도 알려 주지 않는다. 남은 메시지에 할 일이 있을 수 있다. 사용자가 0.7.0에는 경고만, 옮기기와 지우기는 0.8로 나누기로 했다(2026-11-29).

## What Changes

- `orai doctor`가 선언에 없는 역할의 메일함(받지 않은 메시지 수와 폴더), 저장된 대화, `.agents/roles/`의 지침을 `roles.leftover`로 알린다.
- 아무것도 지우지 않는다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `role-sessions`: 선언에서 빠진 역할의 흔적 진단

## Impact

- 코드: `internal/runtime`. 문서: operations.
