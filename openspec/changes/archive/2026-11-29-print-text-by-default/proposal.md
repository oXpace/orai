# Proposal

## Why

실제 역할 세션에서 에이전트가 `orai inbox`의 JSON을 Python으로 풀어 본문만 읽었다. 사용자는 기본 출력을 바로 읽을 수 있는 글로 하고, 자세한 기록은 `--json`으로 보자고 했다(2026-11-29).

## What Changes

- **BREAKING**: `orai inbox`, `send`, `reply`(`orai msg …` 포함)와 인자 없는 `orai status`의 기본 출력을 글로 바꾼다. 이전 JSON은 `--json`으로 그대로 나온다.
- 메시지는 `orai read`와 같은 모양(머리말 줄과 본문)이고, 보내기와 회신은 한 줄이다. 전체 수신은 받은 수를 적고, 한도만큼 받았으면 다시 받으라고 알린다.
- `send`·`reply`의 JSON에 `kind`를 더한다.
- 스킬은 출력을 그대로 읽으라고 안내한다. 코드 구조와 영향 범위는 `codegraph` MCP(Codex는 `orai search --in code`)로 본다는 안내를 진입 표와 구현 단계에 더한다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `message-commands`: 기본 출력은 글, `--json`은 기록 전체
- `role-sessions`: 인자 없는 `orai status`는 역할마다 항목표

## Impact

- 코드: `internal/cli`, `internal/mail`(결과의 `kind`). 템플릿: `skill.md`, `skill-workflow.md`. 문서: operations.
