# code-graph Specification

## Purpose

각 역할이 자기 checkout의 코드 구조를 보게 하고, 그래프의 생성·갱신·세션 연결을 Orai가 맡는다.

## Requirements

### Requirement: checkout마다 그래프를 만든다
`orai code init`과 `orai setup`은 CodeGraph가 설치돼 있으면 프로젝트 폴더와 존재하는 역할 worktree마다 그래프를 만들어야 한다(SHALL). `orai code sync`는 만들어진 그래프를 모두 갱신한다. Orai는 `codegraph install`을 실행하거나 전역 에이전트 설정을 바꾸지 않아야 한다(MUST).

#### Scenario: 역할 worktree가 있다
- **GIVEN** 역할 worktree 하나가 있는 프로젝트
- **WHEN** `orai code init`을 실행한다
- **THEN** 프로젝트 폴더와 그 worktree에 각각 `.codegraph/`가 생긴다

### Requirement: 그래프가 있는 역할에만 MCP를 연결한다
역할 세션을 시작할 때 그 역할의 작업 폴더에 그래프가 있으면 MCP 서버 `codegraph`를 그 작업 폴더 경로로 주입해야 한다(SHALL). 그래프가 없으면 주입하지 않아야 한다(MUST).

#### Scenario: 작업 폴더에 그래프가 있다
- **WHEN** 그래프가 있는 worktree의 역할을 시작한다
- **THEN** provider 인자에 `codegraph serve --mcp --path <그 worktree>`가 들어간다

#### Scenario: 작업 폴더에 그래프가 없다
- **WHEN** 그래프가 없는 역할을 시작한다
- **THEN** provider 인자에 `codegraph` MCP가 없다

### Requirement: 검색은 가장 가까운 그래프를 쓴다
`orai search --in code`는 실행 위치에서 가장 가까운 그래프를 써야 한다(SHALL). 그래프가 없으면 `code: FAILED`와 `orai code init`을 안내한다.

#### Scenario: worktree 안에서 찾는다
- **GIVEN** 프로젝트 폴더와 역할 worktree 모두에 그래프가 있다
- **WHEN** worktree 안에서 `orai search <심볼> --in code`를 실행한다
- **THEN** worktree의 그래프에 질의한다

### Requirement: 빠진 그래프를 진단한다
`orai doctor`는 그래프가 없는 역할 worktree를 `codegraph.worktrees` degraded로 보고하고 `orai code init`을 안내해야 한다(SHALL).

#### Scenario: 새 worktree를 만들었다
- **GIVEN** `git worktree add`로 역할 폴더를 새로 만들었다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `codegraph.worktrees`가 그 폴더를 빠진 곳으로 알린다

### Requirement: 색인은 데이터베이스가 있어야 있다
Orai는 checkout의 `.codegraph/codegraph.db`가 있을 때만 그 checkout에 코드 그래프가 있다고 판단해야 한다(SHALL). `.codegraph` 폴더만 있는 것은 색인이 아니다.

#### Scenario: 커밋된 .gitignore만 있는 폴더
- **GIVEN** 새 worktree에 커밋된 `.codegraph/.gitignore`만 있다
- **WHEN** Orai가 그 worktree의 색인 여부를 판단한다
- **THEN** 색인이 없다고 판단한다

### Requirement: 새 worktree는 가장 적게 다른 색인을 복사해 맞춘다
`orai code init`과 `orai setup`은 색인이 없는 checkout에, 같은 저장소의 worktree 가운데 색인이 있고 대상과 다른 파일(HEAD 사이 바뀐 파일과 그 worktree의 커밋하지 않은 파일) 수가 가장 적은 것의 색인을 복사한 뒤 `codegraph sync`로 맞춰야 한다(SHALL). 복사는 `codegraph.db`와 `codegraph.db-wal`만 옮겨야 하고, 원본을 쓰는 서버의 파일(`writer.pid`, `daemon.pid`, 소켓, 로그)과 `-shm`은 옮기지 않아야 한다(MUST). 같으면 메인 checkout을 고르고, 후보가 없거나 복사본이 열리지 않으면 처음부터 만들어야 한다(MUST). 상위 폴더를 거슬러 색인을 찾지 않는다. `orai code init`은 현재 폴더가 속한 같은 저장소의 worktree도 맡는다.

