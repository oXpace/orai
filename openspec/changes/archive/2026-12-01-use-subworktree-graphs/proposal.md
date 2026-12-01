# Proposal

> 0.9.0 범위(2026-12-01 사용자 확정).

## Why

역할의 `codegraph` MCP 서버는 역할을 시작할 때 `serve --mcp --path <역할 worktree>`로 경로가 정해진다. 하위 세션이 자기 worktree에서 `orai code init`으로 색인을 만들어도, 같은 서버를 물려받은 하위 세션의 질의는 역할 worktree 색인이 답해 방금 고친 코드가 결과에 없다(이슈 #57).

## What Changes

- 하위 worktree에서는 codegraph 도구 호출에 그 worktree의 절대경로를 `projectPath`로 넘기도록 안내한다. `orai code init`이 현재 폴더의 worktree를 맡으면 출력이 그 경로를 알려 준다. 스킬도 같은 내용을 담는다.
- 하지 않는 것: 서버를 하위 세션마다 새로 띄우기, provider 설정 바꾸기.

## Capabilities

### Modified Capabilities

- `code-graph`: 하위 worktree의 색인을 쓰는 방법

## Impact

- `internal/codegraph`(`code init` 출력), 스킬 템플릿, operations.
