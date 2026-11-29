# Proposal

> 0.8 대상이다. 0.7.0에는 구현하지 않는다. 명령 이름과 옮기는 범위는 설계에서 정한다.

## Why

역할 이름을 바꾸면 Orai는 새 역할로 보고 예전 이름의 메일함, 저장된 대화, 지침을 남긴다(0.7.0은 `roles.leftover`로 알리기만 한다). Terraform은 이름 변경을 "삭제 후 생성"으로 보고 `moved { from, to }` 선언이 있을 때만 기존 상태를 새 주소로 옮긴다. Orai도 명시적으로 옮기는 방법이 필요하다.

## What Changes

- `orai role rename <옛 이름> <새 이름>`: 세션이 꺼져 있을 때만, `orai.toml`의 표, 메일함(받지 않은 메시지 포함), 저장된 대화, 지침 파일을 새 이름으로 옮긴다. 미리보기(`--dry-run`)와 백업을 둔다.
- `orai role remove <이름>`: 표를 지우고 메일함과 상태를 보관 폴더로 옮긴다. 영구 삭제는 하지 않는다.
- 하지 않는 것: provider 변경 시 대화 이전(provider마다 대화가 다르다).

## Capabilities

### New Capabilities

- `role-migration`: 역할 이름 바꾸기와 지우기

### Modified Capabilities

(없음)

## Impact

- 새 CLI 명령. `role`이 예약어가 되므로 그 이름의 역할은 쓸 수 없게 된다(호환 영향). 다른 역할 메일함의 보낸 메시지에 남은 예전 이름(`to`, thread)은 고치지 않는다(AMQ 형식 유지).
