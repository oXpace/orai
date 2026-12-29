# Proposal

## Why

여러 프로젝트가 같은 작성 규칙을 다시 설명한다(#214). change의 일부만 맡긴 때에 나머지 과제까지 체크하거나, 있던 동작을 바꾸며 그것을 쓰는 곳을 빠뜨린다. OpenSpec 2.5.0의 제안 스킬은 불명확한 점을 사용자에게 묻고 기다리는데, 역할 세션에는 답할 사람이 없다.

## What Changes

- 새 프로젝트의 시작 규칙에 proposal, design, tasks 한 줄씩을 더한다. 이미 있는 `config.yaml`은 바꾸지 않는다.
- 역할 안내에 맡은 과제만 체크한다는 한 줄을 더한다.
- 스킬의 "OpenSpec과 함께" 표에 제안 전에 묻는 경우를 더한다.

하지 않는 것: Orai 전용 스키마·preset, GitHub 이슈 자동 대조, 과제 자동 체크·이슈 자동 종료.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `agent-workflow-guide`: 시작 규칙, 맡은 과제의 체크, 제안 전에 묻는 곳

## Impact

- 템플릿: `openspec-config.yaml`, `skill.md`, `skill-roles.md`와 이 저장소의 생성 파일
