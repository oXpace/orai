# Proposal

## Why

`name-who-merges`는 역할이 `.git`에 쓰지 못하면 병합과 보관을 리더에게 넘기게 했다. 사용자가 정했다(2026-11-29): 병합과 보관은 각 역할이 직접 하고, 쓰기 권한은 사용자가 역할 환경에서 연다.

## What Changes

- 기본 흐름의 8단계 "병합·보관"은 매니저가 직접 하고 리더에게 결과를 회신한다. 리더에게 넘기는 대안은 뺀다.
- provider의 샌드박스 설정은 안내하지 않는다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `agent-workflow-guide`: 병합·보관은 매니저가 한다

## Impact

- 템플릿: `skill-workflow.md`, `manager.md`. 이 저장소의 생성 파일.
