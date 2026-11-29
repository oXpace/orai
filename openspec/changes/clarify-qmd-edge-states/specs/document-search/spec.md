## ADDED Requirements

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
Orai는 묶음 패턴을 중괄호와 대괄호 밖의 쉼표로 나눠 앞뒤 공백을 지운 대안 중 하나에 맞으면 대상으로 삼고, `{a,b}`를 대안으로 펼쳐야 한다(SHALL). 내장 검색과 QMD는 같은 패턴을 같게 해석해야 한다(MUST). QMD가 색인하지 않는 경로는 내장 검색에서만 찾는다.

#### Scenario: 쉼표로 나눈 패턴
- **GIVEN** 묶음 패턴이 `*.md,*.txt`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `.md`와 `.txt` 문서를 모두 대상으로 삼는다

#### Scenario: 중괄호 대안
- **GIVEN** 묶음 패턴이 `{guides,adr}/**/*.md`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `guides`와 `adr` 아래 문서만 대상으로 삼는다
