# setup-migrations Specification

## Purpose

Orai를 올릴 때 예전 버전이 남긴 것(낡은 설정, 등록, 서버, 색인, 예약어가 된 이름 등)을 파일과 프로세스 상태로 감지해, `orai doctor`가 알리고 대화형 `orai setup`이 항목마다 물어 적용하거나 할 일을 안내하게 한다. 사용자가 버전별 이행 절차를 기억하지 않아도 되게 하는 것이 목적이다.

## Requirements

### Requirement: 흔적은 상태로 감지한다
Orai는 버전 흔적마다 파일과 프로세스 상태만 읽는 감지를 가져야 하며(SHALL), 마지막으로 setup한 버전 같은 기록에 기대지 않아야 한다(MUST). 감지는 아무것도 바꾸지 않아야 한다(MUST). 이미 정리된 흔적은 다시 감지되지 않는다.

#### Scenario: 정리한 뒤 다시 실행
- **GIVEN** 감지된 흔적을 대화형 setup으로 적용했다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 흔적이 나오지 않는다

#### Scenario: 다른 컴퓨터에서 받은 checkout
- **GIVEN** 다른 컴퓨터에서 setup한 저장소를 새로 받았고 `.orai/`가 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 공유 파일에 남은 흔적(예: 프로젝트 MCP 설정의 shelf 등록)이 감지된다

### Requirement: doctor가 흔적을 알린다
`orai doctor`는 감지된 흔적을 알려야 한다(SHALL). 이미 그 증상을 알리는 검사(예: `shelf.registration`, `project`)가 있는 흔적은 그 검사의 다음 단계에 "터미널에서 `orai setup`"을 더하고, 그런 검사가 없는 흔적은 `setup.migrations` 한 줄에 이름과 한 줄 설명으로 모아야 한다(SHALL). 같은 흔적을 두 줄로 알리지 않는다. `setup.migrations`의 `--json` detail에는 흔적마다 `id`, `since`, `applies`(자동 적용 가능 여부)가 있어야 한다(SHALL). 그런 흔적이 없으면 `setup.migrations`는 healthy다.

#### Scenario: 남은 shelf 등록
- **GIVEN** 엔진이 내장 검색이고 `.codex/config.toml`에 `[mcp_servers.shelf]`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `shelf.registration`의 다음 단계에 `orai setup`이 있고, `setup.migrations`에는 그 흔적이 없다

#### Scenario: 다른 검사가 없는 흔적
- **GIVEN** 역할 worktree의 `.codegraph/writer.pid`가 프로젝트 폴더의 것을 복사한 파일이다
- **WHEN** `orai doctor --json`을 실행한다
- **THEN** `setup.migrations`가 degraded이고 detail에 `applies: true`인 그 흔적이 있다

### Requirement: 대화형 setup이 하나씩 묻고 적용한다
대화형 setup은 감지된 흔적마다 설명과 적용할 내용을 보이고 적용할지 물어야 하며(SHALL), 기본값은 적용이어야 한다(MUST). 고른 흔적은 요약의 진행 확인 뒤 원본을 `.orai/backups/<시각>/`에 두고, 그 실행의 `manifest.json`에 적어 `orai setup --restore`로 되돌릴 수 있게 적용해야 한다(MUST). 안내만 가능한 흔적은 묻지 않고 할 일을 요약에 보여야 한다(SHALL). 적용이 실패하면 그 흔적의 파일을 백업으로 되돌리고 실패를 ✗ 줄로 알려야 하며, setup의 종료 코드는 1이어야 한다(MUST).

#### Scenario: shelf 등록을 정리한다
- **GIVEN** 엔진이 내장 검색이고 `.codex/config.toml`에 `[mcp_servers.shelf]`와 다른 서버 표가 있다
- **WHEN** 대화형 setup에서 그 흔적을 적용하고 진행한다
- **THEN** `[mcp_servers.shelf]` 표만 사라지고 다른 줄은 같으며, 원본이 백업에 있다

#### Scenario: 기본은 적용하지 않는다
- **WHEN** 흔적 질문마다 `1`(그대로)을 고른다
- **THEN** 흔적의 파일과 프로세스가 그대로다

### Requirement: 비대화형 setup은 적용하지 않는다
`--dry-run`이 아닌 비대화형 setup은 대화형의 기본값대로 흔적을 적용해야 한다(SHALL). `--dry-run`은 감지된 흔적을 `!` 참고 줄로만 알려야 한다(SHALL).

#### Scenario: 에이전트가 부른 setup
- **GIVEN** 감지되는 흔적이 있다
- **WHEN** 터미널이 아닌 곳에서 `orai setup`을 실행한다
- **THEN** 흔적이 적용되고 원본이 백업에 있다

