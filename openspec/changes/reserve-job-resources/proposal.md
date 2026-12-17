# Proposal

## Why

레인은 task를 나누지만, 레인이 다른 task가 같은 것을 쓰면 겹친다. Android 계측 시험은 기기 레인에서 돌면서 Gradle 빌드를 시작해 JVM 시험과 빌드가 겹치고, 모두 한 레인에 넣으면 이미 만든 APK 설치까지 JVM 시험을 기다린다(#171). 기다리는 job은 무엇을 기다리는지도 "waiting:" 한 줄로만 알린다. 실무팀의 빌드 큐 이관 실험(#172)은 잠금 상속 범위와 대기 마지막 순간의 취소·시간 초과를 짚었다.

## What Changes

- `[jobs.resources.<이름>] slots = N` 또는 `values = [...]`, `[jobs.tasks.<task>] requires = [...]`. 자원은 프로젝트 공통(모든 레인·worktree). task는 레인 자리와 요구 자원을 모두 잡아야 시작하고, 대기 중에는 아무것도 쥐지 않는다.
- `values`가 있으면 잡은 자리의 값을 `ORAI_RESOURCE_<이름>`으로 task에 넘긴다.
- 양보: `yield_after`(기본 2분)보다 오래 기다린 job이 요구하는 자원은 뒤에 온 job이 잡지 않는다.
- 기록·`job show`·`list`·JSON에 `requires`, `resources`, 대기 중 `waiting_reason`(lane, worktree, resource, yield, stale)과 `waiting_on`(레인·자원, 쥔 job, pid·명령).
- 자리를 모두 잡은 직후 취소와 `--wait-timeout`을 다시 본다.
- `ORAI_JOB_SLOT`은 쥔 자리 파일 모두(`:`로 나열). detach는 모두 놓는다.
- 운영 안내에 잠금 상속 범위(핸들을 닫은 자식, detach, 이름으로 데몬 끝내지 않기, Gradle과의 경계).

## Capabilities

### Modified Capabilities

- `job-runs`: 자원 예약, 대기 사유, 양보, 자원 값, 획득 직후 재확인

## Impact

- 코드: `internal/config`(파싱), `internal/job`(획득, 기록, 취소·조회의 자리 목록, detach), `internal/cli`(job 출력)
- 문서: `job --help`(→ docs/cli.md), `setup --help` 안내 한 줄, operations job 절, architecture 상태 파일, 스킬 job 절
