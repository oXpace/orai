# document-search Specification

## Purpose

설치와 서버 없이 프로젝트 문서를 찾게 하고, 의미 검색이 필요한 프로젝트만 QMD를 선택해 켜도록 검색 엔진을 정하고 진단한다.

## Requirements

### Requirement: 내장 검색이 표준이다
`[integrations.shelf]`에 `engine`이 없고 이 컴퓨터에 QMD 색인이 없거나 `engine = "builtin"`이면 Orai는 내장 키워드 검색을 써야 한다(SHALL). 이때 QMD를 실행하거나 설치를 요구하지 않고, MCP `shelf`를 주입하지 않아야 한다(MUST).

#### Scenario: 새 프로젝트
- **GIVEN** 문서가 있고 QMD가 설치돼 있으며 `engine`과 색인이 없다
- **WHEN** `orai setup`의 shelf 단계를 실행한다
- **THEN** `qmd`를 실행하지 않고 내장 검색을 보고한다
- **AND** 역할에 MCP `shelf`가 없고 doctor의 `shelf`는 healthy다

#### Scenario: 내장 검색으로 명시
- **GIVEN** QMD 색인이 있고 `engine = "builtin"`이다
- **WHEN** 검색한다
- **THEN** 서버에 묻지 않고 내장 검색으로 답한다

### Requirement: QMD는 켰을 때만 쓴다
`engine = "qmd"`이거나, `engine`이 없고 이 컴퓨터에 QMD 색인이 이미 있으면 Orai는 QMD를 써야 한다(SHALL). 내장 검색일 때 `stop`을 뺀 `orai shelf` 수명주기 명령은 켜는 법을 알리고 실패해야 한다(SHALL).

#### Scenario: QMD를 켰다
- **GIVEN** `engine = "qmd"`
- **WHEN** 색인 없이 검색한다
- **THEN** `orai shelf init`을 안내하는 대체 검색이다

#### Scenario: 0.6.0에서 쓰던 색인
- **GIVEN** `engine`이 없고 QMD 색인이 있다
- **WHEN** 엔진을 정한다
- **THEN** QMD를 계속 쓴다

#### Scenario: 켜지 않고 init
- **GIVEN** 내장 검색을 쓰는 프로젝트
- **WHEN** `orai shelf init`을 실행한다
- **THEN** `qmd`를 실행하지 않고 `engine = "qmd"`를 안내하며 실패한다

### Requirement: 내장 검색을 진단한다
내장 검색일 때 doctor는 문서 수를 보고하고, `--deep`에서 smoke가 있으면 기대 문서가 나오는지 확인해야 한다(SHALL). 프로젝트 MCP 설정에 `shelf`가 남아 있으면 degraded로 알린다.

#### Scenario: smoke
- **GIVEN** smoke의 기대 문서가 질의에 맞지 않는다
- **WHEN** `orai doctor --deep`을 실행한다
- **THEN** `shelf.search`가 degraded다

#### Scenario: 남은 MCP 등록
- **GIVEN** 내장 검색이고 `.mcp.json`에 `shelf`가 있다
- **WHEN** 진단한다
- **THEN** `shelf.registration`이 degraded다

### Requirement: 찾지 못한 묶음 폴더를 알린다
내장 검색은 선언한 묶음 폴더가 없으면 `orai search`의 docs 줄 아래에 `note:`로 알려야 한다(SHALL).

#### Scenario: 없는 묶음 폴더
- **GIVEN** 선언한 묶음 폴더가 없다
- **WHEN** 내장 검색으로 찾는다
- **THEN** `note: collection folder(s) missing`과 그 묶음 이름이 나온다

### Requirement: 끈 뒤 남은 서버를 알린다
내장 검색일 때 doctor는 이 프로젝트의 QMD PID 파일이 살아 있는 프로세스를 가리키면 `shelf.server` degraded와 `orai shelf stop`을 알려야 한다(SHALL). 이를 위해 포트를 열지 않아야 한다(MUST). 안내한 `orai shelf stop`은 묶음 폴더가 없어도 동작해야 한다(SHALL).

#### Scenario: 끈 뒤 남은 서버
- **GIVEN** `engine = "builtin"`이고 PID 파일의 프로세스가 살아 있다
- **WHEN** 진단한다
- **THEN** `shelf.server`가 degraded이고 `orai shelf stop`을 안내한다

#### Scenario: 끝난 서버의 기록
- **GIVEN** PID 파일의 프로세스가 없다
- **WHEN** 진단한다
- **THEN** `shelf.server` 항목이 없다

#### Scenario: 묶음 폴더가 없어도 멈춘다
- **GIVEN** 선언한 묶음 폴더가 없고 남은 서버가 있다
- **WHEN** `orai shelf stop`을 실행한다
- **THEN** 폴더 검사로 실패하지 않고 서버를 멈춘다

### Requirement: 묶음 패턴을 QMD와 같게 읽는다
Orai는 묶음 패턴을 중괄호와 대괄호 밖의 쉼표로 나눠 앞뒤 공백을 지운 대안 중 하나에 맞으면 대상으로 삼고, `{a,b}`를 대안으로 펼쳐야 한다(SHALL). 경로 조각 `!(a|b)`는 그 대안 어디에도 맞지 않는 조각에 맞고, `!`로 시작하는 항목은 제외 항목이라 포함 항목에 맞더라도 대상에서 빼야 한다(SHALL). 읽지 못하는 extglob(`@(…)`, `+(…)`, `*(…)`, `?(…)`)이 있는 묶음은 doctor가 알려야 한다(MUST). 내장 검색과 QMD는 같은 패턴을 같게 해석해야 한다(MUST). QMD가 색인하지 않는 경로는 내장 검색에서만 찾는다.

#### Scenario: 쉼표로 나눈 패턴
- **GIVEN** 묶음 패턴이 `*.md,*.txt`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `.md`와 `.txt` 문서를 모두 대상으로 삼는다

#### Scenario: 중괄호 대안
- **GIVEN** 묶음 패턴이 `{guides,adr}/**/*.md`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `guides`와 `adr` 아래 문서만 대상으로 삼는다

#### Scenario: 부정 조각
- **GIVEN** 묶음 패턴이 `!(archive|notes)/**/*.md`이고 `archive/x/b.md`, `notes/c.md`, `planning/d.md`가 있다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `planning/d.md`만 대상으로 삼는다

#### Scenario: 제외 항목
- **GIVEN** 묶음 패턴이 `**/*.md,!notes/**`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `notes/` 아래 문서는 대상이 아니고 나머지 `.md` 문서는 대상이다

#### Scenario: 읽지 못하는 extglob
- **GIVEN** 묶음 패턴에 `@(guides|adr)/*.md`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 묶음을 내장 검색이 읽지 못한다고 알린다

### Requirement: 엔진을 보이게 한다
새 `orai.toml`은 `engine = "builtin"`을 적어야 한다(SHALL). `engine`이 없는데 이 컴퓨터의 색인 때문에 QMD가 쓰이면 doctor가 `shelf.engine`으로 계속 쓰는 방법과 바꾸는 방법을 알려야 한다(SHALL).

#### Scenario: 색인 때문에 QMD를 쓰면 알린다
- **GIVEN** `engine`이 없고 QMD 색인이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `shelf.engine`이 `engine = "qmd"`와 `engine = "builtin"`을 안내한다
