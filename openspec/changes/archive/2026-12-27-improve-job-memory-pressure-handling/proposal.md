# Proposal

## Why

macOS가 메모리 압력 경고(level 2)를 오래 유지하면, 다른 job이 없고 요청량이 예산 안이어도 job이 시작되지 않고 `wait_timeout`으로 끝난다(#185: 48GiB 맥에서 12GiB 단독 빌드가 세 번 실패). 대기 사유에는 단계 숫자만 있어 어느 설정이 막았는지 알기 어렵다.

## What Changes

- 경고 단계에서는 `memory`를 예약한 다른 job이 실행 중일 때만 기다린다. 혼자면 바로 시작한다.
- 위험 단계(level 4)에서는 지금처럼 혼자여도 기다린다.
- 대기 사유에 단계명(`warn`·`critical`), 요청량, 예약량, 예산을 함께 보인다.
- 판정이 프로젝트 안의 job만 본다는 한계를 운영 안내에 적는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `job-runs`: 메모리 압력 때문에 job을 미루는 조건

## Impact

- 코드: `internal/job/acquire.go`
- 설정과 기록 형식은 그대로다. `waiting_on.detail`의 글이 바뀐다
- 문서: `docs/operations.md`, `docs/compatibility.md`, `orai job --help`
