# Design

## Context

실측(2026-12-01, CodeGraph 1.6.2, 저장소 `m`과 그 worktree `wt`, `wt`에만 있는 함수 `OnlyInSub`):

| 질의 | 결과 |
|---|---|
| `serve --mcp --path m`에 `codegraph_explore {query: OnlyInSub}` | 찾지 못함(역할 색인이 답함) |
| 같은 서버에 `projectPath: <wt 절대경로>`를 더함 | `wt`의 색인이 답하고 찾음 |
| 서버가 뜬 뒤 `wt`에 함수를 더하고 `projectPath`로 질의(기본 daemon 모드) | 찾음 |

CodeGraph 도구는 호출마다 `projectPath`를 받아 그 경로의 색인을 연다(설치본 `lib/dist/mcp/engine.js`, 도구 설명 "Pass it to query a second codebase").

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| CodeGraph 1.6.2 | 서버 하나가 호출마다 `projectPath`로 다른 색인을 연다 | 설치본 소스, 위 실측 |

다른 도구는 미조사.

## Decisions

### D1. 안내로 푼다
하위 세션은 provider가 MCP 서버를 물려주므로 Orai가 서버 경로를 바꿀 수 없다. 도구 호출의 `projectPath`로 그 worktree 색인을 고르는 것이 서버 하나로 되는 방법이다.

### D2. 어디서 알리나
`orai code init`이 현재 폴더의 worktree(역할 worktree도 프로젝트 폴더도 아닌 것)를 맡으면, 끝에 `codegraph 도구에 projectPath: <경로>를 넘긴다`고 한 줄 알린다. 스킬의 코드 찾기 줄에도 같은 규칙을 둔다. Codex처럼 MCP 대신 `orai search --in code`를 쓰는 경우는 현재 폴더를 넘기므로 따로 할 일이 없다.

## Open Questions

없음.
