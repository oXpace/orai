# Proposal

## Why

`orai status`는 역할마다 세션 상태, 새 메시지, 미결 요청 수, change 진행을 한 표에 쌓는다. 역할이 늘면 화면이 길어지는데도 "누가 누구를 기다리는지", "무엇이 멈췄는지"는 나오지 않는다. 미결 수는 역할이 자기 `orai inbox`에서 보는 것과 겹친다. 역할에게 현황을 물으면 `inbox --open`, `--open --sent`, `todo list`, `status`, `openspec list`, `job list`를 하나씩 돌려 짜 맞춘다.

리더에게 보낸 결정 요청(`decision`)은 읽고 답하지 않으면 어느 목록에도 남지 않는다.

## What Changes

- 새 명령 `orai board [--json] [--changes]`: 프로젝트의 일을 읽기 전용으로 보인다. 내 차례, 멈춘 것, 기다리는 요청, 변경, job.
- 화면의 기준: `inbox`는 내가 처리하는 곳, `board`는 프로젝트의 일, `status`는 세션과 도구.
- 결정 요청(kind `decision`, thread `decision/…`)도 답할 때까지 열린 요청이다.
- **BREAKING** `orai status`에서 `미결`과 `작업`, JSON의 `open_requests`·`changes`를 뺀다. `orai status --changes`는 `orai board --changes`를 안내하고 종료 코드 2로 끝난다.
- **BREAKING** `board`가 예약어가 된다.
- 스킬에 현황을 답하는 절차를 넣고, "세션 시작"이 `orai board`로 위치를 보게 한다.

## Capabilities

### New Capabilities

- `work-board`: 프로젝트의 열린 요청, 멈춘 것, change 진행, job을 한 화면에 보이는 읽기 전용 명령

### Modified Capabilities

- `work-status`: 미결·작업 요구를 `work-board`로 옮기고 status를 세션과 도구로 좁힌다
- `message-commands`: 결정 요청의 열림·닫힘 판정, 예약어 `board`
- `role-sessions`: 스킬의 세션 시작이 `orai board`를 쓴다
- `agent-workflow-guide`: 현황을 답하는 절차

## Impact

- 코드: `internal/board`(새 패키지), `internal/cli`, `internal/work`, `internal/runtime`, `internal/openspec`, `internal/job`, `internal/config`
- `orai status --json`의 `open_requests`·`changes`를 읽던 스크립트는 `orai board --json`을 읽는다
- 문서: README, operations, architecture, `--help`, 스킬·지침 템플릿, history
