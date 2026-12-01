# shelf-autosync Specification

## Purpose

역할 세션이 떠 있는 동안 문서 변경이 사람이나 에이전트의 선택 없이 검색 색인에 반영되게 한다.

## Requirements

### Requirement: 세션 중 문서 변경을 sync한다
역할 세션이 떠 있는 동안 Orai는 shelf 묶음 폴더의 문서가 바뀌고 3초간 더 바뀌지 않으면 `orai shelf sync`와 같은 동작을 실행해야 한다(SHALL). 꺼진 서버는 켜고, 출력은 터미널이 아니라 `.orai/shelf/autosync.log`에 남긴다. 묶음 밖 파일의 변경에는 반응하지 않는다.

#### Scenario: 문서를 고쳤다
- **GIVEN** shelf가 만들어진 프로젝트에서 역할 세션이 떠 있다
- **WHEN** 묶음 폴더의 문서를 고치고 3초가 지난다
- **THEN** sync가 한 번 실행되고 `.orai/shelf/autosync.log`에 기록된다

#### Scenario: 묶음 밖 파일을 고쳤다
- **WHEN** 묶음에 속하지 않은 파일만 고친다
- **THEN** sync가 실행되지 않는다

### Requirement: 만들지 않은 shelf는 만들지 않는다
자동 sync는 QMD를 쓰지 않거나 `orai shelf init`을 하지 않은 프로젝트에서 색인을 만들거나 갱신하지 않아야 한다(MUST).

#### Scenario: shelf가 없다
- **GIVEN** shelf를 init하지 않은 프로젝트에서 역할 세션이 떠 있다
- **WHEN** 묶음 폴더의 문서를 고친다
- **THEN** 색인 폴더가 생기지 않는다

#### Scenario: 내장 검색으로 껐다
- **GIVEN** 색인이 남아 있고 `engine = "builtin"`이다
- **WHEN** 역할 세션이 시작된다
- **THEN** sync가 실행되지 않는다

### Requirement: 세션 시작 때 밀린 변경을 따라잡는다
역할 세션을 시작할 때 마지막 sync 표식보다 새 문서가 있으면 Orai는 sync를 한 번 실행해야 한다(SHALL). 다른 역할의 sync가 이미 반영한 변경이면 건너뛴다.

#### Scenario: 세션이 꺼진 동안 문서가 바뀌었다
- **GIVEN** 마지막 sync 뒤에 문서가 바뀌었다
- **WHEN** 역할 세션을 시작한다
- **THEN** 문서 변경 없이도 sync가 한 번 실행된다

### Requirement: 엔진이 색인하지 않는 경로의 변경에 반응하지 않는다
자동 sync는 QMD가 색인하지 않는 경로(`node_modules`, `.git`, `.cache`, `vendor`, `dist`, `build` 폴더와 점으로 시작하는 이름)의 문서 변경만으로는 sync를 실행하지 않아야 한다(SHALL).

#### Scenario: 건너뛰는 경로의 문서를 고쳤다
- **GIVEN** 역할 세션이 떠 있고 묶음 폴더에 `build/` 하위 폴더가 있다
- **WHEN** `build/` 아래 문서만 고치고 3초가 지난다
- **THEN** sync가 실행되지 않는다

### Requirement: 문서 수만큼 파일 핸들을 쥐지 않는다
자동 sync는 묶음의 문서나 폴더 수에 비례하는 파일 핸들을 세션 내내 열어 두지 않아야 한다(MUST). 지운 문서도 변경으로 알아채야 한다(SHALL).

#### Scenario: 큰 묶음
- **GIVEN** 역할 세션이 떠 있고 묶음에 문서가 500개 있다
- **WHEN** 묶음 안에서 폴더를 만들고 지우기를 반복한다
- **THEN** 프로세스가 연 파일 수가 문서 수만큼 늘지 않는다

#### Scenario: 문서를 지웠다
- **WHEN** 묶음의 문서를 지우고 3초가 지난다
- **THEN** sync가 한 번 실행된다

### Requirement: git이 무시하는 경로의 변경에 반응하지 않는다
묶음이 git 작업 트리 안에 있으면 자동 sync는 git이 무시하는 경로(.gitignore, `.git/info/exclude`, 전역 excludes)의 문서 변경만으로는 sync를 실행하지 않아야 한다(SHALL).

#### Scenario: 무시된 경로의 문서를 고쳤다
- **GIVEN** `.gitignore`에 `docs/generated/`가 있다
- **WHEN** `docs/generated/` 아래 문서만 고치고 3초가 지난다
- **THEN** sync가 실행되지 않는다
