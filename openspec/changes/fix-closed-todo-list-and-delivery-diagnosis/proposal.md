# Proposal

## Why

`orai inbox --settle`(대체 포함)나 `--close`로 정리한 요청이 `orai todo list`에는 열린 것으로 남아 `orai inbox --open`과 어긋난다(#188). 또 역할이 실행 중인데 알림을 받을 수 없을 때 `orai status`는 `준비 안 됨`만 보이고, doctor와 보내는 명령은 아무 말도 하지 않아 메시지가 멈춘 까닭을 찾기 어렵다(#182).

## What Changes

- `orai todo list`는 요청자가 정리하거나 대체한 todo와 `--close`로 표시한 todo를 기본 목록에서 뺀다. `--all`은 `대체됨 → <새 ID>`, `정리됨`, `닫음`으로 구분한다.
- SessionStart hook이 신원 기록을 거부하면 까닭을 역할별 hook 기록에 남긴다.
- `orai status`는 알림이 준비되지 않은 까닭을 보이고, `--json`에 `not_ready`를 더한다.
- `orai doctor`는 실행한 지 1분이 지나도 준비되지 않은 역할을 degraded로 알리고 다음 행동을 적는다.
- 메시지를 보내는 명령은 그런 역할에 보냈을 때 한 줄로 알린다. 전송은 그대로 성공이다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `work-actions`: todo 목록에서 닫힌 것으로 보는 기준과 표시
- `role-sessions`: 알림이 준비되지 않은 까닭, hook 거부 기록
- `notifications`: 알림을 받지 못하는 역할에 보낼 때의 안내

## Impact

- 코드: `internal/work`, `internal/runtime`, `internal/cli`
- `orai status --json`의 `not_ready`, `orai todo list --json`의 `superseded_by`가 더해진다(해당할 때만). 메시지 형식은 바뀌지 않는다
- 문서: `docs/operations.md`, `docs/architecture.md`, `orai todo --help`, 진단 스킬
