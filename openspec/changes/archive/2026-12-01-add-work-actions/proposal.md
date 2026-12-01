# Proposal

> 0.8.0 대상이다. 명령 위치는 최상위로 정했다(사용자, 2026-11-30). 설계는 사용자 검토 전이다.

## Why

0.7.0은 작업을 맡기고 답하는 형식(kind, `change/<이름>` thread, 첫 줄, `상태:` 줄)을 지침으로만 정했다. 에이전트가 형식을 기억해 `orai send`를 조합해야 한다. Pockets 메일함의 보낸 메시지 6,611건(2026-07~11)에서는 thread가 25개뿐이고 거의 역할 쌍 단위여서 작업이 섞였다. 답장이 원본 kind를 그대로 잇는 경우가 많았고(todo에 todo 682건), 리뷰는 thread당 요청이 중앙값 13회 오갔으며 판정 표기가 제각각이었다. 형식은 명령이 쓰고 에이전트는 내용만 쓰게 한다.

## What Changes

- `orai todo <역할> <change>[:<task>]`와 `orai todo <역할> --name <짧은 이름>`: 맡기기. kind `todo`, thread, 첫 줄을 명령이 쓴다.
- `orai todo accept|reject|block|done <ID>`: 받은 todo에 회신한다. 첫 줄과 `상태:` 줄을 명령이 쓴다. `reject`, `block`, `done`은 본문(이유, 필요한 것, 보고)이 있어야 한다.
- `orai todo list`: 자기 메일함의 받은 todo와 보낸 todo, 각각의 마지막 상태를 보여 준다. 다른 역할의 메일함은 읽지 않는다.
- `orai review <역할> <change>`: 검토를 요청한다. kind `review_request`, `change/<이름>` thread, 첫 줄에 커밋 SHA를 쓴다. 커밋은 호출한 worktree의 HEAD이고, 커밋하지 않은 변경이 있으면 거부한다.
- `orai review approve|changes <ID>`: 받은 검토 요청에 `판정: 승인|수정 요청` 줄로 회신한다. `changes`는 이유가 있어야 한다.
- 지침(`workflow.md`, 역할 지침)의 해당 절을 새 명령으로 바꾼다. `orai send --kind ...`는 그대로 둔다.
- **BREAKING**: `todo`, `review`가 예약어가 된다.
- 하지 않는 것: 새 kind, 다른 역할의 메일함 읽기, 시간으로 풀리는 임대, 자동 알림·재촉, change 진행률 집계(`add-work-status-view`).

## Capabilities

### New Capabilities

- `work-actions`: 작업 맡기기·회신과 검토 요청·판정의 전용 명령

### Modified Capabilities

- `message-commands`: 예약어에 `todo`, `review`를 더한다
- `agent-workflow-guide`: 맡기기와 검토를 `orai todo`, `orai review`로 안내한다

## Impact

- 새 CLI 명령 두 묶음과 JSON 출력. 메일 형식은 바뀌지 않는다(AMQ schema 1).
- 예약어 요구는 `add-job-runs`의 `job`을 포함해 고친다. `add-job-runs`를 먼저 보관하고 이 change를 보관한다(`x-after`). `add-role-migration`도 같은 요구를 고치므로 그 뒤에 맞춘다.