#### Scenario: 하위 worktree의 색인
- **GIVEN** 메인 checkout(trunk)과 staff worktree(trunk보다 5파일 앞선 커밋)에 색인이 있고, staff 커밋에서 새 worktree를 만들었다
- **WHEN** 새 worktree에서 `orai code init`을 실행한다
- **THEN** staff의 색인이 복사되고 sync된다

#### Scenario: 복사한 색인이 열리지 않으면 새로 만든다
- **GIVEN** 복사한 색인을 `codegraph status`가 열지 못한다
- **WHEN** `orai code init`이 끝난다
- **THEN** 그 checkout의 색인은 `codegraph init`으로 새로 만든 것이다

#### Scenario: 복사본은 원본 서버의 잠금 파일을 싣지 않는다
- **GIVEN** 원본 색인 폴더에 살아 있는 서버의 `writer.pid`, `daemon.pid`, `daemon.log`, `codegraph.db-shm`이 있다
- **WHEN** 새 worktree에서 `orai code init`이 색인을 복사한다
- **THEN** 새 worktree의 색인 폴더에는 `codegraph.db`와 `codegraph.db-wal`만 복사되고 그 파일들은 없다

### Requirement: 하위 worktree의 색인을 쓰는 법을 알린다
`orai code init`이 현재 폴더가 속한 worktree(역할 worktree도 프로젝트 폴더도 아닌 것)를 맡았으면, codegraph 도구 호출에 그 worktree의 절대경로를 `projectPath`로 넘기라고 알려야 한다(SHALL). 스킬도 같은 규칙을 안내해야 한다(SHALL).

#### Scenario: 하위 세션 worktree의 질의 안내
- **GIVEN** 하위 세션이 만든 worktree에 색인이 없다
- **WHEN** 그 worktree에서 `orai code init`을 실행한다
- **THEN** 출력에 그 worktree의 절대경로와 `projectPath`가 나온다

### Requirement: 재색인 권고를 알린다
`orai doctor`와 `orai code check`는 checkout의 `codegraph status --json`이 `reindexRecommended: true`를 내면 그 checkout을 degraded로 알리고 `orai code init`을 안내해야 한다(SHALL). 문장에 실행 파일 경로를 넣지 않는다. 이유는 status가 낸 것(색인 뒤 바뀐 프레임워크, 추출 버전, CodeGraph 버전)만 적고, 같은 버전을 버전 차이로 적지 않아야 한다(MUST). 값이 없으면 판단하지 않는다.

#### Scenario: CodeGraph를 올린 뒤
- **GIVEN** 역할 worktree의 `codegraph status --json`이 `reindexRecommended: true`다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 폴더가 degraded로 나오고 다음 조치가 `orai code init`이다

#### Scenario: 프레임워크가 새로 감지됐다
- **GIVEN** status가 `reindexRecommended: true`, 같은 `builtWithVersion`과 `version`, `frameworksChangedSinceIndex.added: ["go"]`를 낸다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 이유가 "frameworks added since the index was built (go)"이고 버전 차이를 말하지 않는다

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

### Requirement: CodeGraph가 권하면 다시 짓는다
`orai setup`과 `orai code init`은 checkout의 `codegraph status --json`이 `reindexRecommended: true`를 내거나 `index.state`가 `complete`가 아니면 status를 물은 실행 파일의 `index --quiet <폴더>`로 다시 지어야 한다(SHALL). setup에서 실패하면 그 단계에만 알리고 setup 전체를 실패시키지 않아야 한다(MUST). status가 실패하거나 값이 없으면 판단하지 않는다.

#### Scenario: setup이 다시 짓는다
- **GIVEN** 역할 worktree의 `codegraph status --json`이 `reindexRecommended: true`다
- **WHEN** `orai setup`(또는 `orai upgrade`)을 실행한다
- **THEN** 그 폴더에 `codegraph index --quiet <폴더>`가 실행되고 단계 줄이 "rebuilt <폴더> (CodeGraph asked for it)"이다
- **AND** 이어지는 진단에 `codegraph.worktrees`가 없다

#### Scenario: 다시 짓기가 실패한다
- **GIVEN** `codegraph index`가 실패한다
- **WHEN** `orai setup`을 실행한다
- **THEN** 단계 줄이 "rebuild failed:"와 출력 꼬리를 알리고 setup은 진단까지 이어간다
