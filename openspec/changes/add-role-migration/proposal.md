# Proposal

> 0.8.0 대상이다(사용자 범위 확정, 2026-11-30).

## Why

역할 이름을 바꾸거나 지우면 Orai는 예전 이름의 메일함(받지 않은 메시지 포함), 저장된 대화, 지침을 남긴다. 0.7.0은 `roles.leftover`로 알리기만 한다. Terraform은 이름 변경을 "삭제 후 생성"으로 보고 `moved { from, to }`를 선언했을 때만 기존 상태를 새 주소로 옮긴다. Orai도 명시적으로 옮기는 명령이 필요하다.

## What Changes

- 역할 이름은 사람이 `orai.toml`에서 바꾸거나 지운다. Orai는 `orai.toml` 본문을 고치지 않는다(architecture의 기존 원칙).
- `orai role rename <옛> <새>`: 새 이름이 선언돼 있고 옛 이름은 선언에서 빠졌을 때, 옛 이름의 메일함(받지 않은 메시지 포함), 저장된 대화와 알림 상태, 지침 파일(새 역할의 지침이 아직 없을 때)을 새 이름으로 옮긴다. `--dry-run`으로 미리 본다.
- `orai role remove <이름>`: 선언에서 빠진 역할의 흔적을 `.orai/archive/<이름>-<시각>/`으로 옮긴다. 지우지 않는다.
- 두 역할 가운데 하나라도 실행 중이면 아무것도 바꾸지 않는다.
- `roles.leftover`의 다음 조치가 두 명령을 안내한다.
- **BREAKING**: `role`이 예약어가 된다.
- 하지 않는 것: `orai.toml` 수정, 다른 역할이 보낸 메시지 머리말의 옛 이름 고치기(AMQ 형식 유지), provider 변경 시 대화 이전, worktree 폴더 옮기기.

## Capabilities

### New Capabilities

- `role-migration`: 역할 이름 바꾸기와 지우기의 흔적 처리

### Modified Capabilities

- `message-commands`: 예약어에 `role`을 더한다

## Impact

- 새 CLI 명령. 저장된 대화는 옛 역할의 작업 폴더에 묶여 있으므로, 새 역할의 worktree가 다르면 다음 실행에서 `--fresh`가 필요하다고 안내된다.
