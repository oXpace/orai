# cli-output Specification

## Purpose

사람이 읽는 setup과 doctor 출력을 짧고 일관되게 하고, 내부 동작을 드러내지 않으며, 색은 터미널에서만 쓴다.

## Requirements

### Requirement: 터미널에서만 색을 쓴다
doctor와 setup은 출력이 터미널이고 `NO_COLOR`가 없고 `TERM`이 `dumb`가 아닐 때만 색을 써야 한다(SHALL). 그 밖에는 색 코드 없는 글을 내야 한다(MUST).

#### Scenario: 터미널에서만 색을 쓴다
- **WHEN** 출력이 파이프이거나 `NO_COLOR`가 있다
- **THEN** 색 코드가 없다

### Requirement: 내부 명령을 찍지 않는다
setup과 shelf·code 명령은 실행하는 외부 도구의 명령 줄을 출력하지 않아야 한다(SHALL). 명령이 실패하면 오류에 그 명령을 적어야 한다(MUST).

#### Scenario: 내부 명령은 보이지 않는다
- **WHEN** shelf가 qmd 명령을 실행한다
- **THEN** 출력에 `+ qmd …` 줄이 없고, 실패하면 오류에 명령이 나온다

### Requirement: setup은 단계마다 표시와 한 줄을 낸다
setup은 파일 변경과 도구 단계를 줄마다 ✓(완료), -(꺼짐·건너뜀), ✗(실패), !(참고) 중 하나로 시작해야 한다(SHALL). shelf 단계는 확인 줄 없이 한 줄로 결과와 주소를 내야 한다(SHALL).

#### Scenario: setup은 단계마다 표시 하나와 한 줄을 낸다
- **WHEN** 도구 단계가 완료, 건너뜀, 실패로 끝난다
- **THEN** 각 줄이 ✓, -, ✗로 시작한다

### Requirement: 명령 도움말은 한 원천에서 만든다
최상위 `orai --help`의 명령 줄은 각 명령 `--help`의 usage 블록에서 만들어야 한다(SHALL). 명령 `--help` 본문이 옵션 줄로 정의한 옵션은 그 명령의 usage 블록에 있어야 한다(MUST). 저장소의 `docs/cli.md`는 같은 원천에서 생성한 최상위 도움말과 명령별 도움말이어야 한다(SHALL).

#### Scenario: 명령에 옵션을 더한다
- **GIVEN** `orai setup --help`의 usage 블록에 `--apply`가 있다
- **WHEN** `orai --help`
- **THEN** setup 줄에 `--apply`가 보인다

#### Scenario: usage 블록에 빠진 옵션
- **GIVEN** 명령 도움말 본문이 `--follow-up D` 옵션 줄을 정의하고 usage 블록에는 없다
- **WHEN** 테스트를 실행한다
- **THEN** 그 명령과 옵션을 이름으로 대며 실패한다

#### Scenario: 생성 문서가 낡았다
- **GIVEN** 명령 도움말을 고치고 `docs/cli.md`를 다시 만들지 않았다
- **WHEN** 테스트를 실행한다
- **THEN** 실패하고 다시 만드는 명령(`mise run gen`)을 알린다

### Requirement: 안내한 명령은 같은 대상에 실행된다
Orai가 다음에 실행하라고 안내하는 `orai` 명령은 그대로 붙여 넣어도 안내한 명령과 같은 프로젝트에 실행되어야 한다(SHALL). `--project`로 현재 폴더의 프로젝트가 아닌 곳을 지정했으면 셸에 맞게 인용한 `--project <경로>`를 넣어야 한다(MUST). `user`로 실행했으면 안내하는 메시지 명령과 메시지를 여는 `orai read`에 `--as user`를 넣어야 한다(MUST). `--json`의 다음 명령 값도 같다. `--project` 없이 실행했거나 지정한 곳이 현재 폴더의 프로젝트면 `--project`를 넣지 않아야 한다(MUST NOT). 도움말과 사용법 오류, job의 task 안에서 쓰는 `orai job detach`, 저장하는 메시지 본문, 역할 세션에 넣는 문구는 대상이 아니다.

#### Scenario: 다른 폴더에서 현황을 본다
- **GIVEN** 현재 폴더는 프로젝트 B이고 프로젝트 A에 멈춘 요청이 있다
- **WHEN** `orai board --project <A>`를 실행한다
- **THEN** 안내한 명령마다 `--project <A>`가 있고, 그대로 실행하면 A에 실행된다. `--json`의 `next`도 같다

#### Scenario: 공백과 작은따옴표가 있는 경로
- **GIVEN** 프로젝트 A의 경로에 공백과 작은따옴표가 있다
- **WHEN** 다른 폴더에서 `--project`로 실행해 안내한 명령을 셸에 붙여 넣는다
- **THEN** A에 실행된다

#### Scenario: 사용자가 받은 질문
- **GIVEN** `user`가 질문을 받았다
- **WHEN** `orai inbox <ID> --as user`를 실행한다
- **THEN** `닫기: orai reply <ID> '<답>' --as user`가 있다

#### Scenario: 프로젝트 안에서 실행한다
- **WHEN** 프로젝트 폴더에서 `orai board`를 실행한다
- **THEN** 안내한 명령에 `--project`가 없다
