## ADDED Requirements

### Requirement: 재색인 권고를 알린다
`orai doctor`와 `orai code check`는 checkout의 `codegraph status --json`이 `reindexRecommended: true`를 내면 그 checkout을 degraded로 알리고 `codegraph index`를 안내해야 한다(SHALL). 값이 없으면 판단하지 않는다.

#### Scenario: CodeGraph를 올린 뒤
- **GIVEN** 역할 worktree의 `codegraph status --json`이 `reindexRecommended: true`다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 폴더가 degraded로 나오고 다음 조치에 `codegraph index`가 있다

### Requirement: 역할 세션의 CodeGraph 사용 보고를 끈다
Orai는 `[integrations.codegraph] telemetry = true`가 아니면 역할 세션의 환경과 주입하는 CodeGraph MCP 서버의 환경에 `CODEGRAPH_TELEMETRY=0`을 넣어야 한다(SHALL). 전역 CodeGraph 설정은 바꾸지 않는다(MUST).

#### Scenario: 기본 설정
- **GIVEN** `[integrations.codegraph]`에 `telemetry`가 없다
- **WHEN** `orai <역할> --dry-run`을 실행한다
- **THEN** 출력한 provider 명령의 codegraph MCP 서버 정의에 `CODEGRAPH_TELEMETRY=0`이 있다

#### Scenario: 사용 보고를 켠 프로젝트
- **GIVEN** `[integrations.codegraph] telemetry = true`
- **WHEN** `orai <역할> --dry-run`을 실행한다
- **THEN** 출력한 provider 명령에 `CODEGRAPH_TELEMETRY`가 없다
