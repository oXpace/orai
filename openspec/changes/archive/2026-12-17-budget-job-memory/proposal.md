# Proposal

## Why

worktree 여럿에서 빌드와 기기 시험이 겹치면 메모리가 모자란다. 자원으로 겹침을 막아도 자원이 다른 무거운 job 둘은 함께 돈다(#171 2단계). 또 job이 끝나면 자리를 놓은 뒤에 요약이 돌아, 다음 job이 같은 경로의 JUnit XML을 덮어쓰면 앞 job의 요약이 뒤 job의 결과를 읽는다(#172 3번). 핸들을 닫은 자식은 자리 없이 남아도 아무도 모른다(#172 1번).

## What Changes

- `[jobs.tasks.<task>] memory`(예상량), `[jobs.budget] memory`, `pause_on_memory_pressure`(보통 `orai.local.toml`).
- 시작 판정: 자리·자원을 모두 잡은 뒤 짧은 전역 잠금 안에서 "살아 있는 실행 중 job의 memory 합 + 내 것 ≤ 예산"과 압력을 본다. 안 되면 모두 놓고 기다린다(`budget`, `pressure`). 예산보다 큰 요청은 바로 오류. 실행 중인 job은 끝내지 않는다.
- 압력: macOS `kern.memorystatus_vm_pressure_level`, Linux PSI. 경고(2)부터 보류. 읽는 함수는 패키지 변수.
- `[jobs] collect`: 자리를 놓기 전에 결과 파일을 `jobs/<ID>/files/`로 복사(상한 1000개·64MiB). 요약 task에 `ORAI_JOB_FILES`, `ORAI_JOB_RECORD`, `ORAI_JOB_CWD`, `ORAI_JOB_STARTED_AT`.
- 남은 자손: 스스로 끝난 task가 detach하지 않은 자손을 남기면 `leftover`에 기록하고, 자리를 놓았으면 경고한다.
- `job list`는 깨진 기록을 빼지 않고 `error`로 보인다.

## Capabilities

### Modified Capabilities

- `job-runs`: 메모리 예산·압력, 결과 파일 모으기, 남은 프로세스, 깨진 기록

## Impact

- 코드: `internal/config`(크기, budget, collect), `internal/job`(예산 판정, 압력, 모으기, 남은 자손, 목록)
- 문서: `job --help`(→ docs/cli.md), operations job 절, architecture 상태 파일, compatibility 메모리 압력, 스킬 job 절
