## Why

- #123: job이 자리를 기다리는 사이 worktree가 바뀌면, 다른 코드를 검사하고도 요청한 코드의 결과로 오인한다. 시작할 때의 소스만 기록하기 때문이다.
- #114: 모든 worktree를 통틀어 자리가 하나라 빌드와 기기 검증이 서로를 막는다. 잘못 띄운 job을 끝낼 방법이 없고, 중단·제한 시간에 task의 자식이 남는다. 결과를 보려면 로그 끝을 읽어야 한다. 그래서 프로젝트가 자체 실행 큐를 따로 둔다.

## What Changes

- 요청할 때와 시작할 때의 HEAD·내용 해시를 모두 기록하고, 다르면 알린다. `--require-same-source`는 다르면 task를 돌리지 않고 `source_mismatch`로 끝낸다.
- `orai.toml` `[jobs.lanes.<이름>]`: 레인별 자리 수(`slots`)와 레인의 task(`tasks`). 레인에 없는 task는 `default` 레인(자리 하나). 자리가 둘 이상이면 worktree마다 한 job.
- task를 자기 프로세스 그룹에서 돌리고, 중단·제한 시간·취소는 그룹 전체에 TERM → 10초 → KILL.
- `orai job cancel <ID>`: 기다리는 job과 실행 중인 job을 끝내고 `cancelled`로 남긴다.
- `[jobs] summary`: 끝난 job의 로그를 읽는 mise task. 첫 30줄을 요약으로 남긴다.
- task 인자(`-- ARGS`)는 0.10에 이미 있다.

## Impact

- 스펙: `job-runs`.
- 코드: `internal/job`, `internal/config`, `internal/cli`(job, `--job` 인용), 스킬 템플릿.
- 기록: 새 필드는 더하기만 한다(schema 1 그대로). default 레인의 첫 자리는 예전 `run.lock` 그대로라 올리는 중에 예전 Orai와 함께 돌아도 서로 기다린다.