### Requirement: schema 1 설정을 가져온다
`orai.toml`이 schema 1이면 대화형 setup은 설정을 읽기 전에 그 흔적을 물어야 하고(SHALL), 적용하면 `schema = 2`로 바꾸고 `[integrations.wiki]`를 `[integrations.shelf]`로 이름만 바꿔야 한다(MUST). 다른 줄은 바꾸지 않는다. 적용하지 않으면 setup은 지금처럼 종료 코드 2로 멈춘다.

#### Scenario: schema 1 프로젝트
- **GIVEN** `schema = 1`과 `[integrations.wiki]`가 있는 `orai.toml`
- **WHEN** 대화형 setup에서 그 흔적을 적용하고 진행한다
- **THEN** 두 줄만 바뀌었고 같은 실행의 나머지 setup이 이어진다

### Requirement: QMD 흔적을 정리한다
Orai는 다음을 QMD 흔적으로 감지해야 한다(SHALL): 쓰이는 엔진이 내장 검색인데 프로젝트 MCP 설정(`.mcp.json`, `.codex/config.toml`)에 `shelf` 등록이 있다, 내장 검색인데 이 프로젝트의 QMD 서버가 떠 있다, 내장 검색인데 색인(`.orai/shelf`)이 남아 있다, 어느 설정 파일에도 `engine`이 없는데 색인이 있다. 마지막 흔적을 적용할 때는 엔진(내장 또는 QMD)과 쓸 파일을 물어야 한다(MUST). 색인은 지우지 않고 백업으로 옮겨야 한다(MUST).

#### Scenario: 엔진을 정하지 않은 색인
- **GIVEN** `engine` 키가 없고 `.orai/shelf`가 있다
- **WHEN** 대화형 setup에서 그 흔적을 적용해 내장 검색과 이 컴퓨터만을 고른다
- **THEN** `orai.local.toml`에 `engine = "builtin"`이 있고 남은 서버가 멈춘다

#### Scenario: 남은 색인
- **GIVEN** 엔진이 내장 검색이고 `.orai/shelf`가 있다
- **WHEN** 대화형 setup에서 그 흔적을 적용하고 진행한다
- **THEN** `.orai/shelf`는 `.orai/backups/<시각>/` 아래로 옮겨진다

### Requirement: 고른 항목만 비대화형으로 적용한다
`orai setup --apply <ID>[,<ID>...]`는 묻지 않고 이름 붙은 항목만 적용해야 한다(SHALL): 적용할 수 있는 흔적은 그 ID로, 다른 도구의 지침은 `overlap:<경로>`로 고른다. 원본은 대화형 setup과 같은 백업 실행에 두어 `orai setup --restore`로 되돌릴 수 있어야 하고(MUST), 나머지 setup 단계는 실행하지 않는다. 사용자 폴더의 항목은 `--user-scope`가 있을 때만 적용해야 한다(MUST). 모르는 ID, 선택을 묻는 흔적, `--user-scope` 없는 사용자 폴더 항목이 하나라도 있으면 아무것도 적용하지 않고 종료 코드 2로 끝나야 한다(MUST). `--dry-run`은 적용할 내용만 보인다. doctor는 적용할 수 있는 항목의 정확한 `--apply` 명령을 다음 단계에 보여야 한다(SHALL).

#### Scenario: 역할 세션의 정리
- **GIVEN** 프로젝트의 `.agents/skills/amq-cli`가 `guidance.overlap`으로 보이고 흔적 `codegraph-pid-copied`가 있다
- **WHEN** 역할 세션에서 `orai setup --apply codegraph-pid-copied,overlap:.agents/skills/amq-cli`를 실행한다
- **THEN** 두 항목만 백업으로 옮겨지고, 출력에 되돌리는 `orai setup --restore <시각>`이 있다

#### Scenario: 사용자 폴더 항목
- **GIVEN** `~/.agents/skills/amq-cli`가 겹침으로 보인다
- **WHEN** `--user-scope` 없이 `orai setup --apply overlap:~/.agents/skills/amq-cli`를 실행한다
- **THEN** 아무것도 바뀌지 않고 종료 코드 2이며 `--user-scope`를 안내한다

#### Scenario: 미리 보기
- **WHEN** `orai setup --apply <ID> --dry-run`을 실행한다
- **THEN** 적용할 내용만 보이고 아무것도 바뀌지 않는다

#### Scenario: doctor 안내
- **GIVEN** 적용할 수 있는 흔적이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 흔적을 알리는 줄의 다음 단계에 `orai setup --apply <그 ID>`가 있다
