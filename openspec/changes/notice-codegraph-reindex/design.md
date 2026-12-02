# Design

## 근거

| 출처 | 내용 |
|---|---|
| CodeGraph upstream `src/bin/codegraph.ts` | `status --json`의 `index.reindexRecommended`는 `isIndexStale()`이나 프레임워크 변화가 있으면 참이다 |
| CodeGraph upstream `TELEMETRY.md` | `CODEGRAPH_TELEMETRY=0`은 그 프로세스와 그것이 시작한 daemon에서 사용 보고를 끈다. `DO_NOT_TRACK=1`이 우선한다. 끄면 아무것도 기록하지 않고 연결도 하지 않는다. 떠 있는 프로세스는 저장된 선택을 다시 확인한다 |
| 설치본 1.6.2 `codegraph status --json` (실측) | `index` 객체와 `pendingChanges`가 있다 |
| Orai `openspec.Env` | `[integrations.openspec] telemetry`가 참이 아니면 역할 세션에 `OPENSPEC_TELEMETRY=0`을 넣는다 |

## Decisions

### D1. 재색인 권고는 degraded로 알린다
`orai doctor`의 `codegraph.worktrees`(checkout마다)에 `reindexRecommended`가 참이면 degraded, 다음 조치 `codegraph index <폴더>`. `orai code check`는 같은 문장을 낸다. 값이 없으면(옛 버전) 판단하지 않는다.

### D2. 사용 보고는 OpenSpec과 같은 규칙으로 끈다
`[integrations.codegraph] telemetry`(bool, 기본 false). 거짓이면 역할 세션의 자식 환경과, 주입하는 `codegraph` MCP 서버 정의의 env에 `CODEGRAPH_TELEMETRY=0`을 넣는다. Codex는 MCP 서버에 부모 환경을 모두 넘기지 않으므로 서버 정의에도 넣는다. 호출 셸에 이미 있는 값은 덮어쓴다(OpenSpec과 같다).

### D3. 설정 키 호환
새 선택 키라 schema 번호는 올리지 않고 릴리스 노트 호환 절에 적는다(2026-12-01 결정). 이 키가 든 `orai.toml`은 0.9.x가 읽지 못한다.

### D4. 떠 있는 daemon
이미 떠 있는 CodeGraph daemon은 자기 환경을 유지한다. 운영 안내에 "끈 뒤 처음 끄려면 daemon을 다시 시작한다"를 적는다.

## Open Questions

없음.
