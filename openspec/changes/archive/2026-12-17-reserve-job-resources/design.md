# Design

## 벤치마킹 (2026-12-17, 각 도구의 공식 문서)

| 도구 | 가져온 것 | 가져오지 않은 것 |
|---|---|---|
| Buck2 local resources | 자원 인스턴스 하나를 잡아 그 값을 env로 넘김(`resource_env_vars`) → `values`와 `ORAI_RESOURCE_<이름>` | setup 명령으로 인스턴스를 만드는 것 |
| Jenkins Lockable Resources | 잡은 자원 이름을 `variable` env로 넘김 | label·quantity 선택, priority |
| Bazel `--local_resources`, `resources:<이름>:<n>` 태그 | 선언한 용량 안에서 task별 요구량으로 동시 실행을 제한 | 요구량(task는 자원마다 자리 하나) |
| Slurm reason code, GitLab "Waiting for resource" | 대기 사유를 짧은 코드로 기록(`Resources`, `Priority` …) → `waiting_reason` | CamelCase 표기(Orai의 status는 소문자) |
| Slurm backfill·age | 오래 기다린 큰 job에 자원을 예약하고, 그 자원을 쓰지 않는 job만 먼저 진행 → 양보 | 실행 시간 예측(Orai는 모른다), 우선순위 계산 |
| Buildkite `ordered`, GitLab `oldest_first` | 엄격한 순서는 기본으로 두지 않음(지금 동작이 비순서) | — |

## 결정

- 획득은 짧은 전역 잠금(`jobs/admit.lock`) 안에서 레인 자리 → 요구 자원(이름순) 순서로 LOCK_NB를 시도하고, 하나라도 실패하면 이번에 잡은 것을 모두 LOCK_UN한다. 성공하면 같은 잠금 안에서 기록(Running, 기한)과 잡은 자리마다 job ID를 쓴다. 기다리는 다른 Orai의 판정도 같은 잠금 안에서 해서, 다른 대기자가 잠깐 잡았다 놓은 자리나 ID를 쓰기 전의 자리를 버려진 자리로 보지 않는다.
- 자원 자리는 `jobs/resources/<이름>-<n>.lock`. 레인 자리와 폴더를 나눠 이름이 같아도 파일이 겹치지 않는다. 내용(job ID), 자식 상속, detach 예외, 쥔 쪽 판정(`judgeHolder`, `StaleGrace`), 취소의 `lsof` 쥔 쪽 찾기는 레인 자리와 같다.
- 양보는 `jobs/waiting/<ID>` 표시가 있는 job만 본다(자원을 요구하는 대기 job만 만든다). 그 job의 alive 잠금이 잡혀 있고, `created_at`(같으면 ID)이 나보다 앞서고, `yield_after` 넘게 기다렸고, 요구 자원이 내 것과 겹칠 때 양보한다. 가장 오래된 job은 양보하지 않으므로 순환 대기가 없다. 죽은 대기자는 무시한다. 레인 자리는 양보 대상이 아니다(설정 없는 프로젝트의 동작이 바뀌지 않는다).
- 기록은 대기 사유나 쥔 쪽이 바뀔 때만 쓰고, `lsof`·`ps`(쥔 프로세스 pid·명령)도 그때만 부른다. pid는 job의 Orai를 뺀 쥔 프로세스 중 가장 나중 것(대개 mise가 아니라 실제 작업 프로세스)이다.
- stale 판정 시계는 같은 쥔 쪽이 계속 버려진 상태일 때만 흐른다. 대기 사유나 쥔 쪽이 바뀌면 다시 센다.
- `values` 개수와 `slots`가 다르면 설정 오류. 이름 규칙(`[a-z][a-z0-9-]`)이라 `-`→`_` 변환 뒤에도 env 이름이 겹치지 않는다. detach는 `ORAI_RESOURCE_*`를 지우지 않는다(job 표시가 아니다).
- 획득 직후 재확인: 자리를 다 잡았어도 취소 표시가 있거나 `--wait-timeout`을 넘겼으면 task를 시작하지 않고 모두 놓는다(#172 2번).
