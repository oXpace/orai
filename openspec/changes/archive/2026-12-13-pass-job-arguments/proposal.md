# Proposal

## Why

#114-1: 프로젝트의 검증 task는 대상(기기, 모듈, 필터)을 인자로 받는 일이 많다. `orai job run`은 인자를 받지 않아, 인자마다 task를 따로 선언하거나 job 밖에서 실행해야 했다. mise는 `mise run <task> -- <args>`로 task에 인자를 그대로 넘긴다(설치된 2026.12.6에서 따옴표가 있는 인자까지 확인).

## What Changes

- `orai job run <task> -- <args...>`: `--` 뒤의 인자를 해석하지 않고 그대로 mise task에 넘긴다. task 이름 규칙(정확히 하나, 패턴 없음)은 그대로다.
- job 기록·`job list`·`job show`(사람이 읽는 출력과 JSON)에 넘긴 인자를 남긴다.
- 레인·동시 슬롯, 취소, 결과 요약(#114의 나머지)은 이 변경에 넣지 않는다.

## Capabilities

### Modified Capabilities

- `job-runs`: task 뒤 `--`의 인자를 넘기고 기록한다.

## Impact

- 코드: `internal/cli/args.go`(`--` 위치), `internal/cli/job.go`, `internal/job/job.go`
- 문서: `orai job --help`, 생성 스킬의 job 안내, `docs/operations.md`
