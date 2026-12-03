# Proposal

## Why

CodeGraph 1.6.6·1.6.7은 업그레이드 뒤 `codegraph index`로 다시 색인하라고 한다. 하지 않으면 새로 찾을 수 있게 된 심볼이 계속 나오지 않는다. `codegraph status --json`에는 1.0 무렵부터 `reindexRecommended`가 있지만 Orai는 `pendingChanges`만 본다. 또 Orai는 OpenSpec 사용 보고는 역할 세션에서 끄지만, 역할 세션에 연결하는 CodeGraph(기본 켜짐)에는 아무것도 넘기지 않는다.

## What Changes

- `orai doctor`와 `orai code check`가 `reindexRecommended`가 참인 checkout을 알리고 `codegraph index`를 안내한다.
- 역할 세션에 연결하는 CodeGraph MCP 서버와 역할 세션 환경에 `CODEGRAPH_TELEMETRY=0`을 넣는다. `[integrations.codegraph] telemetry = true`이면 넣지 않는다.
- 하지 않는 것: 자동 재색인, 전역 CodeGraph 설정 변경, 이미 떠 있는 daemon 재시작.

## Capabilities

### Modified Capabilities

- `code-graph`: 재색인 권고 진단, 역할 세션의 사용 보고 끄기

## Impact

- `internal/codegraph`(status 읽기), `internal/doctor`, `internal/runtime`(MCP 서버 환경, 자식 환경), `internal/config`(`telemetry` 키), 도움말·`docs/operations.md`·`docs/compatibility.md`.
