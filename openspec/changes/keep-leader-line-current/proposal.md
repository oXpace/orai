# Proposal

> 초안, 사용자 검토 전이다. 구현하지 않는다(0.9.0 후보, `.agents/notes/0.9.0-plan.md`).

## Why

리더 이름(`user` 또는 `--preset manager-engineer:leader=<역할>`의 역할)은 매니저 지침을 처음 만들 때 본문에만 들어간다. 리더를 바꾸거나 `orai role rename`으로 리더 역할의 이름을 바꾸면 지침 본문을 사람이 고쳐야 하고, 고치지 않으면 매니저가 옛 이름에게 `decision`을 보낸다(0.7.0 자체 리뷰, `add-role-migration` D4에서 미룸).

## What Changes

- `orai.toml`에 선택 키 `leader`를 둔다. `--preset manager-engineer[:leader=<역할>]`로 만든 프로젝트는 setup이 그 값을 적는다.
- 역할 지침의 Orai 블록에 리더 줄을 두고, `orai setup`이 `leader` 값으로 갱신한다. 본문 템플릿은 리더 이름 대신 "리더"라고만 쓴다.
- `leader`가 없는 기존 프로젝트는 블록에 리더 줄을 넣지 않는다(본문의 이름을 덮지 않는다).
- 하지 않는 것: 블록 밖 본문의 역할 이름 고치기, manager·engineer 이름의 저장.

## Capabilities

### Modified Capabilities

- `agent-workflow-guide`: 리더 이름을 Orai 블록에서 관리

## Impact

- `internal/config`(선택 키, schema 번호는 그대로), `internal/scaffold`(블록·템플릿·프리셋), `orai setup --help`.
