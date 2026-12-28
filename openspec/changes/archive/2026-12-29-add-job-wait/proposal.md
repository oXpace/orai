# Proposal

## Why

이미 띄운 job이 끝나기를 기다리는 명령이 없다. 에이전트가 `job run`의 출력에서 결과 낱말을 찾는 반복문을 직접 만들었고, `timeout`을 빠뜨려 하위 에이전트가 약 29시간 열려 있었다(#212).

## What Changes

- `orai job wait <ID> [--timeout D] [--json]`를 더한다. job이 끝나면 `run`과 같은 결과 줄과 종료 코드를 내고, 상한에 닿으면 job을 그대로 두고 종료 코드 124로 끝난다.
- 스킬이 로그 문구를 기다리는 반복문 대신 이 명령을 쓰라고 안내한다.
- `job show`가 읽는 사이 끝난 job을 `interrupted`로 보이지 않게 한다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `job-runs`: 띄운 job을 기다리는 명령과 스킬 안내

## Impact

- 코드: `internal/job/wait.go`, `internal/job/view.go`, `internal/cli/job.go`
- 기록 형식은 그대로다
- 문서: `orai job --help`, `docs/cli.md`, `docs/operations.md`, README, 스킬 템플릿
