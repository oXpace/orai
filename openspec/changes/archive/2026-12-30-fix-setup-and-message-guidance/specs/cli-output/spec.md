## ADDED Requirements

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
