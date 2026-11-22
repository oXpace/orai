## ADDED Requirements

### Requirement: 끈 뒤 남은 서버를 알린다
내장 검색일 때 doctor는 이 프로젝트의 QMD PID 파일이 살아 있는 프로세스를 가리키면 `shelf.server` degraded와 `orai shelf stop`을 알려야 한다(SHALL). 이를 위해 포트를 열지 않아야 한다(MUST).

#### Scenario: 끈 뒤 남은 서버
- **GIVEN** `engine = "builtin"`이고 PID 파일의 프로세스가 살아 있다
- **WHEN** 진단한다
- **THEN** `shelf.server`가 degraded이고 `orai shelf stop`을 안내한다

#### Scenario: 끝난 서버의 기록
- **GIVEN** PID 파일의 프로세스가 없다
- **WHEN** 진단한다
- **THEN** `shelf.server` 항목이 없다
