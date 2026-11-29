# Proposal

## Why

실제 Codex 매니저와 Claude 엔지니어로 기본 흐름을 돌려 보니(2026-11-29, #10) 검수까지는 안내대로 됐다. 그런데 Codex의 `workspace-write` 샌드박스가 `.git`에 쓰지 못해서 매니저가 병합과 보관을 할 수 없었다. 안내에 그 단계를 누가 하는지가 없었다.

## What Changes

- 기본 흐름에 8단계 "병합·보관"을 더한다. 저장소에 쓸 수 있는 쪽이 하고, 역할이 못 하면 병합할 커밋과 명령을 적어 리더에게 회신한다.
- manager 지침도 같은 내용으로 맞춘다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `agent-workflow-guide`: 기본 흐름의 병합·보관 단계

## Impact

- 템플릿: `skill-workflow.md`, `manager.md`. 이 저장소의 생성 파일.
