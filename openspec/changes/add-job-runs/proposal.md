# Proposal

> 0.8.0 대상이다.

## Why

역할들이 각자의 worktree에서 테스트와 빌드를 동시에 돌리면 같은 컴퓨터의 자원을 두고 부딪히고, 결과는 실행한 세션에만 남아 어느 코드의 결과인지 다른 역할이 알 수 없다.

2026-11-22 사용자는 0.8.0에 "검증 기나 빌드를 돌리는 큐 같은 걸" 제공하는 방안을 물었고, mise를 쓰는 추천안(동기 실행, 순서 대기, 결과 기록)으로 정했다. 이름은 "오라이 잡 으로 가자"로 정했다.

## What Changes

- `orai job run <task>`: 호출한 worktree에서 mise task 하나를(의존 task 포함) 실행한다. 프로젝트에서 한 번에 하나만 돌고, 나머지는 기다린다.
- `orai job list`, `orai job show <ID>`: 실행·대기·종료된 job과 결과, 로그, 현재 코드와의 일치 여부를 보여 준다.
- 생성되는 Orai 스킬에 사용법 한 줄을 더한다.
- **BREAKING**: `job`이 예약어가 된다. 역할 이름이 `job`인 프로젝트는 이름을 바꿔야 한다.
- 하지 않는 것: 상주 러너, 비동기 실행, 선착순 보장, 자동 재시도, 자동 알림, 임의 명령 실행, 샌드박스 밖 실행, 원격 실행.

## Capabilities

### New Capabilities

- `job-runs`: mise task의 순서 대기 실행과 결과 기록

### Modified Capabilities

- `message-commands`: 역할 이름으로 쓸 수 없는 명령 이름에 `job`을 더한다

## Impact

- 코드: 새 `internal/job`, `internal/cli`, `internal/config`(예약어), `internal/scaffold/templates/skill.md`와 생성 파일.
- 상태: `.orai/jobs/`가 새로 생긴다. `list`·`show`의 JSON 필드와 종료 코드는 호환 계약이 된다.
- 문서: README, architecture, operations, compatibility.
- `job run`에는 mise가 필요하다. 새 Go 의존성과 `orai.toml` 키는 없고 schema는 2 그대로다.
- `add-work-status-view`와 독립이다. 현황 명령이 job 결과를 보여 줄지는 그 change에서 정한다.
